package onyx

type mouseFlags uint8

const (
	mouseClick mouseFlags = 1 << iota
	mouseRelease
	mouseDown
	mouseMoved
	mouseWheel
)

// Mouse returns this frame's pointer state. Widgets under an active modal
// layer do not receive pointer interaction; inside Frame.Draw, pointer
// interaction is also blocked under a higher overlay. Edges and wheel deltas
// claimed with ConsumeMouse are cleared for handlers that run later.
// Application handlers after Frame.Draw see unconsumed pointer input.
func (f *Frame) Mouse() Mouse {
	return f.mouseWithFlags()
}

func (f *Frame) mouseWithFlags() Mouse {
	var m Mouse
	if f.widgetDepth > 0 {
		m = f.mouse
	} else {
		m = f.baseMouse
	}
	if f.mouseUsed&mouseClick != 0 {
		m.Clicked = false
	}
	if f.mouseUsed&mouseRelease != 0 {
		m.Released = false
	}
	if f.mouseUsed&mouseDown != 0 {
		m.Down = false
	}
	if f.mouseUsed&mouseMoved != 0 {
		m.Moved = false
	}
	if f.mouseUsed&mouseWheel != 0 {
		m.Wheel = 0
		m.WheelX = 0
	}
	return m
}

// ConsumeMouse marks the pointer edges, held button, motion, and wheel delta
// visible to the current widget as handled. Later widgets and application
// handlers do not see those fields again this frame. Use it after handling a
// click or wheel event in a custom widget.
func (f *Frame) ConsumeMouse() {
	m := f.mouseWithFlags()
	if m.Clicked {
		f.mouseUsed |= mouseClick
	}
	if m.Released {
		f.mouseUsed |= mouseRelease
	}
	if m.Down {
		f.mouseUsed |= mouseDown
	}
	if m.Moved {
		f.mouseUsed |= mouseMoved
	}
	if m.Wheel != 0 || m.WheelX != 0 {
		f.mouseUsed |= mouseWheel
	}
}

// SetCursor shows the terminal cursor at the given cell for this frame.
func (f *Frame) SetCursor(x, y int) {
	f.cursorX, f.cursorY = x, y
	f.cursorVisible = true
}

func (f *Frame) trackMouse() {
	f.baseMouse.Clicked = false
	f.baseMouse.Released = false
	f.baseMouse.Button = f.mouseHeld
	f.baseMouse.Wheel = 0
	f.baseMouse.WheelX = 0
	f.baseMouse.Moved = false
	f.mouseUsed = 0
	for _, e := range f.events {
		if e.kind != eventMouse {
			continue
		}
		f.baseMouse.X, f.baseMouse.Y, f.baseMouse.Known = e.x, e.y, true
		f.baseMouse.Mods = e.mods
		if e.moved {
			f.baseMouse.Moved = true
		}
		if e.wheel != 0 {
			f.baseMouse.Wheel += e.wheel
		}
		if e.wheelX != 0 {
			f.baseMouse.WheelX += e.wheelX
		}
		if e.button == ButtonNone {
			continue
		}
		if e.down {
			if f.mouseHeld == ButtonNone {
				f.baseMouse.Clicked = true
				f.baseMouse.Button = e.button
				f.baseMouse.Mods = e.mods
				f.mouseHeld = e.button
			}
		} else if f.mouseHeld != ButtonNone {
			f.baseMouse.Released = true
			f.baseMouse.Button = e.button
			f.baseMouse.Mods = e.mods
			f.mouseHeld = ButtonNone
		}
	}
	f.baseMouse.Down = f.mouseHeld != ButtonNone
}

func (f *Frame) mouseForLayer(base Mouse, layer int) Mouse {
	blocked := f.modalFloor > 0 && layer < f.modalFloor
	if !blocked && base.Known {
		for i, l := range f.prevLayers {
			if i+1 <= layer {
				continue
			}
			if l.area.Contains(base.X, base.Y) {
				blocked = true
				break
			}
		}
	}
	if !blocked {
		return base
	}
	return Mouse{X: base.X, Y: base.Y, Known: base.Known, Mods: base.Mods}
}

// takeWheel returns the frame's vertical wheel delta once, so nested widgets
// do not both scroll for the same gesture. It is internal; Mouse still reports
// the raw wheel value for application handlers that have not consumed it.
func (f *Frame) takeWheel() int {
	m := f.mouseWithFlags()
	if m.Wheel == 0 {
		return 0
	}
	f.mouseUsed |= mouseWheel
	return m.Wheel
}
