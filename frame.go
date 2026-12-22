package onyx

import "time"

// Frame is the per-frame context handed to Draw. It carries the screen size,
// this frame's input, the active theme, and the buffer widgets draw into.
type Frame struct {
	buf     *Buffer
	events  []event
	theme   Theme
	delta   time.Duration
	elapsed time.Duration

	redrawFn func(time.Duration)
	copyFn   func(string)
	quit     bool

	cursorX, cursorY int
	cursorVisible    bool

	baseMouse Mouse
	mouse     Mouse
	mouseHeld MouseButton
	mouseUsed mouseFlags

	focusID     Widget
	focusLayer  int
	focusLocked bool
	fallback    Widget
	regions     []focusRegion
	region2     []focusRegion

	overlays []overlayPaint

	// Layer routing. Layer 0 is the widget tree; overlay i paints in layer i+1.
	layer       int
	modalFloor  int
	prevLayers  []layerInfo
	currLayers  []layerInfo
	modalStack  []modalEntry
	widgetDepth int

	painting     bool
	redrawNeeded bool
	suspends     []func() error
}

type layerInfo struct {
	owner Widget
	area  Rect
	modal bool
}

type modalEntry struct {
	owner Widget
	saved Widget
	layer int
}

func newFrame(buf *Buffer, theme Theme) *Frame {
	return &Frame{buf: buf, theme: theme}
}

// Rect returns the full screen area.
func (f *Frame) Rect() Rect {
	return f.buf.area
}

// Theme returns the active theme.
func (f *Frame) Theme() Theme {
	return f.theme
}

// SetTheme replaces the theme for this and following frames, resolving
// adaptive colors for the frame's color scheme. Call it from Draw before
// drawing widgets to follow a live theme change.
func (f *Frame) SetTheme(theme Theme) {
	f.theme = theme.resolve(f.buf.scheme)
	f.buf.background = f.theme.Background
}

// Buffer returns the frame's off-screen buffer, for custom cell drawing.
func (f *Frame) Buffer() *Buffer {
	return f.buf
}

// Time returns the elapsed time since Draw started. It stays zero on a
// TestFrame unless the test advances it.
func (f *Frame) Time() time.Duration {
	return f.elapsed
}

// Quit stops the draw loop after the current frame.
func (f *Frame) Quit() {
	f.quit = true
}

// Copy writes text to the system clipboard using OSC 52. Terminals without
// OSC 52 support ignore the sequence.
func (f *Frame) Copy(text string) {
	if f.copyFn != nil {
		f.copyFn(text)
	}
}

// Redraw requests another frame immediately.
func (f *Frame) Redraw() {
	f.RedrawIn(0)
}

// RedrawIn asks the loop to draw another frame after d, even when no input
// arrives. Use it for clocks or timers.
func (f *Frame) RedrawIn(d time.Duration) {
	if f.redrawFn != nil {
		f.redrawFn(d)
	}
}

// Painting reports whether this Draw is an extra paint pass: the second pass
// of a frame that had input, or a pass after a modal layer opens or closes
// focus. That pass has no keys and no edge queries. It exists so changes made
// after Frame.Draw are in the frame that is presented. Side effects belong on the
// pass where Painting is false, usually behind an edge query such as
// Submitted or Activated. Suspend is ignored while Painting is true.
func (f *Frame) Painting() bool { return f.painting }

// Suspend runs fn after this frame's draw passes, with the terminal restored
// to cooked mode and the main screen. The TUI resumes and draws again when fn
// returns. Use it to run a pager or editor. Call it from Draw when Painting
// is false. A nil fn is ignored. An error from fn is returned from Run.
func (f *Frame) Suspend(fn func() error) {
	if fn == nil || f == nil || f.painting {
		return
	}
	f.suspends = append(f.suspends, fn)
}

// Draw draws the widget tree rooted at w using the full screen area.
// Applications call it once per frame with their root layout. Overlays and
// modal layers registered before or while w draws are painted before Draw
// returns, so application handlers that run after Draw see input already
// processed by overlay widgets.
func (f *Frame) Draw(w Widget) {
	f.widgetDepth++
	if w != nil {
		w.Draw(f, f.buf.area)
	}
	if len(f.overlays) > 0 {
		f.flushOverlays()
	}
	f.widgetDepth--
}

func (f *Frame) drawPass(draw DrawFunc) {
	f.focusLocked = false
	f.fallback = nil
	f.redrawNeeded = false
	f.overlays = f.overlays[:0]
	f.currLayers = f.currLayers[:0]
	f.modalFloor = layerModalFloor(f.prevLayers)
	f.layer = 0
	f.trackMouse()
	f.mouse = f.mouseForLayer(f.baseMouse, 0)
	f.applyFocus()
	f.cursorVisible = false
	f.buf.background = f.theme.Background
	f.buf.clear()
	if f.theme.Background != ColorReset {
		f.buf.Fill(Cell{Sym: " ", Style: Style{BG: f.theme.Background}})
	}
	f.widgetDepth = 0
	draw(f)
	if len(f.overlays) > 0 {
		f.flushOverlays()
	}
	f.endFocus()
	f.prevLayers = append(f.prevLayers[:0], f.currLayers...)
}
