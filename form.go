package onyx

// FormField is one field of a Form. The app owns the slice and reads Value
// after Frame.Draw.
//
// The kind is fixed, in this order. A non-empty Options makes a choice, and
// Confirm is ignored. Value is the chosen option. Confirm makes a yes or no
// field, and Value is "yes" or "no". Otherwise the field is text and Value is
// what was typed.
//
// Error is an app-owned validation message shown under the field. While any
// field has a non-empty Error, Form.Submitted reports false. Mask hides a
// text value. Disabled makes a field read-only.
type FormField struct {
	Label    string
	Note     string
	Value    string
	Options  []string
	Confirm  bool
	Mask     bool
	Disabled bool
	Error    string
}

type formKind uint8

const (
	formText formKind = iota
	formChoice
	formConfirm
)

type formState struct {
	kind   formKind
	input  *Input
	radio  *Radio
	check  *Checkbox
	last   string
	loaded bool
}

// Form draws all Fields together as a normal multi-field form: text inputs,
// choices, and yes/no checkboxes stacked in order. Tab and Shift+Tab move
// between the field controls; the app owns Values, Errors, and any Submit
// button placed next to the form. Enter in a focused text input reports
// Submitted when no field has an Error. Changed reports edits to any field
// this frame. Form keeps the editing widgets and syncs Field.Value both ways,
// so writing a new Value from the app updates the control on the next Draw.
type Form struct {
	Fields   []FormField
	Disabled bool
	Style    Style

	states    []formState
	focused   bool
	submitted bool
	changed   bool
}

// Focused reports whether any field control owns focus this frame.
func (fm *Form) Focused() bool { return fm.focused }

// Submitted reports whether Enter was pressed in a focused text field this
// frame while no field had an Error. It resets on the next Draw.
func (fm *Form) Submitted() bool { return fm.submitted }

// Changed reports whether this frame edited any field by typing, choosing, or
// toggling. It resets on the next Draw.
func (fm *Form) Changed() bool { return fm.changed }

func fieldKind(field *FormField) formKind {
	switch {
	case len(field.Options) > 0:
		return formChoice
	case field.Confirm:
		return formConfirm
	default:
		return formText
	}
}

func controlHeight(field FormField) int {
	if len(field.Options) > 0 {
		return len(field.Options)
	}
	return 1
}

func (fm *Form) fieldHeight(field *FormField) int {
	h := controlHeight(*field)
	if fieldKind(field) != formConfirm {
		h++ // label
	}
	if field.Note != "" {
		h++
	}
	if field.Error != "" {
		h++
	}
	return h
}

func (fm *Form) measure(maxW, maxH int) metrics {
	if len(fm.Fields) == 0 {
		return metrics{W: min(24, maxW), H: min(1, maxH), growW: true, fixH: true}
	}
	h := 0
	for i := range fm.Fields {
		if i > 0 {
			h++
		}
		h += fm.fieldHeight(&fm.Fields[i])
	}
	return metrics{W: maxW, H: min(h, maxH), growW: true, fixH: true}
}

