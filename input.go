package onyx

import (
	"strings"
	"unicode"
)

// Input is a single-line text field. Keep an Input value in your app and
// call Draw each frame with a pointer to it.
type Input struct {
	Disabled    bool
	Style       Style
	Placeholder string
	// Mask, when nonzero, replaces every entered character in the display
	// with that rune (for password fields). The stored text is unchanged.
	Mask rune

	text      string
	cursor    int // grapheme cluster index
	undo      []inputState
	redo      []inputState
	focused   bool
	submitted bool
	changed   bool
}

type inputState struct {
	text   string
	cursor int
}

const maxInputUndo = 200

// Focused reports whether the input owns focus this frame.
func (in *Input) Focused() bool { return in.focused }

// Submitted reports whether Enter was pressed in the input this frame.
// A newline arriving from a pasted block of text is inserted as a space
// instead of submitting.
func (in *Input) Submitted() bool { return in.submitted }

// Changed reports whether this frame edited the text by typing, editing, or
// pasting. SetText and Clear do not report Changed.
func (in *Input) Changed() bool { return in.changed }

// Text returns the current text.
func (in *Input) Text() string { return in.text }

// SetText replaces the text and clamps the caret.
func (in *Input) SetText(text string) {
	in.text = text
	clusters := splitGraphemes(text)
	in.cursor = min(in.cursor, len(clusters))
	in.undo = nil
	in.redo = nil
}

// Clear empties the field.
func (in *Input) Clear() {
	in.text = ""
	in.cursor = 0
	in.undo = nil
	in.redo = nil
}

func (in *Input) measure(maxW, maxH int) metrics {
	shown := in.shownText()
	w := max(10, TextWidth(in.Placeholder)+1, TextWidth(shown)+1)
	return metrics{W: min(w, maxW), H: min(1, maxH)}
}

// shownText returns the text as rendered, masked when Mask is set.
func (in *Input) shownText() string {
	if in.Mask == 0 {
		return in.text
	}
	return strings.Repeat(string(in.Mask), len(splitGraphemes(in.text)))
}

// Draw claims focus, handles editing, places the cursor, and draws the field.
func (in *Input) Draw(f *Frame, area Rect) {
	in.submitted = false
	in.changed = false
	oldText := in.text
	if in.Disabled {
		in.focused = false
	} else {
		in.focused = f.Focus(in, area)
		if in.focused {
			var keys []Key
			for _, k := range f.Keys() {
				if !inputHandles(k) {
					continue
				}
				f.ConsumeKey(k)
				if k == KeyEnter {
					in.submitted = true
					continue
				}
				keys = append(keys, k)
			}
			in.edit(keys, f.ConsumePastes())
		}
		if in.focused {
			if x, y, ok := in.cursorPos(area); ok {
				f.SetCursor(x, y)
			}
		}
	}
	in.changed = in.text != oldText
	if area.Width <= 0 || area.Height <= 0 {
		return
	}
	rest := mergeStyle(f.Theme().Text, in.Style)
	st := fieldTextStyle(f, rest, in.Disabled)
	bg := fieldBackground(f, rest)
	padL, padR := fieldPadding(area.Width)
	innerW := max(area.Width-padL-padR, 0)
	textX := area.X + padL
	buf := f.Buffer()
	fillField(buf, area, bg)
	drawFieldBar(buf, f, area, bg, in.focused)
	if area.Width-padL <= 0 || area.Height <= 0 {
		return
	}
	if in.text == "" && in.Placeholder != "" {
		ph := st
		ph.Dim = true
		buf.PutString(textX, area.Y, TruncateText(in.Placeholder, innerW, ""), ph)
		return
	}
	clusters := splitGraphemes(in.text)
	if in.Mask != 0 {
		mask := string(in.Mask)
		for i := range clusters {
			clusters[i] = mask
		}
	}
	cursor := min(max(in.cursor, 0), len(clusters))
	view := inputView(clusters, cursor, innerW)
	x := textX
	for i := view; i < len(clusters) && x < textX+innerW; i++ {
		cluster := clusters[i]
		w := TextWidth(cluster)
		if w == 0 {
			continue
		}
		buf.Put(x, area.Y, Cell{Sym: cluster, Style: st})
		x += w
	}
}

// inputHandles reports whether Input uses k. Other named keys stay available
// to the application after Frame.Draw.
func inputHandles(k Key) bool {
	if k.IsRune() {
		return true
	}
	switch k {
	case KeyEnter, KeyBackspace, KeyDelete, KeyCtrlD, KeyCtrlBackspace, KeyCtrlDelete,
		KeyLeft, KeyCtrlB, KeyCtrlLeft, KeyRight, KeyCtrlF, KeyCtrlRight,
		KeyHome, KeyCtrlA, KeyEnd, KeyCtrlE, KeyCtrlHome, KeyCtrlEnd,
		KeyCtrlU, KeyCtrlK, KeyCtrlW, KeyCtrlZ, KeyCtrlY:
		return true
	}
	return false
}

