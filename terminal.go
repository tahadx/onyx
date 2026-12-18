package onyx

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/tahadx/onyx/internal/terminal"
)

var (
	errQuit      = errors.New("onyx: quit")
	errInterrupt = errors.New("onyx: interrupted")
	errSignal    = errors.New("onyx: signal")
)

// ExitReason reports why Run returned nil.
type ExitReason int

const (
	// ExitNone means Run has not stopped cleanly.
	ExitNone ExitReason = iota
	// ExitQuit means the app called Quit.
	ExitQuit
	// ExitInterrupt means the user pressed Ctrl+C.
	ExitInterrupt
	// ExitSignal means the process received SIGINT, SIGTERM, or SIGHUP.
	ExitSignal
)

var newScreen = func(inline bool, in, out *os.File, mouse MouseMode) (screenBackend, error) {
	return terminal.NewScreen(inline, in, out, terminal.MouseMode(mouse))
}

type screenBackend interface {
	Size() (int, int)
	Sync()
	PollEvent() (terminal.Event, bool)
	Interrupt()
	Fini()
	ShowCursor(x, y int)
	HideCursor()
	SetContent(x, y int, sym string, width int, style terminal.Style)
	PlaceImage(x, y, w, h int, png []byte)
	Show()
	CopyToClipboard(text string)
	Suspend() error
	Resume() (int, int, error)
}

type runConfig struct {
	theme  Theme
	fps    int
	scheme ColorScheme
	inline bool
	in     *os.File
	out    *os.File
	mouse  MouseMode
}

// Option configures Run or NewProgram.
type Option func(*runConfig)

// WithTheme sets the application theme.
func WithTheme(theme Theme) Option {
	return func(c *runConfig) { c.theme = theme }
}

// WithFPS caps the frame rate at fps without redrawing an idle program. Zero
// (the default) is event-driven: a frame is drawn on input or when
// Redraw/RedrawIn asks for one.
func WithFPS(fps int) Option {
	return func(c *runConfig) { c.fps = max(fps, 0) }
}

// WithColorScheme overrides terminal light/dark detection for adaptive colors.
func WithColorScheme(s ColorScheme) Option {
	return func(c *runConfig) { c.scheme = s }
}

// WithIO runs the program on the given terminal files instead of os.Stdin and
// os.Stdout. Nil means the standard stream.
func WithIO(in, out *os.File) Option {
	return func(c *runConfig) {
		c.in = in
		c.out = out
	}
}

// MouseMode selects how much pointer input the terminal reports.
type MouseMode int

const (
	// MouseClick reports clicks, the wheel, and motion while a button is held.
	// It is the default.
	MouseClick MouseMode = iota + 1
	// MouseAll also reports idle pointer motion for hover effects.
	MouseAll
	// MouseOff disables pointer reporting so the terminal can select text
	// natively.
	MouseOff
)

// WithMouse sets the terminal pointer reporting mode. The default is
// MouseClick.
func WithMouse(mode MouseMode) Option {
	return func(c *runConfig) { c.mouse = mode }
}

// WithInline keeps the program in the main screen. The default enters the
// alternate screen and restores it on exit. Inline mode scrolls the viewport
// clear, draws over that space, and leaves the last frame in the scrollback
// with the cursor under it.
func WithInline() Option {
	return func(c *runConfig) { c.inline = true }
}

// Program is a running-capable handle for a draw function. Use it when
// background goroutines need to hand updates to the UI; for simple apps
// Run is enough.
type Program struct {
	draw     DrawFunc
	opts     []Option
	posts    chan func()
	wake     chan struct{}
	done     chan struct{}
	quit     chan struct{}
	quitOnce sync.Once
	reason   ExitReason
}

// NewProgram creates a Program for app. Call Run to start it.
func NewProgram(app App, opts ...Option) *Program {
	return &Program{
		draw:  app.Draw,
		opts:  opts,
		posts: make(chan func(), 32),
		wake:  make(chan struct{}, 1),
		done:  make(chan struct{}),
		quit:  make(chan struct{}),
	}
}

// Run creates a terminal and calls app.Draw once per frame until the
// app calls Frame.Quit, presses Ctrl+C, or ctx is canceled. It returns
// ctx.Err() on cancellation and nil for Quit, Ctrl+C, and SIGINT, SIGTERM,
// and SIGHUP after restoring the terminal.
func Run(ctx context.Context, app App, opts ...Option) error {
	return NewProgram(app, opts...).Run(ctx)
}