// Draw lays out every field in order and renders labels, notes, controls, and
// errors. The app reads Field.Value, Changed, and Submitted after Frame.Draw.
func (fm *Form) Draw(f *Frame, area Rect) {
	fm.submitted = false
	fm.changed = false
	fm.focused = false
	if len(fm.Fields) == 0 || area.Width <= 0 || area.Height <= 0 {
		return
	}
	fm.syncStates()
	buf := f.Buffer()
	buf.PushClip(area)
	defer buf.PopClip()

	th := f.Theme()
	y := area.Y
	enter := false
	hasError := false
	for i := range fm.Fields {
		if i > 0 {
			y++
		}
		field := &fm.Fields[i]
		st := &fm.states[i]
		disabled := fm.Disabled || field.Disabled
		kind := st.kind
		if fieldKind(field) != kind {
			fm.resetState(st, field)
			kind = st.kind
		}
		fm.prepare(field, st, disabled)

		rest := mergeStyle(th.Text, fm.Style)
		labelStyle := rest
		if disabled {
			labelStyle = resolveWidget(f, rest, false, false, true, false)
		}
		labelY := y
		if kind != formConfirm {
			buf.PutString(area.X, y, field.Label, labelStyle)
			y++
		}
		if field.Note != "" {
			buf.PutString(area.X, y, field.Note, mergeStyle(th.Muted, fm.Style))
			y++
		}
		controlH := controlHeight(*field)
		rect := Rect{X: area.X, Y: y, Width: area.Width, Height: controlH}
		fieldFocused := false
		switch kind {
		case formText:
			in := st.input
			in.Draw(f, rect)
			fieldFocused = in.Focused()
			fm.changed = fm.changed || in.Changed()
			enter = enter || in.Submitted()
			field.Value = in.Text()
			st.last = field.Value
		case formChoice:
			r := st.radio
			r.Draw(f, rect)
			fieldFocused = r.Focused()
			fm.changed = fm.changed || r.Changed()
			selected := r.Selected()
			if selected >= 0 && selected < len(field.Options) {
				field.Value = field.Options[selected]
			}
			st.last = field.Value
		case formConfirm:
			c := st.check
			c.Draw(f, rect)
			fieldFocused = c.Focused()
			fm.changed = fm.changed || c.Changed()
			if c.Checked() {
				field.Value = "yes"
			} else {
				field.Value = "no"
			}
			st.last = field.Value
		}
		fm.focused = fm.focused || fieldFocused
		if kind != formConfirm && fieldFocused {
			buf.PutString(area.X, labelY, field.Label, resolveWidget(f, rest, true, false, disabled, false))
		}
		y += controlH
		if field.Error != "" {
			hasError = true
			buf.PutString(area.X, y, field.Error, th.Danger)
			y++
		}
	}
	fm.submitted = enter && !hasError
}

func (fm *Form) syncStates() {
	if len(fm.states) > len(fm.Fields) {
		fm.states = fm.states[:len(fm.Fields)]
	}
	for len(fm.states) < len(fm.Fields) {
		fm.states = append(fm.states, formState{kind: 255})
	}
	for i := range fm.Fields {
		field := &fm.Fields[i]
		st := &fm.states[i]
		if st.kind != fieldKind(field) || !st.loadedPointer() {
			fm.resetState(st, field)
		}
	}
}

func (st *formState) loadedPointer() bool {
	switch st.kind {
	case formText:
		return st.input != nil
	case formChoice:
		return st.radio != nil
	case formConfirm:
		return st.check != nil
	default:
		return false
	}
}

func (fm *Form) resetState(st *formState, field *FormField) {
	kind := fieldKind(field)
	*st = formState{kind: kind}
	switch kind {
	case formText:
		st.input = &Input{}
	case formChoice:
		st.radio = &Radio{}
	case formConfirm:
		st.check = &Checkbox{}
	}
}

func (fm *Form) prepare(field *FormField, st *formState, disabled bool) {
	load := !st.loaded || field.Value != st.last
	switch st.kind {
	case formText:
		in := st.input
		in.Disabled = disabled
		in.Style = fm.Style
		if field.Mask {
			in.Mask = '*'
		} else {
			in.Mask = 0
		}
		if load {
			in.SetText(field.Value)
		}
	case formChoice:
		r := st.radio
		r.Options = field.Options
		r.Disabled = disabled
		r.Style = fm.Style
		if load {
			idx := 0
			for j, opt := range field.Options {
				if opt == field.Value {
					idx = j
					break
				}
			}
			r.SetSelected(idx)
		}
	case formConfirm:
		c := st.check
		c.Label = field.Label
		c.Disabled = disabled
		c.Style = fm.Style
		if load {
			c.SetChecked(field.Value == "yes")
		}
	}
	st.loaded = true
}
