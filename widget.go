package onyx

// App is an application with state. Widgets are fields of the app and the
// same app pointer is drawn every frame. Draw reads input from the frame,
// updates state, and draws one frame.
type App interface {
	Draw(f *Frame)
}

// DrawFunc is one frame of a stateless application: read input from the
// frame, update application state, and draw. It implements App, so a
// callback can be passed to RunContext and NewProgram.
type DrawFunc func(*Frame)

// Draw makes DrawFunc satisfy App.
func (fn DrawFunc) Draw(f *Frame) { fn(f) }

// Widget is anything that can draw itself into a rectangle. Interactive
// widgets keep their state on the widget value, so keep them as fields of
// your app and pass the same pointer every frame.
type Widget interface {
	Draw(f *Frame, area Rect)
}

// Size is a widget's preferred size inside maxW by maxH cells. Width and
// Height are the natural size; GrowWidth and GrowHeight make the widget share
// leftover space on that axis. Wrappers such as Width, Height, MaxWidth,
// Weight, and Center refine the result.
type Size struct {
	Width, Height         int
	GrowWidth, GrowHeight bool
}

// Measurer is implemented by custom widgets that have a natural size. A
// widget that does not implement Measurer fills the space it is given. The
// returned size is clamped to maxW and maxH.
type Measurer interface {
	Measure(maxW, maxH int) Size
}
