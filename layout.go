package onyx

// Column lays children out vertically. Children keep their natural height;
// children that fill space (List, Table, or a custom widget) share leftover
// height. Column stretches children to its width unless they are wrapped in
// Width.
type Column struct {
	Gap      int
	Children []Widget
}

// Row lays children out horizontally. Children keep their natural width;
// children that fill space share leftover width. Row stretches children to
// its height unless they are wrapped in Height.
type Row struct {
	Gap      int
	Children []Widget
}

// Center wraps w so it is placed in the middle of the area given to it. The
// wrapped widget keeps its natural size and the Center wrapper fills the
// available space.
func Center(w Widget) Widget {
	return centerWidget{child: w}
}

type centerWidget struct {
	child Widget
}

func (c centerWidget) measure(maxW, maxH int) metrics {
	return metrics{W: maxW, H: maxH, growW: true, growH: true}
}

// Draw centers the wrapped child in area. A child that fills its space
// (List, Table, TextArea, Scroll, or a custom fill widget) fills the whole
// area instead of collapsing to its zero natural size.
func (c centerWidget) Draw(f *Frame, area Rect) {
	if c.child == nil {
		return
	}
	cm := measureWidget(c.child, area.Width, area.Height)
	w := cm.W
	if cm.growW {
		w = area.Width
	}
	h := cm.H
	if cm.growH {
		h = area.Height
	}
	w = min(max(w, 0), area.Width)
	h = min(max(h, 0), area.Height)
	drawClipped(f, c.child, area.Centered(w, h))
}

// Width wraps w so it occupies exactly n cells across its container's cross
// axis (or n cells of a Row). Values below zero are treated as zero.
func Width(n int, w Widget) Widget {
	return widthWidget{n: max(n, 0), child: w}
}

// Height wraps w so it occupies exactly n rows down its container's cross axis
// (or n rows of a Column). Values below zero are treated as zero.
func Height(n int, w Widget) Widget {
	return heightWidget{n: max(n, 0), child: w}
}

type widthWidget struct {
	n     int
	child Widget
}

// Draw draws the wrapped child at the constrained width.
func (w widthWidget) Draw(f *Frame, area Rect) {
	if w.child == nil {
		return
	}
	if area.Width > w.n {
		area.Width = w.n
	}
	drawClipped(f, w.child, area)
}

func (w widthWidget) measure(maxW, maxH int) metrics {
	n := min(w.n, maxW)
	cm := measureWidget(w.child, n, maxH)
	return metrics{W: n, H: cm.H, growH: cm.growH, fixW: true, fixH: cm.fixH}
}

type heightWidget struct {
	n     int
	child Widget
}

// Draw draws the wrapped child at the constrained height.
func (h heightWidget) Draw(f *Frame, area Rect) {
	if h.child == nil {
		return
	}
	if area.Height > h.n {
		area.Height = h.n
	}
	drawClipped(f, h.child, area)
}

func (h heightWidget) measure(maxW, maxH int) metrics {
	n := min(h.n, maxH)
	cm := measureWidget(h.child, maxW, n)
	return metrics{W: cm.W, H: n, growW: cm.growW, fixW: cm.fixW, fixH: true}
}

// MaxWidth wraps w so it never occupies more than n cells across its
// container's cross axis (or n cells of a Row). Unlike Width, a child that fits
// keeps its natural size; a filling child expands up to n.
func MaxWidth(n int, w Widget) Widget {
	return maxWidthWidget{n: max(n, 0), child: w}
}

type maxWidthWidget struct {
	n     int
	child Widget
}

// Draw draws the wrapped child in an area capped at the configured width.
func (m maxWidthWidget) Draw(f *Frame, area Rect) {
	if m.child == nil {
		return
	}
	if area.Width > m.n {
		area.Width = m.n
	}
	drawClipped(f, m.child, area)
}

func (m maxWidthWidget) measure(maxW, maxH int) metrics {
	n := min(m.n, maxW)
	cm := measureWidget(m.child, n, maxH)
	w := min(cm.W, n)
	if cm.growW {
		w = n
	}
	return metrics{W: w, H: cm.H, growH: cm.growH, fixW: true, fixH: cm.fixH}
}

// MaxHeight wraps w so it never occupies more than n rows down its
// container's cross axis (or n rows of a Column). Unlike Height, a child that fits
// keeps its natural size; a filling child expands up to n.
func MaxHeight(n int, w Widget) Widget {
	return maxHeightWidget{n: max(n, 0), child: w}
}

type maxHeightWidget struct {
	n     int
	child Widget
}

