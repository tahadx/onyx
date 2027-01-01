// Package onyx is an idiomatic, immediate-mode TUI framework for Go with a
// zero-dependency, standard-library terminal backend.
//
// Version is 0.1.0; the API may break before 1.0.0.
// Style.Render colors CLI text for os.Stdout. RenderTo colors for the writer
// you pass. A terminal
// file is colored. A pipe, a file, or any other writer stays plain unless
// FORCE_COLOR or CLICOLOR_FORCE requests color. NO_COLOR disables it.
//
// An App (or a DrawFunc callback) owns each frame: read input, update your
// state, and call Frame.Draw with a widget tree. App has a Draw(*Frame)
// method; DrawFunc adapts a plain function. Widgets are plain Go structs; keep
// interactive widgets as fields of your app and pass the same pointer every
// frame.
//
//	type counter struct {
//		count int
//		inc   onyx.Button
//		reset onyx.Button
//	}
//
//	func (c *counter) Draw(f *onyx.Frame) {
//		c.inc.Label = fmt.Sprintf("count: %d", c.count)
//		c.reset.Label = "reset"
//		f.Draw(onyx.Block{
//			Title:       " counter ",
//			Border:      onyx.BorderAll,
//			BorderStyle: onyx.BorderRounded,
//			Padding:     1,
//			Child: onyx.Column{
//				Gap: 1,
//				Children: []onyx.Widget{
//					&c.inc,
//					&c.reset,
//					onyx.Text{
//						Text:  "tab focus · enter/space/click activate · q quit",
//						Style: f.Theme().Muted,
//					},
//				},
//			},
//		})
//		if c.inc.Activated() {
//			c.count++
//		}
//		if c.reset.Activated() {
//			c.count = 0
//		}
//		for _, k := range f.Keys() {
//			if k == 'q' || k == onyx.KeyEscape {
//				f.Quit()
//			}
//		}
//	}
//
//	func main() {
//		c := &counter{}
//		if err := onyx.Run(context.Background(), c); err != nil {
//			log.Fatal(err)
//		}
//	}
//
// Widgets are values with Draw(f *Frame, area Rect). Interactive widgets are
// pointer structs kept on the app; display widgets are value structs. Input
// results are queried after Frame.Draw through methods that reset on the next
// Draw: Focused, Changed for user input that changes a value or selection,
// Activated for the primary action, and Submitted for text commit. Setters do
// not report Changed. A frame that had input runs Draw twice before it is
// presented. Painting is true only on the extra pass, which has no input, so
// state changes made after Frame.Draw are in the presented frame; a modal
// opening or closing focus also triggers a paint pass. Put side effects on the
// pass where Painting is false.
//
// Keys are read with Frame.Keys and marked handled with Frame.ConsumeKey.
// Printable unmodified keys are rune values ('q', ' '); named keys are Key
// constants such as KeyEnter and KeyDown. Modifiers are first class: Ctrl,
// Alt, and Shift construct modified keys, Mods reports them, Rune returns the
// base rune, and String returns a readable name. Bracketed paste arrives as
// paste events through Pastes and ConsumePastes, never as key presses; Input
// and TextArea consume paste atomically. Pointer state is one Mouse snapshot
// from Frame.Mouse with X, Y, Known, Moved, Clicked, Released, Down, Button,
// Wheel, WheelX, and Mods; ConsumeMouse claims handled pointer input. WithMouse
// selects clicks/drags (default), all motion, or no mouse reporting.
//
// Layout uses Column, Row, and Block with natural sizes: text, input, buttons,
// and progress bars take their content size, while lists, tables, TextArea,
// and Scroll fill leftover space. Width and Height fix a widget's size,
// MaxWidth and MaxHeight cap it, PercentWidth and PercentHeight take a
// percentage, MinWidth and MinHeight set a floor, Weight divides leftover
// space proportionally, Space expands across leftover space, and Center
// centers natural or filling widgets. Custom widgets with a natural size
// implement Measurer and return a Size. Block borders support several glyph
// styles, title alignment, per-axis padding, title styling and opaque
// surfaces: setting Block.Style.BG fills the block and propagates that
// background to every child. Dialog accepts a Child widget tree with optional
// Width/Height/Padding and paints on Theme.Surface by default. Lists support
// rich two-line rows with Spans, Prefix, right-aligned Suffix and muted Detail.
// Styling is theme-driven: a zero Style resolves through the frame theme, and
// Style fields are plain overrides, including adaptive Color values from
// LightDark. Theme adds Surface, SurfaceAlt, BorderMuted, Code and InlineCode
// alongside the original slots, and Buffer.PushBackground/PopBackground extend
// background inheritance to custom drawing. Markdown code blocks fill
// Theme.Code across the full width and inline code uses Theme.InlineCode. Text.Spans renders inline styled runs that wrap together.
// Under NO_COLOR the TUI drops color but keeps text attributes and
// focus/selection weight.
//
// Focus is pointer identity and clips to the visible viewport. Tab/Shift+Tab
// cycle focus; clicking focuses the topmost visible widget. SetFocus moves
// focus before drawing the tree; SetFocus(nil) clears it. Focus and SetFocus
// panic for non-comparable widget values. Overlay paints a non-modal popup
// above the tree and routes pointer input inside its area to that layer. Modal
// paints a modal layer that blocks key and pointer input below it, traps Tab, and
// restores the previous focus when it closes; its owner must be a comparable
// pointer. Scroll reveals a newly focused descendant and reports
// ContentHeight, VisibleHeight, and MaxOffset for scrollbars. Scroll can also
// be Focusable for keyboard scrolling and draw a Scrollbar in its last column.
// Buffer.PutText draws clipped text with an ellipsis; WrapText word-wraps
// plain text by cell width.
//
// Text editing is grapheme aware with soft wrap, selection, clipboard
// copy/cut, undo/redo, and atomic paste. Input supports masking and Changed.
// Form renders all of its fields together as a normal form: text, choice, and
// yes/no controls are focusable, Tab moves between them, app-owned Error
// messages paint under fields and block Submitted, and Field.Value syncs in
// both directions. Focused inputs paint a Selection background and active
// form labels use the accent style.
//
// For background updates, NewProgram returns a handle whose Post method runs
// a closure on the draw goroutine before the next frame, whose Redraw method
// wakes the loop, and whose Quit method stops it cleanly from any goroutine.
// Run returns nil for Quit, Ctrl+C, and SIGINT, SIGTERM, and SIGHUP,
// and returns ctx.Err() when ctx is canceled. Exit reports which nil reason
// occurred. WithFPS throttles requested frames without redrawing while idle;
// RedrawIn works in both modes. Frame.Suspend leaves the terminal, runs a
// function, resumes, and redraws. SIGTSTP restores the terminal and stops the
// process; SIGCONT resumes and redraws. WithIO selects terminal files instead
// of os.Stdin and os.Stdout.
//
// NewTestFrame provides the same per-frame pipeline without a terminal:
//
//	f := onyx.NewTestFrame(40, 3)
//	var in onyx.Input
//	f.Type("hello")
//	f.Draw(func(fr *onyx.Frame) { in.Draw(fr, fr.Rect()) })
//	f.AssertText(t, "hello")
package onyx
