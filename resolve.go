package onyx

// resolveWidget picks the ink for an interactive widget's current state.
func resolveWidget(f *Frame, rest Style, focused, hovered, disabled, selected bool) Style {
	th := f.Theme()
	switch {
	case disabled:
		st := th.Muted
		st.Dim = true
		return st
	case selected:
		st := mergeStyle(rest, th.Selection)
		st.Bold = true
		return st
	case focused:
		st := mergeStyle(rest, th.Accent)
		st.Bold = true
		return st
	case hovered:
		return mergeStyle(rest, th.Selection)
	}
	return rest
}