// Run owns the terminal until the draw loop exits and should be called
// once. It stops cleanly when ctx is canceled, returning ctx.Err(). Quit,
// Ctrl+C, and SIGINT, SIGTERM, and SIGHUP return nil after the terminal is
// restored. Exit reports which of those happened. A nil ctx means
// context.Background().
func (p *Program) Run(ctx context.Context) error {
	if ctx == nil {
		ctx = context.Background()
	}
	defer close(p.done)
	if err := ctx.Err(); err != nil {
		return err
	}

	cfg := runConfig{theme: DefaultTheme(), scheme: detectColorScheme(), mouse: MouseClick}
	for _, opt := range p.opts {
		opt(&cfg)
	}
	cfg.theme = cfg.theme.resolve(cfg.scheme)
	screen, err := newScreen(cfg.inline, cfg.in, cfg.out, cfg.mouse)
	if err != nil {
		return err
	}
	w, h := screen.Size()
	eng := &engine{
		screen: screen,
		buf:    newBuffer(w, h),
		prev:   newBuffer(w, h),
		theme:  cfg.theme,
		fps:    cfg.fps,
		scheme: cfg.scheme,
		posts:  p.posts,
		wake:   p.wake,
		quit:   p.quit,
	}
	eng.buf.scheme = eng.scheme
	err = eng.run(ctx, p.draw)
	switch {
	case errors.Is(err, errQuit):
		p.reason = ExitQuit
		return nil
	case errors.Is(err, errInterrupt):
		p.reason = ExitInterrupt
		return nil
	case errors.Is(err, errSignal):
		p.reason = ExitSignal
		return nil
	default:
		return err
	}
}

// Exit reports why the last Run returned nil.
// ExitNone means Run has not been called, it returned an error, or the
// input stream closed.
func (p *Program) Exit() ExitReason { return p.reason }

// Post schedules fn to run on the draw goroutine before the next frame, then
// wakes the loop. It is safe to call from any goroutine. Values posted after
// Run returns are dropped.
func (p *Program) Post(fn func()) {
	if fn == nil {
		return
	}
	select {
	case p.posts <- fn:
	case <-p.done:
	}
}

// Redraw wakes the loop to draw another frame. It is safe to call from any
// goroutine.
func (p *Program) Redraw() {
	select {
	case p.wake <- struct{}{}:
	default:
	}
}

// Quit stops the program cleanly and restores the terminal. It is safe to
// call from any goroutine, including before Run starts.
func (p *Program) Quit() {
	p.quitOnce.Do(func() { close(p.quit) })
}

// engine applies an idle-triggered full repaint so external programs or
// overlays drawing over the terminal are erased by the next frame.
var idleRepaintAfter = 500 * time.Millisecond

type engine struct {
	screen screenBackend
	buf    *Buffer
	prev   *Buffer
	theme  Theme
	fps    int
	scheme ColorScheme
	posts  <-chan func()
	wake   <-chan struct{}
	quit   <-chan struct{}
}