// Draw draws the wrapped child in an area capped at the configured height.
func (m maxHeightWidget) Draw(f *Frame, area Rect) {
	if m.child == nil {
		return
	}
	if area.Height > m.n {
		area.Height = m.n
	}
	drawClipped(f, m.child, area)
}

func (m maxHeightWidget) measure(maxW, maxH int) metrics {
	n := min(m.n, maxH)
	cm := measureWidget(m.child, maxW, n)
	h := min(cm.H, n)
	if cm.growH {
		h = n
	}
	return metrics{W: cm.W, H: h, growW: cm.growW, fixW: cm.fixW, fixH: true}
}

// PercentWidth reserves n percent of the available width. n is clamped to
// 0..100. The child keeps its own height.
func PercentWidth(n int, w Widget) Widget {
	return percentWidget{n: min(max(n, 0), 100), child: w}
}

// PercentHeight reserves n percent of the available height. n is clamped to
// 0..100. The child keeps its own width.
func PercentHeight(n int, w Widget) Widget {
	return percentWidget{n: min(max(n, 0), 100), vertical: true, child: w}
}

type percentWidget struct {
	n        int
	vertical bool
	child    Widget
}

// Draw draws the child in area. A parent that measured this widget already
// passed the percentage. Drawn on the full screen, it keeps that percentage
// of the screen so a root PercentWidth still shrinks.
func (p percentWidget) Draw(f *Frame, area Rect) {
	if p.child == nil {
		return
	}
	screen := f.Rect()
	if p.vertical {
		if area.Y == screen.Y && area.Height == screen.Height {
			n := area.Height * p.n / 100
			if area.Height > n {
				area.Height = n
			}
		}
	} else if area.X == screen.X && area.Width == screen.Width {
		n := area.Width * p.n / 100
		if area.Width > n {
			area.Width = n
		}
	}
	drawClipped(f, p.child, area)
}

func (p percentWidget) measure(maxW, maxH int) metrics {
	var size int
	var cm metrics
	if p.vertical {
		size = maxH * p.n / 100
		cm = measureWidget(p.child, maxW, size)
		cm.H = size
		cm.growH = false
		cm.fixH = true
		return cm
	}
	size = maxW * p.n / 100
	cm = measureWidget(p.child, size, maxH)
	cm.W = size
	cm.growW = false
	cm.fixW = true
	return cm
}

// MinWidth raises the child's width floor to n cells. A natural width below n
// grows to n. A filling child still shares leftover space, and never receives
// less than n unless the parent is narrower than n.
func MinWidth(n int, w Widget) Widget {
	return minWidget{n: max(n, 0), child: w}
}

// MinHeight raises the child's height floor to n rows.
func MinHeight(n int, w Widget) Widget {
	return minWidget{n: max(n, 0), vertical: true, child: w}
}

type minWidget struct {
	n        int
	vertical bool
	child    Widget
}

// Draw draws the child in the area the parent allocated.
func (m minWidget) Draw(f *Frame, area Rect) {
	if m.child == nil {
		return
	}
	drawClipped(f, m.child, area)
}

func (m minWidget) measure(maxW, maxH int) metrics {
	cm := measureWidget(m.child, maxW, maxH)
	if m.vertical {
		floor := min(m.n, maxH)
		cm.minH = max(cm.minH, floor)
		if cm.H < floor {
			cm.H = floor
		}
		return cm
	}
	floor := min(m.n, maxW)
	cm.minW = max(cm.minW, floor)
	if cm.W < floor {
		cm.W = floor
	}
	return cm
}

// Weight wraps w so it shares leftover main-axis space in a Row or Column
// proportionally to n. Values below one are treated as one. Unweighted
// filling widgets share space with weight one; mixing weighted and unweighted
// children works as expected.
func Weight(n int, w Widget) Widget {
	return weightedWidget{n: max(n, 1), child: w}
}

type weightedWidget struct {
	n     int
	child Widget
}

func (w weightedWidget) flexWeight() int { return w.n }

// Draw draws the wrapped child in its allocated area.
func (w weightedWidget) Draw(f *Frame, area Rect) {
	if w.child == nil {
		return
	}
	drawClipped(f, w.child, area)
}

func (w weightedWidget) measure(maxW, maxH int) metrics {
	cm := measureWidget(w.child, maxW, maxH)
	cm.weight = w.n
	return cm
}

// Space is an empty flexible widget. In a Row it expands across leftover
// width; in a Column it expands across leftover height. Use it to push
// siblings to an edge or split space between groups.
type Space struct{}

func (Space) measure(maxW, maxH int) metrics { return metrics{growW: true, growH: true} }

