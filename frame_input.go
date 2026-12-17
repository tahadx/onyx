package onyx

func (f *Frame) keysVisible() bool {
	return f.widgetDepth == 0 || f.layer >= f.modalFloor
}

// Keys returns every unconsumed key press since the previous frame, in order.
// Printable keys are rune values ('q', ' '); named keys are Key constants such
// as KeyEnter and KeyDown. Modified keys are built with Ctrl, Alt, and Shift.
// While a modal layer is drawn, widgets below it receive no keys.
func (f *Frame) Keys() []Key {
	if !f.keysVisible() {
		return nil
	}
	var out []Key
	for _, e := range f.events {
		if !e.consumed && e.kind == eventKey {
			out = append(out, e.key)
		}
	}
	return out
}

// ConsumeKey marks the first unconsumed matching key as handled so widgets
// and application code later in the frame do not see it. It reports whether a
// matching key was found.
func (f *Frame) ConsumeKey(k Key) bool {
	if !f.keysVisible() {
		return false
	}
	for i := range f.events {
		if !f.events[i].consumed && f.events[i].kind == eventKey && f.events[i].key == k {
			f.events[i].consumed = true
			return true
		}
	}
	return false
}

// Pastes returns the text of every unconsumed bracketed paste since the
// previous frame, in order. Paste is never split into key presses, so pasted
// text cannot trigger key shortcuts. Applications that accept paste outside a
// text widget read Pastes after Frame.Draw.
func (f *Frame) Pastes() []string {
	if !f.keysVisible() {
		return nil
	}
	var out []string
	for _, e := range f.events {
		if !e.consumed && e.kind == eventPaste {
			out = append(out, e.paste)
		}
	}
	return out
}

// ConsumePastes marks every unconsumed paste as handled and returns its text
// in order. Focused text widgets call it and insert the text atomically.
func (f *Frame) ConsumePastes() []string {
	if !f.keysVisible() {
		return nil
	}
	var out []string
	for i := range f.events {
		if !f.events[i].consumed && f.events[i].kind == eventPaste {
			f.events[i].consumed = true
			out = append(out, f.events[i].paste)
		}
	}
	return out
}
