package onyx

import (
	"reflect"
	"slices"
)

type focusRegion struct {
	w       Widget
	area    Rect // area requested by the widget, outside clip
	visible Rect // clipped hit area; zero when entirely clipped
	layer   int
}

// Focus registers w as focusable in area and reports whether w currently owns
// focus. Tab and Shift+Tab cycle through registered widgets, and a left click
// focuses the topmost visible registered widget under the pointer. Widgets
// must pass the same pointer every frame. A nil widget is not focusable. A
// widget value that is not comparable panics; pass a pointer. A modal layer
// restricts focus to widgets drawn in that layer.
func (f *Frame) Focus(w Widget, area Rect) bool {
	if w == nil {
		return false
	}
	if !comparableWidget(w) {
		panic("onyx: Focus widget is not comparable; pass a pointer to the same value every frame")
	}
	layer := f.layer
	f.registerRegion(w, area, layer)
	if layer < f.modalFloor {
		return false
	}
	if f.focusID == w {
		f.focusLayer = layer
		return true
	}
	if f.focusID == nil && !f.focusLocked {
		f.focusID = w
		f.focusLayer = layer
		return true
	}
	if !f.focusLocked && f.modalFloor > 0 && f.focusLayer < f.modalFloor {
		f.focusID = w
		f.focusLayer = layer
		return true
	}
	return false
}

func (f *Frame) registerRegion(w Widget, area Rect, layer int) {
	r := f.newRegion(w, area, layer)
	for i := range f.region2 {
		if f.region2[i].w == w {
			f.region2[i] = r
			return
		}
	}
	f.region2 = append(f.region2, r)
}

// appendOverlayRegion adds a click-focus fallback for an overlay owner
// without replacing the owner's own region from the widget tree.
func (f *Frame) appendOverlayRegion(w Widget, area Rect, layer int) {
	f.region2 = append(f.region2, f.newRegion(w, area, layer))
}

func (f *Frame) newRegion(w Widget, area Rect, layer int) focusRegion {
	visible := area
	if f.buf != nil {
		visible = area.Intersection(f.buf.clip)
	}
	if visible.Width <= 0 || visible.Height <= 0 {
		visible = Rect{}
	}
	return focusRegion{w: w, area: area, visible: visible, layer: layer}
}

// SetFocus moves focus to w for this Draw and later ones. Call it before
// drawing the tree, passing the same pointer the widget uses to register. Nil
// clears focus for this Draw so the first widget does not take it. A
// non-comparable w panics.
// A widget that is not registered by the end of the Draw loses focus.
func (f *Frame) SetFocus(w Widget) {
	if w != nil && !comparableWidget(w) {
		panic("onyx: SetFocus widget is not comparable; pass a pointer to the same value every frame")
	}
	f.focusID = w
	f.focusLayer = 0
	f.focusLocked = true
}

func comparableWidget(w Widget) bool {
	return reflect.TypeOf(w).Comparable()
}

// FocusFallback marks w as the fallback focus owner for this frame. It takes
// focus only when no real widget claims it, and keeps focus when a previously
// focused widget disappears without another focusable widget taking over.
// Fallback widgets are not part of Tab or mouse traversal and must be
// comparable and stable across frames.
func (f *Frame) FocusFallback(w Widget) bool {
	if w == nil {
		return false
	}
	if !comparableWidget(w) {
		panic("onyx: FocusFallback widget is not comparable; pass a pointer to the same value every frame")
	}
	f.fallback = w
	if f.focusID == w {
		f.focusLayer = f.layer
		return true
	}
	if f.focusID == nil && !f.focusLocked {
		f.focusID = w
		f.focusLayer = f.layer
		return true
	}
	return false
}

func (f *Frame) applyFocus() {
	floor := f.modalFloor
	keep := f.events[:0]
	for _, e := range f.events {
		switch {
		case e.kind == eventKey && e.key == KeyTab:
			f.moveFocus(1, floor)
		case e.kind == eventKey && e.key == KeyBacktab:
			f.moveFocus(-1, floor)
		case e.kind == eventMouse && e.down && e.button == ButtonLeft:
			minLayer := max(floor, f.topLayerAt(e.x, e.y))
			for i := range slices.Backward(f.regions) {
				r := f.regions[i]
				if r.layer < minLayer || r.visible.Width <= 0 || r.visible.Height <= 0 {
					continue
				}
				if r.visible.Contains(e.x, e.y) {
					f.focusID = r.w
					f.focusLayer = r.layer
					break
				}
			}
			keep = append(keep, e)
		default:
			keep = append(keep, e)
		}
	}
	f.events = keep
}

func (f *Frame) topLayerAt(x, y int) int {
	layer := 0
	for i, l := range f.prevLayers {
		li := i + 1
		if li > layer && l.area.Contains(x, y) {
			layer = li
		}
	}
	return layer
}

func (f *Frame) moveFocus(dir, floor int) {
	var allowed []focusRegion
	for _, r := range f.regions {
		if r.layer >= floor {
			allowed = append(allowed, r)
		}
	}
	n := len(allowed)
	if n == 0 {
		return
	}
	cur := -1
	for i, r := range allowed {
		if r.w == f.focusID {
			cur = i
			break
		}
	}
	switch {
	case cur < 0 && dir > 0:
		cur = 0
	case cur < 0:
		cur = n - 1
	default:
		cur = (cur + dir + n) % n
	}
	f.focusID = allowed[cur].w
	f.focusLayer = allowed[cur].layer
}

func (f *Frame) endFocus() {
	if f.focusID != nil {
		found := false
		for _, r := range f.region2 {
			if r.w == f.focusID {
				f.focusLayer = r.layer
				found = true
				break
			}
		}
		if !found {
			if f.fallback != nil {
				f.focusID = f.fallback
				f.focusLayer = 0
			} else {
				f.focusID = nil
				f.focusLayer = 0
			}
		}
	}
	var current []Widget
	for _, l := range f.currLayers {
		if l.modal && l.owner != nil {
			current = append(current, l.owner)
		}
	}
	for len(f.modalStack) > 0 {
		top := f.modalStack[len(f.modalStack)-1]
		if slices.Contains(current, top.owner) {
			break
		}
		f.modalStack = f.modalStack[:len(f.modalStack)-1]
		f.redrawNeeded = true
		if top.saved == nil {
			continue
		}
		restored := false
		for _, r := range f.region2 {
			if r.w == top.saved {
				f.focusID = top.saved
				f.focusLayer = r.layer
				restored = true
				break
			}
		}
		if !restored {
			f.focusID = nil
			f.focusLayer = 0
		}
	}
	f.regions, f.region2 = f.region2, f.regions
	f.region2 = f.region2[:0]
}
