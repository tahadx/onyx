// Package terminal is the library's pure-Go terminal backend: it enables raw
// mode, parses terminal input into Events, and renders styled cells with ANSI
// escape sequences. The public package never imports it directly.
package terminal

import (
	"encoding/base64"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// readChunk is one read from the terminal input source.
type readChunk struct {
	data []byte
	err  error
}

// Screen is a raw-mode terminal screen. Create one with NewScreen; it owns the
// terminal until Fini restores it.
type Screen struct {
	in      *os.File
	out     io.Writer
	outFile *os.File
	state   *platformState

	width  atomic.Int64
	height atomic.Int64

	events chan Event
	done   chan struct{}
	wg     sync.WaitGroup

	closeOnce sync.Once
	finiOnce  sync.Once

	outBuf     []byte
	curStyle   Style
	styleSet   bool
	curX, curY int

	pendingX, pendingY int
	pendingCursor      bool
	cursorShown        bool
	profile            int

	images []imagePlace
	sent   map[uint32]struct{}
	inline bool
	mouse  MouseMode

	pause      *notifyGate
	suspendAck chan struct{}
	resumeReq  chan struct{}
	suspended  bool
}

// MouseMode configures which pointer reports the terminal sends. The values
// mirror the public package's MouseMode constants.
type MouseMode int

// Mouse modes.
const (
	MouseClick MouseMode = iota + 1 // clicks, wheel, and drag motion
	MouseAll                        // also idle pointer motion
	MouseOff
)

const (
	seqEnter    = "\x1b[?1049h\x1b[?25l\x1b[?7l\x1b[2J\x1b[H"
	seqModesOff = "\x1b[<u\x1b[>4;0m\x1b[?2004l\x1b[?1006l\x1b[?1004l\x1b[?1003l\x1b[?1002l\x1b[?1000l"
	seqLeave    = "\x1b[0m\x1b[?7h\x1b[?25h\x1b[?1049l"
)

func seqModesOn(mouse MouseMode) string {
	seq := "\x1b[?2004h\x1b[?1004h\x1b[>1u\x1b[>4;2m"
	switch mouse {
	case MouseAll:
		seq += "\x1b[?1003h\x1b[?1006h"
	case MouseOff:
	default:
		seq += "\x1b[?1002h\x1b[?1006h"
	}
	return seq
}

// NewScreen initializes a real terminal on in and out: raw input, hidden
// cursor, mouse reporting (including motion and SGR coordinates), and
// bracketed paste. Nil files default to os.Stdin and os.Stdout. inline keeps
// the main screen instead of entering the alternate screen. Call Fini to
// restore the terminal.
func NewScreen(inline bool, in, out *os.File, mouse MouseMode) (*Screen, error) {
	if in == nil {
		in = os.Stdin
	}
	if out == nil {
		out = os.Stdout
	}
	state, err := platformInit(in, out)
	if err != nil {
		return nil, fmt.Errorf("initialize terminal: %w", err)
	}
	w, h, err := getSize(out)
	if err != nil {
		_ = state.restore()
		return nil, fmt.Errorf("terminal size: %w", err)
	}
	s := &Screen{
		in:         in,
		out:        out,
		outFile:    out,
		state:      state,
		events:     make(chan Event, 64),
		done:       make(chan struct{}),
		curX:       -1,
		curY:       -1,
		profile:    detectProfile(),
		inline:     inline,
		mouse:      mouse,
		pause:      newNotifyGate(),
		suspendAck: make(chan struct{}),
		resumeReq:  make(chan struct{}),
	}
	s.width.Store(int64(w))
	s.height.Store(int64(h))
	if _, err := io.WriteString(s.out, enterSeq(inline, h)+seqModesOn(mouse)); err != nil {
		_ = state.restore()
		return nil, fmt.Errorf("initialize terminal: %w", err)
	}
	s.wg.Add(1)
	go s.inputLoop()
	return s, nil
}

// Fini restores the terminal to its normal state.
func (s *Screen) Fini() {
	s.finiOnce.Do(func() {
		s.shutdown()
		s.wg.Wait()
		if s.out != nil {
			_, _ = s.out.Write(s.deleteImages(nil))
			_, _ = io.WriteString(s.out, seqModesOff+s.leaveSeq())
		}
		if s.state != nil {
			_ = s.state.restore()
		}
	})
}

// Interrupt unblocks PollEvent during shutdown without restoring the
// terminal.
func (s *Screen) Interrupt() {
	s.shutdown()
}

// Suspend stops reading stdin, leaves the alternate screen, and restores
// cooked mode so a child process can use the terminal. Resume pairs with it.
// Fini still restores the terminal if Suspend is in progress.
func (s *Screen) Suspend() error {
	if s.suspended {
		return nil
	}
	s.pause.trip()
	select {
	case <-s.suspendAck:
	case <-s.done:
		return fmt.Errorf("suspend terminal: screen is closed")
	}
	if s.out != nil {
		_, _ = io.WriteString(s.out, seqModesOff+s.leaveSeq())
	}
	if s.state != nil {
		if err := s.state.restore(); err != nil {
			return fmt.Errorf("suspend terminal: %w", err)
		}
	}
	s.suspended = true
	return nil
}

// Resume re-enters raw mode and the screen claimed by NewScreen, then starts
// reading stdin again. It reports the terminal size after the child returns.
func (s *Screen) Resume() (int, int, error) {
	if !s.suspended {
		w, h := s.Size()
		return w, h, nil
	}
	if s.state != nil {
		if err := s.state.enter(); err != nil {
			return 0, 0, fmt.Errorf("resume terminal: %w", err)
		}
	}
	sizeFile := s.outFile
	if sizeFile == nil {
		sizeFile = os.Stdout
	}
	w, h, err := getSize(sizeFile)
	if err != nil || w <= 0 || h <= 0 {
		w, h = 80, 24
	}
	s.width.Store(int64(w))
	s.height.Store(int64(h))
	if s.out != nil {
		if _, werr := io.WriteString(s.out, enterSeq(s.inline, h)+seqModesOn(s.mouse)); werr != nil {
			return w, h, fmt.Errorf("resume terminal: %w", werr)
		}
	}
	s.curX, s.curY = -1, -1
	s.styleSet = false
	s.cursorShown = false
	s.outBuf = s.outBuf[:0]
	s.suspended = false
	select {
	case s.resumeReq <- struct{}{}:
	case <-s.done:
	}
	s.Sync()
	return w, h, nil
}

// notifyGate broadcasts one pause. Receivers all observe the closed channel.
// reset arms it again.
type notifyGate struct {
	mu sync.Mutex
	ch chan struct{}
}

func newNotifyGate() *notifyGate {
	return &notifyGate{ch: make(chan struct{})}
}

func (g *notifyGate) notify() <-chan struct{} {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.ch
}

func (g *notifyGate) trip() {
	g.mu.Lock()
	defer g.mu.Unlock()
	select {
	case <-g.ch:
	default:
		close(g.ch)
	}
}

func (g *notifyGate) reset() {
	g.mu.Lock()
	defer g.mu.Unlock()
	select {
	case <-g.ch:
		g.ch = make(chan struct{})
	default:
	}
}

func (s *Screen) shutdown() {
	s.closeOnce.Do(func() { close(s.done) })
}

// enterSeq is the sequence that claims the viewport. The alternate screen
// path clears the 1049 buffer. Inline mode pushes the previous output into
// scrollback with newlines, then hides the cursor and disables wrap.
func enterSeq(inline bool, height int) string {
	if !inline {
		return seqEnter
	}
	height = max(height, 1)
	return strings.Repeat("\n", height) + "\x1b[?25l\x1b[?7l"
}

// leaveSeq restores the viewport after seqModesOff. Inline mode shows the
// cursor on the last row and prints a newline so the shell prompt sits under
// the last frame. It does not leave the alternate screen.
func (s *Screen) leaveSeq() string {
	if !s.inline {
		return seqLeave
	}
	h := max(int(s.height.Load()), 1)
	return "\x1b[0m\x1b[?7h\x1b[?25h\x1b[" + strconv.Itoa(h) + ";1H\n"
}

// Size returns the terminal's dimensions in cells.
func (s *Screen) Size() (int, int) {
	return int(s.width.Load()), int(s.height.Load())
}

// Colors reports the number of colors the backend can render.
func (s *Screen) Colors() int {
	return 1 << 24
}

// Sync marks the screen for a full clear before the next flush.
func (s *Screen) Sync() {
	s.outBuf = append(s.outBuf, "\x1b[2J\x1b[H"...)
	s.curX, s.curY = -1, -1
}

// SetContent writes one grapheme cell at (x, y) to the pending frame buffer.
// width is the cell's display width in terminal columns.
func (s *Screen) SetContent(x, y int, sym string, width int, style Style) {
	if sym == "" {
		sym = " "
	}
	if width <= 0 {
		width = 1
	}
	if s.curX != x || s.curY != y {
		s.appendCursor(x+1, y+1)
	}
	if !s.styleSet || style != s.curStyle {
		s.outBuf = appendSGR(s.outBuf, style, s.profile)
		s.curStyle = style
		s.styleSet = true
	}
	s.outBuf = append(s.outBuf, sym...)
	s.curX = x + width
	s.curY = y
	if s.curX >= int(s.width.Load()) {
		s.curX = -1
	}
}

func (s *Screen) appendCursor(x, y int) {
	s.outBuf = append(s.outBuf, '\x1b', '[')
	s.outBuf = strconv.AppendInt(s.outBuf, int64(y), 10)
	s.outBuf = append(s.outBuf, ';')
	s.outBuf = strconv.AppendInt(s.outBuf, int64(x), 10)
	s.outBuf = append(s.outBuf, 'H')
	s.curX = x - 1
	s.curY = y - 1
}

// ShowCursor places the terminal cursor at the given cell before the next
// flush.
func (s *Screen) ShowCursor(x, y int) {
	s.pendingCursor = true
	s.pendingX = x
	s.pendingY = y
}

// HideCursor hides the terminal cursor for the next flush.
func (s *Screen) HideCursor() {
	s.pendingCursor = false
}

// SetCursorStyle is accepted for backend compatibility; cursor shape escapes
// are intentionally not emitted.
func (s *Screen) SetCursorStyle(int) {}

// Show flushes pending cell writes, image placements, and the cursor state.
// The write is wrapped in synchronized output (mode 2026) so the terminal
// presents the frame in one update.
func (s *Screen) Show() {
	s.outBuf = s.appendImages(s.outBuf)
	if s.pendingCursor {
		if s.curX != s.pendingX || s.curY != s.pendingY {
			s.appendCursor(s.pendingX+1, s.pendingY+1)
		}
		if !s.cursorShown {
			s.outBuf = append(s.outBuf, "\x1b[?25h"...)
			s.cursorShown = true
		}
		s.curX, s.curY = s.pendingX, s.pendingY
	} else if s.cursorShown {
		s.outBuf = append(s.outBuf, "\x1b[?25l"...)
		s.cursorShown = false
	}
	if len(s.outBuf) == 0 || s.out == nil {
		return
	}
	frame := make([]byte, 0, len(s.outBuf)+12)
	frame = append(frame, "\x1b[?2026h"...)
	frame = append(frame, s.outBuf...)
	frame = append(frame, "\x1b[?2026l"...)
	_, _ = s.out.Write(frame)
	s.outBuf = s.outBuf[:0]
}

// PollEvent returns the next translated input event. It reports false once the
// screen is finished.
func (s *Screen) PollEvent() (Event, bool) {
	select {
	case <-s.done:
		return Event{}, false
	default:
	}
	ev, ok := <-s.events
	if !ok {
		return Event{}, false
	}
	return ev, true
}

// CopyToClipboard writes text to the system clipboard via OSC 52. Terminals
// without OSC 52 support ignore the sequence.
func (s *Screen) CopyToClipboard(text string) {
	if text == "" || s.out == nil {
		return
	}
	_, _ = io.WriteString(s.out, clipboardSequence(text))
}

func clipboardSequence(text string) string {
	return "\x1b]52;c;" + base64.StdEncoding.EncodeToString([]byte(text)) + "\x07"
}

func (s *Screen) inputLoop() {
	defer s.wg.Done()
	defer close(s.events)

	var parser inputParser
	resizeCh := resizeNotify(s.done)
	stop := make(chan struct{})
	bytesCh := startReader(s.in, stop)
	defer func() {
		select {
		case <-stop:
		default:
			close(stop)
		}
		interruptReader(s.in)
	}()

	var timer *time.Timer
	var timerC <-chan time.Time
	armTimer := func(on bool) {
		if !on {
			if timer != nil && !timer.Stop() {
				select {
				case <-timer.C:
				default:
				}
			}
			timerC = nil
			return
		}
		if timer == nil {
			timer = time.NewTimer(50 * time.Millisecond)
		} else {
			if !timer.Stop() {
				select {
				case <-timer.C:
				default:
				}
			}
			timer.Reset(50 * time.Millisecond)
		}
		timerC = timer.C
	}
	defer func() {
		if timer != nil {
			timer.Stop()
		}
	}()

	// stopped reports whether emit should leave the loop. A pause is handled
	// by the caller; shutdown returns true from inputLoop.
	emit := func(events []Event) (halt bool) {
		notify := s.pause.notify()
		for _, ev := range events {
			select {
			case s.events <- ev:
			case <-s.done:
				return true
			case <-notify:
				return true
			}
		}
		return false
	}
	suspend := func() bool {
		select {
		case <-stop:
		default:
			close(stop)
		}
		interruptReader(s.in)
		for range bytesCh {
		}
		armTimer(false)
		select {
		case s.suspendAck <- struct{}{}:
		case <-s.done:
			return false
		}
		select {
		case <-s.resumeReq:
		case <-s.done:
			return false
		}
		s.pause.reset()
		parser = inputParser{}
		stop = make(chan struct{})
		bytesCh = startReader(s.in, stop)
		return true
	}
	halted := func() bool {
		if isDone(s.done) {
			return true
		}
		return !suspend()
	}

	curW, curH := s.Size()
	for {
		select {
		case <-s.done:
			return
		case <-s.pause.notify():
			if !suspend() {
				return
			}
		case chunk, ok := <-bytesCh:
			if !ok {
				if !isDone(s.done) && len(parser.buf) > 0 {
					emit(parser.feed(nil, true))
				}
				return
			}
			if chunk.err != nil {
				select {
				case s.events <- Event{Err: chunk.err}:
				case <-s.done:
				}
				return
			}
			events := parser.feed(chunk.data, false)
			if emit(events) && halted() {
				return
			}
			armTimer(parser.needsTimeout())
		case <-timerC:
			timerC = nil
			if emit(parser.feed(nil, true)) && halted() {
				return
			}
		case <-resizeCh:
			sizeFile := s.outFile
			if sizeFile == nil {
				sizeFile = os.Stdout
			}
			w, h, err := getSize(sizeFile)
			if err != nil || (w == curW && h == curH) {
				continue
			}
			curW, curH = w, h
			s.width.Store(int64(w))
			s.height.Store(int64(h))
			if emit([]Event{{Kind: KindResize, Width: w, Height: h}}) && halted() {
				return
			}
		}
	}
}

func isDone(done <-chan struct{}) bool {
	select {
	case <-done:
		return true
	default:
		return false
	}
}