func (t *engine) run(parent context.Context, draw DrawFunc) error {
	ctx, stop := signal.NotifyContext(parent, os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	defer stop()

	events := make(chan terminal.Event, 32)
	done := make(chan struct{})
	go t.poll(events, done)

	defer func() {
		if r := recover(); r != nil {
			fmt.Fprintf(os.Stderr, "onyx: panic in draw loop: %v\n", r)
			panic(r)
		}
	}()
	defer t.screen.Fini()
	defer func() {
		close(done)
		t.screen.Interrupt()
	}()

	var minInterval time.Duration
	if t.fps > 0 {
		minInterval = time.Second / time.Duration(t.fps)
		if minInterval <= 0 {
			minInterval = time.Millisecond
		}
	}

	frame := newFrame(t.buf, t.theme)
	frame.copyFn = func(text string) { t.screen.CopyToClipboard(text) }
	last := time.Now()
	var next time.Time
	frame.redrawFn = func(d time.Duration) {
		if d < 0 {
			d = 0
		}
		deadline := time.Now().Add(d)
		if next.IsZero() || deadline.Before(next) {
			next = deadline
		}
	}

	timer := time.NewTimer(time.Hour)
	if !timer.Stop() {
		select {
		case <-timer.C:
		default:
		}
	}
	defer timer.Stop()
	armTimer := func(d time.Duration) <-chan time.Time {
		if !timer.Stop() {
			select {
			case <-timer.C:
			default:
			}
		}
		timer.Reset(d)
		return timer.C
	}

	render := func(pending *[]event) error {
		hadInput := len(*pending) > 0
		idle := time.Since(last)
		frame.events = *pending
		frame.delta = idle
		last = time.Now()
		frame.elapsed += frame.delta
		if idle >= idleRepaintAfter {
			t.prev.invalidate()
		}
		frame.quit = false
		frame.painting = false
		frame.drawPass(draw)
		*pending = (*pending)[:0]
		// Input is visible on the first pass. Draw once more with no events
		// so state changed after Frame.Draw is in the same presented frame.
		// Frame.Painting is true only on that second pass.
		if hadInput && !frame.quit {
			frame.events = nil
			frame.delta = 0
			frame.painting = true
			frame.drawPass(draw)
		}
		if frame.redrawNeeded && !frame.quit {
			frame.events = nil
			frame.delta = 0
			frame.painting = true
			frame.drawPass(draw)
		}
		frame.painting = false
		for len(frame.suspends) > 0 && !frame.quit {
			fns := frame.suspends
			frame.suspends = nil
			for _, fn := range fns {
				if err := t.suspend(fn); err != nil {
					return err
				}
			}
			frame.events = nil
			frame.delta = 0
			frame.quit = false
			frame.drawPass(draw)
			if frame.redrawNeeded && !frame.quit {
				frame.painting = true
				frame.drawPass(draw)
			}
		}
		if frame.cursorVisible {
			t.screen.ShowCursor(frame.cursorX, frame.cursorY)
		} else {
			t.screen.HideCursor()
		}
		t.buf.present(t.screen, t.prev)
		if frame.quit {
			return errQuit
		}
		return nil
	}

	pending := make([]event, 0, 16)
	if err := render(&pending); err != nil {
		return err
	}
	last = time.Now()
	dirty := false

	jobC, stopJob := jobControl()
	defer stopJob()

	for {
		now := time.Now()
		if !next.IsZero() && !now.Before(next) {
			next = time.Time{}
			dirty = true
		}
		if dirty && (minInterval == 0 || now.Sub(last) >= minInterval) {
			if err := render(&pending); err != nil {
				return err
			}
			last = time.Now()
			dirty = false
		}

		var timerC <-chan time.Time
		wait := time.Duration(-1)
		if !next.IsZero() {
			wait = max(time.Until(next), 0)
		}
		if dirty && minInterval > 0 {
			rateWait := max(time.Until(last.Add(minInterval)), 0)
			if wait < 0 || rateWait < wait {
				wait = rateWait
			}
		}
		if wait >= 0 {
			timerC = armTimer(wait)
		} else {
			timer.Stop()
		}

		select {
		case <-ctx.Done():
			if err := parent.Err(); err != nil {
				return err
			}
			return errSignal
		case <-t.quit:
			return errQuit
		case <-jobC:
			if err := t.jobControlSuspend(jobC); err != nil {
				return err
			}
			dirty = true
		case fn := <-t.posts:
			if fn != nil {
				fn()
			}
		drainPosts:
			for {
				select {
				case fn := <-t.posts:
					if fn != nil {
						fn()
					}
				default:
					break drainPosts
				}
			}
			dirty = true
		case <-t.wake:
			dirty = true
		case <-timerC:
			if !next.IsZero() && !time.Now().Before(next) {
				next = time.Time{}
				dirty = true
			}
		case ev, ok := <-events:
			if !ok {
				return nil
			}
			if err := t.collect(&pending, ev); err != nil {
				return err
			}
			dirty = true
		drain:
			for {
				select {
				case ev, ok := <-events:
					if !ok {
						return nil
					}
					if err := t.collect(&pending, ev); err != nil {
						return err
					}
				default:
					break drain
				}
			}
		}
	}
}

func (t *engine) collect(pending *[]event, ev terminal.Event) error {
	switch {
	case ev.Err != nil:
		return ev.Err
	case ev.Kind == terminal.KindResize:
		t.resize(ev.Width, ev.Height)
	case ev.Kind == terminal.KindFocus:
		if ev.Focused {
			t.forceRepaint()
		}
		return nil
	case ev.Kind == terminal.KindKey && Key(ev.Key) == KeyCtrlC:
		return errInterrupt
	}
	*pending = append(*pending, toEvent(ev))
	return nil
}

func (t *engine) suspend(fn func() error) (err error) {
	if err = t.screen.Suspend(); err != nil {
		return err
	}
	resumed := false
	defer func() {
		if resumed {
			return
		}
		w, h, _ := t.screen.Resume()
		t.resize(w, h)
		t.forceRepaint()
	}()
	if fn != nil {
		err = fn()
	}
	w, h, rerr := t.screen.Resume()
	resumed = true
	t.resize(w, h)
	t.forceRepaint()
	if err != nil {
		return err
	}
	return rerr
}

func (t *engine) resize(w, h int) {
	w = max(w, 0)
	h = max(h, 0)
	if t.buf.area.Width == w && t.buf.area.Height == h {
		return
	}
	t.buf.resize(w, h)
	t.screen.Sync()
}

// forceRepaint drops the diff baseline after the terminal was restored from
// a suspended/child program, so the next frame repaints every cell instead of
// leaving the cleared alternate screen blank.
func (t *engine) forceRepaint() {
	t.prev.invalidate()
}

func (t *engine) poll(events chan<- terminal.Event, done <-chan struct{}) {
	defer close(events)
	for {
		select {
		case <-done:
			return
		default:
		}
		ev, ok := t.screen.PollEvent()
		if !ok {
			return
		}
		select {
		case <-done:
			return
		case events <- ev:
		}
	}
}