// Draw paints nothing; Space only consumes layout space.
func (Space) Draw(*Frame, Rect) {}

// metrics is a widget's preferred size plus how it behaves in a stack.
type metrics struct {
	W, H         int
	growW, growH bool // fill leftover space on this axis
	fixW, fixH   bool // keep this cross-axis size instead of stretching
	weight       int  // proportional share when growing; zero means 1
	minW, minH   int  // floor on the main axis when the parent allocates
}

type sizer interface {
	measure(maxW, maxH int) metrics
}

func implementsSizer(w Widget) bool {
	if w == nil {
		return false
	}
	_, ok := w.(sizer)
	return ok
}

func implementsMeasurer(w Widget) bool {
	if w == nil {
		return false
	}
	_, ok := w.(Measurer)
	return ok
}

// measureWidget asks w for its natural size within maxW x maxH. Widgets that
// do not implement sizing fill the space they are given.
func measureWidget(w Widget, maxW, maxH int) metrics {
	maxW, maxH = max(maxW, 0), max(maxH, 0)
	var m metrics
	switch {
	case w == nil:
	case implementsSizer(w):
		m = w.(sizer).measure(maxW, maxH)
	case implementsMeasurer(w):
		size := w.(Measurer).Measure(maxW, maxH)
		m = metrics{W: size.Width, H: size.Height, growW: size.GrowWidth, growH: size.GrowHeight}
	default:
		m = metrics{growW: true, growH: true}
	}
	m.W = min(max(m.W, 0), maxW)
	m.H = min(max(m.H, 0), maxH)
	return m
}

// isSpace reports whether w is a flexible spacer, which only expands along
// the main axis of its immediate Row or Column.
func isSpace(w Widget) bool {
	switch w.(type) {
	case Space, *Space:
		return true
	}
	return false
}

// measureChild measures a child for a parent Row or Column, keeping Space's
// growth on that parent's main axis only.
func measureChild(w Widget, maxW, maxH int, vertical bool) metrics {
	m := measureWidget(w, maxW, maxH)
	if isSpace(w) {
		if vertical {
			m.growW = false
		} else {
			m.growH = false
		}
	}
	if w, ok := w.(interface{ flexWeight() int }); ok {
		m.weight = w.flexWeight()
		// Weight always grows along the parent's main axis; cross-axis
		// growth still comes from the wrapped child (a weighted panel with
		// a filling child fills both axes).
		if vertical {
			m.growH = true
		} else {
			m.growW = true
		}
	}
	return m
}

// Draw lays children out vertically in area.
func (c Column) Draw(f *Frame, area Rect) {
	layoutStack(f, area, c.Gap, c.Children, true)
}

// Draw lays children out horizontally in area.
func (r Row) Draw(f *Frame, area Rect) {
	layoutStack(f, area, r.Gap, r.Children, false)
}

func (c Column) measure(maxW, maxH int) metrics {
	m := measureStack(c.Children, c.Gap, maxW, maxH, true)
	return m
}

func (r Row) measure(maxW, maxH int) metrics {
	m := measureStack(r.Children, r.Gap, maxW, maxH, false)
	return m
}

func measureStack(children []Widget, gap, maxW, maxH int, vertical bool) metrics {
	n := len(children)
	if n == 0 {
		return metrics{}
	}
	if !vertical {
		return measureRow(children, gap, maxW, maxH)
	}
	gapTotal := max(gap, 0) * (n - 1)
	var out metrics
	for _, child := range children {
		cm := measureChild(child, maxW, maxH, true)
		out.growW = out.growW || cm.growW
		out.growH = out.growH || cm.growH
		out.W = max(out.W, cm.W)
		out.H += cm.H
	}
	out.W = min(out.W, maxW)
	out.H = min(out.H+gapTotal, maxH)
	return out
}

// measureRow measures the widths in a first pass, then re-measures each
// child's height at its allocated width so wrapped content reports the height
// it will actually need when drawn.
func measureRow(children []Widget, gap, maxW, maxH int) metrics {
	n := len(children)
	gapTotal := max(gap, 0) * (n - 1)
	gapTotal = min(gapTotal, maxW)
	avail := max(maxW-gapTotal, 0)
	ms := make([]metrics, n)
	for i, child := range children {
		ms[i] = measureChild(child, maxW, maxH, false)
	}
	applyMainSize(ms, avail, false)
	var out metrics
	out.W = gapTotal
	for i, child := range children {
		cm := measureChild(child, ms[i].W, maxH, false)
		out.growW = out.growW || cm.growW
		out.growH = out.growH || cm.growH
		out.W += ms[i].W
		out.H = max(out.H, cm.H)
	}
	out.W = min(out.W, maxW)
	out.H = min(out.H, maxH)
	return out
}