func (in *Input) edit(keys []Key, pastes []string) {
	for _, pasted := range pastes {
		for _, r := range pasted {
			switch r {
			case '\r', '\n', '\t':
				r = ' '
			}
			if r != ' ' && unicode.IsControl(r) {
				continue
			}
			keys = append(keys, Key(r))
		}
	}
	clusters := splitGraphemes(in.text)
	cursor := min(max(in.cursor, 0), len(clusters))
	snapshotTaken := false
	ensureUndo := func() {
		if snapshotTaken {
			return
		}
		in.undo = append(in.undo, inputState{text: strings.Join(clusters, ""), cursor: cursor})
		if len(in.undo) > maxInputUndo {
			copy(in.undo, in.undo[len(in.undo)-maxInputUndo:])
			in.undo = in.undo[:maxInputUndo]
		}
		in.redo = nil
		snapshotTaken = true
	}
	restore := func(s inputState) {
		clusters = splitGraphemes(s.text)
		cursor = min(max(s.cursor, 0), len(clusters))
	}
	doUndo := func() {
		if len(in.undo) == 0 {
			return
		}
		cur := inputState{text: strings.Join(clusters, ""), cursor: cursor}
		last := in.undo[len(in.undo)-1]
		in.undo = in.undo[:len(in.undo)-1]
		in.redo = append(in.redo, cur)
		restore(last)
		snapshotTaken = false
	}
	doRedo := func() {
		if len(in.redo) == 0 {
			return
		}
		cur := inputState{text: strings.Join(clusters, ""), cursor: cursor}
		last := in.redo[len(in.redo)-1]
		in.redo = in.redo[:len(in.redo)-1]
		in.undo = append(in.undo, cur)
		restore(last)
		snapshotTaken = false
	}
	insert := func(s string) {
		clusters = append(clusters, "")
		copy(clusters[cursor+1:], clusters[cursor:])
		clusters[cursor] = s
		cursor++
	}
	wordLeft := func() int {
		i := cursor
		for i > 0 && isWordSpace(clusters[i-1]) {
			i--
		}
		for i > 0 && !isWordSpace(clusters[i-1]) {
			i--
		}
		return i
	}
	wordRight := func() int {
		i := cursor
		for i < len(clusters) && isWordSpace(clusters[i]) {
			i++
		}
		for i < len(clusters) && !isWordSpace(clusters[i]) {
			i++
		}
		return i
	}
	for _, k := range keys {
		switch k {
		case KeyBackspace:
			if cursor > 0 {
				ensureUndo()
				clusters = append(clusters[:cursor-1], clusters[cursor:]...)
				cursor--
			}
		case KeyCtrlBackspace:
			if start := wordLeft(); start < cursor {
				ensureUndo()
				clusters = append(clusters[:start], clusters[cursor:]...)
				cursor = start
			}
		case KeyDelete, KeyCtrlD:
			if cursor < len(clusters) {
				ensureUndo()
				clusters = append(clusters[:cursor], clusters[cursor+1:]...)
			}
		case KeyCtrlDelete:
			if next := wordRight(); next > cursor {
				ensureUndo()
				clusters = append(clusters[:cursor], clusters[next:]...)
			}
		case KeyLeft, KeyCtrlB:
			cursor--
		case KeyCtrlLeft:
			cursor = wordLeft()
		case KeyRight, KeyCtrlF:
			cursor++
		case KeyCtrlRight:
			cursor = wordRight()
		case KeyHome, KeyCtrlA:
			cursor = 0
		case KeyCtrlHome:
			cursor = 0
		case KeyEnd, KeyCtrlE:
			cursor = len(clusters)
		case KeyCtrlEnd:
			cursor = len(clusters)
		case KeyCtrlU:
			if cursor > 0 {
				ensureUndo()
				clusters = append(clusters[:0], clusters[cursor:]...)
				cursor = 0
			}
		case KeyCtrlK:
			if cursor < len(clusters) {
				ensureUndo()
				clusters = clusters[:cursor]
			}
		case KeyCtrlW:
			if start := wordLeft(); start < cursor {
				ensureUndo()
				clusters = append(clusters[:start], clusters[cursor:]...)
				cursor = start
			}
		case KeyCtrlZ:
			doUndo()
		case KeyCtrlY:
			doRedo()
		default:
			if !k.IsRune() {
				continue
			}
			r := k.Rune()
			switch r {
			case '\n', '\r', '\t':
				r = ' '
			}
			if r != ' ' && unicode.IsControl(r) {
				continue
			}
			ensureUndo()
			insert(string(r))
		}
		cursor = min(max(cursor, 0), len(clusters))
	}
	in.text = strings.Join(clusters, "")
	in.cursor = min(max(cursor, 0), len(splitGraphemes(in.text)))
}

func (in *Input) cursorPos(area Rect) (x, y int, ok bool) {
	if area.Width <= 0 || area.Height <= 0 {
		return 0, 0, false
	}
	clusters := splitGraphemes(in.text)
	if in.Mask != 0 {
		mask := string(in.Mask)
		for i := range clusters {
			clusters[i] = mask
		}
	}
	cursor := min(max(in.cursor, 0), len(clusters))
	padL, padR := fieldPadding(area.Width)
	innerW := max(area.Width-padL-padR, 0)
	view := inputView(clusters, cursor, innerW)
	cell := clustersWidth(clusters[view:cursor])
	return area.X + padL + min(cell, max(innerW-1, 0)), area.Y, true
}

func inputView(clusters []string, cursor, limit int) int {
	if limit <= 0 || cursor <= 0 {
		return 0
	}
	curCell := clustersWidth(clusters[:min(cursor, len(clusters))])
	if curCell < limit {
		return 0
	}
	floor := curCell - limit
	acc := curCell
	view := cursor
	for view > 0 {
		w := TextWidth(clusters[view-1])
		if acc-w < floor {
			break
		}
		acc -= w
		view--
	}
	return view
}
