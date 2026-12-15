package onyx

import "testing"

func TestResolveWidget(t *testing.T) {
	f := NewTestFrame(1, 1)
	th := f.Theme()
	rest := Style{FG: Hex("#111111")}

	if got := resolveWidget(f.Frame, rest, false, false, false, false); got != rest {
		t.Errorf("rest = %+v", got)
	}
	wantSelected := mergeStyle(rest, th.Selection)
	wantSelected.Bold = true
	if got := resolveWidget(f.Frame, rest, false, false, false, true); got != wantSelected {
		t.Errorf("selected = %+v, want %+v", got, wantSelected)
	}
	wantFocus := mergeStyle(rest, th.Accent)
	wantFocus.Bold = true
	if got := resolveWidget(f.Frame, rest, true, false, false, false); got != wantFocus {
		t.Errorf("focused = %+v, want %+v", got, wantFocus)
	}
	if got := resolveWidget(f.Frame, rest, false, true, false, false); got != mergeStyle(rest, th.Selection) {
		t.Errorf("hovered = %+v", got)
	}
	wantDisabled := th.Muted
	wantDisabled.Dim = true
	if got := resolveWidget(f.Frame, rest, false, false, true, false); got != wantDisabled {
		t.Errorf("disabled = %+v, want %+v", got, wantDisabled)
	}
}
