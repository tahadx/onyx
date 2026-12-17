package onyx

// overlayPaint is one popup drawn after the widget tree, unclipped by parents.
type overlayPaint struct {
	owner Widget
	area  Rect
	paint func(*Frame, Rect)
	modal bool
}

// Overlay registers a non-modal popup painted after the rest of the widget
// tree, above parent clips and clamped to the screen. Pointer input inside the
// visible area is routed to the overlay instead of widgets underneath; a click
// focuses the topmost focusable widget inside it, or owner when the overlay has
// no focusable child. Register it before or during Frame.Draw so paint runs
// after the tree and before Frame.Draw returns; layers registered later in
// Draw paint after the widget tree at the end of the frame. Interactive
// widgets inside paint register with Focus normally.
func (f *Frame) Overlay(owner Widget, area Rect, paint func(*Frame, Rect)) {
	f.registerOverlay(owner, area, paint, false)
}

// Modal registers a modal layer painted like Overlay. owner must be a
// comparable pointer that stays the same every frame. While a modal layer is
// drawn, widgets below it receive no keyboard or pointer input and cannot take
// focus; Tab cycles only inside the modal and any layers above it. When the
// modal is no longer drawn, focus returns to the widget that owned it before
// the modal opened. A click focuses a focusable widget inside the modal, or
// owner when it has none.
func (f *Frame) Modal(owner Widget, area Rect, paint func(*Frame, Rect)) {
	if owner == nil || !comparableWidget(owner) {
		panic("onyx: Modal owner must be a comparable pointer")
	}
	f.registerOverlay(owner, area, paint, true)
}

func (f *Frame) registerOverlay(owner Widget, area Rect, paint func(*Frame, Rect), modal bool) {
	if f == nil || paint == nil || area.Width <= 0 || area.Height <= 0 {
		return
	}
	f.overlays = append(f.overlays, overlayPaint{owner: owner, area: area, paint: paint, modal: modal})
}

func layerModalFloor(layers []layerInfo) int {
	floor := 0
	for i, l := range layers {
		if l.modal {
			floor = i + 1
		}
	}
	return floor
}

func (f *Frame) flushOverlays() {
	const maxLayers = 64
	buf := f.buf
	if buf == nil {
		f.overlays = nil
		return
	}
	savedClip := buf.clip
	savedStack := append([]Rect(nil), buf.clips...)
	savedLayer := f.layer
	savedMouse := f.mouse
	buf.clip = buf.area
	buf.clips = buf.clips[:0]
	for len(f.overlays) > 0 && len(f.currLayers) < maxLayers {
		pending := f.overlays
		f.overlays = nil
		for _, o := range pending {
			if o.paint == nil || o.area.Width <= 0 || o.area.Height <= 0 {
				continue
			}
			visible := o.area.Intersection(buf.area)
			if visible.Width <= 0 || visible.Height <= 0 {
				continue
			}
			layer := len(f.currLayers) + 1
			f.currLayers = append(f.currLayers, layerInfo{owner: o.owner, area: visible, modal: o.modal})
			if o.modal && o.owner != nil {
				if !modalStackContains(f.modalStack, o.owner) {
					f.modalStack = append(f.modalStack, modalEntry{owner: o.owner, saved: f.focusID, layer: f.focusLayer})
					f.focusID = nil
					f.focusLayer = 0
					f.redrawNeeded = true
				}
				if f.modalFloor < layer {
					f.modalFloor = layer
				}
			}
			f.layer = layer
			f.mouse = f.mouseForLayer(f.baseMouse, layer)
			if o.owner != nil && comparableWidget(o.owner) {
				f.appendOverlayRegion(o.owner, o.area, layer)
			}
			buf.PushClip(visible)
			f.widgetDepth++
			o.paint(f, visible)
			f.widgetDepth--
			buf.PopClip()
		}
	}
	f.overlays = nil
	buf.clip = savedClip
	buf.clips = savedStack
	f.layer = savedLayer
	f.mouse = savedMouse
}

func modalStackContains(stack []modalEntry, owner Widget) bool {
	for _, e := range stack {
		if e.owner == owner {
			return true
		}
	}
	return false
}