// flexShares divides total cells among weighted flexible children using
// cumulative boundaries, so shares stay proportional and sum exactly to total.
func flexShares(total, totalWeight int, weights func(yield func(int) bool)) []int {
	if totalWeight <= 0 || total <= 0 {
		return nil
	}
	var shares []int
	cumulative := 0
	previous := 0
	weights(func(w int) bool {
		cumulative += w
		boundary := total * cumulative / totalWeight
		shares = append(shares, boundary-previous)
		previous = boundary
		return true
	})
	return shares
}

// applyMainSize writes each child's main-axis size. Fixed children keep
// max(natural, floor), clamped to the cells still free. Flexible children
// keep their floor, then share whatever remains by weight. When the floors
// do not fit, they are scaled down so the sizes still sum to avail.
func applyMainSize(ms []metrics, avail int, vertical bool) {
	avail = max(avail, 0)
	fixed := 0
	flexIdx := make([]int, 0)
	weightSum := 0
	minSum := 0
	for i := range ms {
		if mainGrows(ms[i], vertical) {
			flexIdx = append(flexIdx, i)
			weightSum += max(ms[i].weight, 1)
			minSum += mainFloor(ms[i], vertical)
			continue
		}
		size := max(mainNatural(ms[i], vertical), mainFloor(ms[i], vertical))
		size = min(size, max(avail-fixed, 0))
		assignMain(&ms[i], size, vertical)
		fixed += size
	}
	if len(flexIdx) == 0 {
		return
	}
	left := max(avail-fixed, 0)
	if left == 0 || minSum >= left {
		var shares []int
		if left > 0 && minSum > 0 {
			shares = flexShares(left, minSum, func(yield func(int) bool) {
				for _, i := range flexIdx {
					if !yield(mainFloor(ms[i], vertical)) {
						return
					}
				}
			})
		}
		for j, i := range flexIdx {
			size := 0
			if j < len(shares) {
				size = shares[j]
			}
			assignMain(&ms[i], size, vertical)
		}
		return
	}
	extra := flexShares(left-minSum, weightSum, func(yield func(int) bool) {
		for _, i := range flexIdx {
			if !yield(max(ms[i].weight, 1)) {
				return
			}
		}
	})
	for j, i := range flexIdx {
		size := mainFloor(ms[i], vertical)
		if j < len(extra) {
			size += extra[j]
		}
		assignMain(&ms[i], size, vertical)
	}
}

func mainGrows(m metrics, vertical bool) bool {
	if vertical {
		return m.growH
	}
	return m.growW
}

func mainNatural(m metrics, vertical bool) int {
	if vertical {
		return m.H
	}
	return m.W
}

func mainFloor(m metrics, vertical bool) int {
	if vertical {
		return m.minH
	}
	return m.minW
}

func assignMain(m *metrics, size int, vertical bool) {
	if vertical {
		m.H = size
		return
	}
	m.W = size
}

func layoutStack(f *Frame, area Rect, gap int, children []Widget, vertical bool) {
	n := len(children)
	if n == 0 || area.Width <= 0 || area.Height <= 0 {
		return
	}
	gap = max(gap, 0)
	main := area.Height
	if !vertical {
		main = area.Width
	}
	gaps := min(gap*(n-1), main)
	avail := main - gaps

	ms := make([]metrics, n)
	for i, child := range children {
		ms[i] = measureChild(child, area.Width, area.Height, vertical)
	}
	applyMainSize(ms, avail, vertical)

	pos := area.Y
	if !vertical {
		pos = area.X
	}
	for i, child := range children {
		if i > 0 {
			pos += gap
		}
		r := Rect{X: area.X, Y: area.Y, Width: area.Width, Height: area.Height}
		if vertical {
			r.Y = pos
			r.Height = ms[i].H
			if ms[i].fixW {
				r.Width = min(ms[i].W, area.Width)
			}
			pos += ms[i].H
		} else {
			r.X = pos
			r.Width = ms[i].W
			if ms[i].fixH {
				r.Height = min(ms[i].H, area.Height)
			}
			pos += ms[i].W
		}
		drawClipped(f, child, r)
	}
}

func drawClipped(f *Frame, w Widget, area Rect) {
	if w == nil || area.Width <= 0 || area.Height <= 0 {
		return
	}
	f.Buffer().PushClip(area)
	w.Draw(f, area)
	f.Buffer().PopClip()
}
