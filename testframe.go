package onyx

import (
	"fmt"
	"strings"
	"time"
)

// TestingT is the part of *testing.T the TestFrame assertions need.
type TestingT interface {
	Helper()
	Fatalf(format string, args ...any)
}

// TestFrame is a headless Frame for tests.
type TestFrame struct {
	*Frame
	events         []event
	mouseX, mouseY int
	copied         string
	suspendErr     error
}

// NewTestFrame returns a headless frame of the given size with the default
// theme resolved for a dark terminal.
func NewTestFrame(width, height int) *TestFrame {
	buf := newBuffer(width, height)
	buf.scheme = ColorSchemeDark
	theme := DefaultTheme().resolve(ColorSchemeDark)
	tf := &TestFrame{Frame: newFrame(buf, theme)}
	tf.copyFn = func(text string) { tf.copied = text }
	return tf
}

// Copied returns the last text passed to Frame.Copy.
func (tf *TestFrame) Copied() string { return tf.copied }

// Err returns the last error from Suspend during Draw.
func (tf *TestFrame) Err() error { return tf.suspendErr }

// Press queues key presses for the next Draw.
func (tf *TestFrame) Press(keys ...Key) {
	for _, k := range keys {
		tf.events = append(tf.events, event{kind: eventKey, key: k})
	}
}

// Type queues text as rune key presses for the next Draw.
func (tf *TestFrame) Type(text string) {
	for _, r := range text {
		tf.events = append(tf.events, event{kind: eventKey, key: Key(r)})
	}
}

// Click queues a left-button click at (x, y) for the next Draw.
func (tf *TestFrame) Click(x, y int) {
	tf.ClickButton(x, y, ButtonLeft)
}

// ClickButton queues a click with the given button at (x, y) for the next
// Draw.
func (tf *TestFrame) ClickButton(x, y int, button MouseButton) {
	tf.ClickMods(x, y, button, 0)
}

// ClickMods queues a click with the given button and modifiers at (x, y) for
// the next Draw.
func (tf *TestFrame) ClickMods(x, y int, button MouseButton, mods Mod) {
	tf.mouseX, tf.mouseY = x, y
	tf.events = append(tf.events,
		event{kind: eventMouse, x: x, y: y, button: button, down: true, mods: mods},
		event{kind: eventMouse, x: x, y: y, button: button, down: false, mods: mods},
	)
}

// Paste queues a bracketed paste for the next Draw. It follows the same path
// as a real terminal paste: the text arrives through Frame.Pastes or
// Frame.ConsumePastes, never as key presses.
func (tf *TestFrame) Paste(text string) {
	tf.events = append(tf.events, event{kind: eventPaste, paste: text})
}

// MouseDown queues a left-button press at (x, y) for the next Draw.
func (tf *TestFrame) MouseDown(x, y int) {
	tf.MouseDownMods(x, y, 0)
}

// MouseDownMods queues a left-button press with modifiers at (x, y) for the
// next Draw.
func (tf *TestFrame) MouseDownMods(x, y int, mods Mod) {
	tf.mouseX, tf.mouseY = x, y
	tf.events = append(tf.events, event{kind: eventMouse, x: x, y: y, button: ButtonLeft, down: true, mods: mods})
}

// MouseMove queues pointer movement to (x, y) for the next Draw.
func (tf *TestFrame) MouseMove(x, y int) {
	tf.mouseX, tf.mouseY = x, y
	tf.events = append(tf.events, event{kind: eventMouse, x: x, y: y, moved: true})
}

// MouseUp queues a left-button release at (x, y) for the next Draw.
func (tf *TestFrame) MouseUp(x, y int) {
	tf.MouseUpMods(x, y, 0)
}

// MouseUpMods queues a left-button release with modifiers at (x, y) for the
// next Draw.
func (tf *TestFrame) MouseUpMods(x, y int, mods Mod) {
	tf.mouseX, tf.mouseY = x, y
	tf.events = append(tf.events, event{kind: eventMouse, x: x, y: y, button: ButtonLeft, down: false, mods: mods})
}

// Wheel queues a vertical wheel delta for the next Draw. Positive scrolls up.
func (tf *TestFrame) Wheel(delta int) {
	tf.events = append(tf.events, event{kind: eventMouse, x: tf.mouseX, y: tf.mouseY, wheel: delta})
}

// WheelX queues a horizontal wheel delta for the next Draw. Positive scrolls
// right.
func (tf *TestFrame) WheelX(delta int) {
	tf.events = append(tf.events, event{kind: eventMouse, x: tf.mouseX, y: tf.mouseY, wheelX: delta})
}

// Resize changes the frame size immediately.
func (tf *TestFrame) Resize(w, h int) {
	tf.buf.resize(w, h)
}

// SetTheme replaces the frame theme, resolving adaptive colors for the
// frame's scheme.
func (tf *TestFrame) SetTheme(theme Theme) {
	tf.theme = theme.resolve(tf.buf.scheme)
}

// SetColorScheme sets the light/dark scheme used by adaptive colors.
func (tf *TestFrame) SetColorScheme(s ColorScheme) {
	tf.buf.scheme = s
}

// Advance moves the frame clock forward by d.
func (tf *TestFrame) Advance(d time.Duration) {
	tf.delta = d
	tf.elapsed += d
}

// Draw runs one frame through the same pipeline as the live loop: input is
// delivered on the first pass, then a second pass with Painting set paints
// state changed after Frame.Draw. The final buffer matches the presented frame.
// Suspend functions run after those passes, with no terminal to restore, and
// a repaint follows each one. The first error is kept on Err.
func (tf *TestFrame) Draw(draw DrawFunc) {
	hadInput := len(tf.events) > 0
	tf.Frame.events = tf.events
	tf.events = nil
	tf.quit = false
	tf.painting = false
	tf.suspendErr = nil
	tf.drawPass(draw)
	tf.Frame.events = nil
	if hadInput && !tf.quit {
		tf.delta = 0
		tf.painting = true
		tf.drawPass(draw)
	}
	if tf.redrawNeeded && !tf.quit {
		tf.events = nil
		tf.Frame.events = nil
		tf.delta = 0
		tf.painting = true
		tf.drawPass(draw)
	}
	tf.painting = false
	for len(tf.suspends) > 0 && tf.suspendErr == nil && !tf.quit {
		fns := tf.suspends
		tf.suspends = nil
		for _, fn := range fns {
			if err := fn(); err != nil {
				tf.suspendErr = err
				return
			}
		}
		tf.events = nil
		tf.Frame.events = nil
		tf.delta = 0
		tf.quit = false
		tf.drawPass(draw)
		if tf.redrawNeeded && !tf.quit {
			tf.Frame.events = nil
			tf.painting = true
			tf.drawPass(draw)
		}
	}
}

// Line returns row y with trailing spaces trimmed.
func (tf *TestFrame) Line(y int) string {
	if y < 0 || y >= tf.buf.area.Height {
		return ""
	}
	var sb strings.Builder
	for x := range tf.buf.area.Width {
		if sym := tf.buf.Get(x, y).Sym; sym != "" {
			sb.WriteString(sym)
		} else {
			sb.WriteByte(' ')
		}
	}
	return strings.TrimRight(sb.String(), " ")
}

// Text returns the rendered frame: rows joined by newlines, trailing spaces
// and trailing blank rows trimmed.
func (tf *TestFrame) Text() string {
	lines := make([]string, 0, tf.buf.area.Height)
	for y := range tf.buf.area.Height {
		lines = append(lines, tf.Line(y))
	}
	for len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	return strings.Join(lines, "\n")
}

// AssertText fails unless the rendered frame contains want.
func (tf *TestFrame) AssertText(t TestingT, want string) {
	t.Helper()
	got := tf.Text()
	if !strings.Contains(got, want) {
		t.Fatalf("frame does not contain %q\n--- rendered ---\n%s", want, got)
	}
}

// AssertFrame fails unless the rendered frame equals want exactly.
func (tf *TestFrame) AssertFrame(t TestingT, want string) {
	t.Helper()
	got := tf.Text()
	if got != want {
		t.Fatalf("frame mismatch\n%s", frameDiff(got, want))
	}
}

func frameDiff(got, want string) string {
	gl := strings.Split(got, "\n")
	wl := strings.Split(want, "\n")
	n := max(len(gl), len(wl))
	var sb strings.Builder
	sb.WriteString("      got | want\n")
	for i := range n {
		g, w := "", ""
		if i < len(gl) {
			g = gl[i]
		}
		if i < len(wl) {
			w = wl[i]
		}
		mark := "   "
		if g != w {
			mark = " ! "
		}
		fmt.Fprintf(&sb, "%3d %s%q | %q\n", i, mark, g, w)
	}
	return sb.String()
}

// Cursor reports where the frame placed the terminal cursor this frame.
func (tf *TestFrame) Cursor() (x, y int, ok bool) {
	return tf.cursorX, tf.cursorY, tf.cursorVisible
}
