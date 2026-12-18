package terminal

import (
	"bytes"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Kind is the kind of backend event delivered by PollEvent.
type Kind int

// Kinds of backend event.
const (
	KindKey Kind = iota
	KindMouse
	KindResize
	KindPaste
	KindFocus
)

// Key mirrors the public package's Key. Printable keys carry their rune value,
// named keys live above the Unicode range, and modifier bits sit above named
// keys. The encoding must match package onyx.
type Key int

const (
	keyNamed    Key = 1 << 21
	keyModShift Key = 1 << 24
	keyModCtrl  Key = 1 << 25
	keyModAlt   Key = 1 << 26
)

// Named keys mirrored from the public package.
const (
	KeyEnter Key = keyNamed + iota
	KeyEscape
	KeyTab
	KeyBackspace
	KeyDelete
	KeyInsert
	KeyHome
	KeyEnd
	KeyUp
	KeyDown
	KeyLeft
	KeyRight
	KeyPageUp
	KeyPageDown
	KeyF1
	KeyF2
	KeyF3
	KeyF4
	KeyF5
	KeyF6
	KeyF7
	KeyF8
	KeyF9
	KeyF10
	KeyF11
	KeyF12
)

// Modified keys mirrored from the public package.
const (
	KeyBacktab       = KeyTab | keyModShift
	KeyShiftLeft     = KeyLeft | keyModShift
	KeyShiftRight    = KeyRight | keyModShift
	KeyShiftUp       = KeyUp | keyModShift
	KeyShiftDown     = KeyDown | keyModShift
	KeyShiftHome     = KeyHome | keyModShift
	KeyShiftEnd      = KeyEnd | keyModShift
	KeyCtrlHome      = KeyHome | keyModCtrl
	KeyCtrlEnd       = KeyEnd | keyModCtrl
	KeyCtrlA         = 'a' | keyModCtrl
	KeyCtrlB         = 'b' | keyModCtrl
	KeyCtrlC         = 'c' | keyModCtrl
	KeyCtrlD         = 'd' | keyModCtrl
	KeyCtrlE         = 'e' | keyModCtrl
	KeyCtrlF         = 'f' | keyModCtrl
	KeyCtrlG         = 'g' | keyModCtrl
	KeyCtrlH         = 'h' | keyModCtrl
	KeyCtrlI         = 'i' | keyModCtrl
	KeyCtrlJ         = 'j' | keyModCtrl
	KeyCtrlK         = 'k' | keyModCtrl
	KeyCtrlL         = 'l' | keyModCtrl
	KeyCtrlM         = 'm' | keyModCtrl
	KeyCtrlN         = 'n' | keyModCtrl
	KeyCtrlO         = 'o' | keyModCtrl
	KeyCtrlP         = 'p' | keyModCtrl
	KeyCtrlQ         = 'q' | keyModCtrl
	KeyCtrlR         = 'r' | keyModCtrl
	KeyCtrlS         = 's' | keyModCtrl
	KeyCtrlT         = 't' | keyModCtrl
	KeyCtrlU         = 'u' | keyModCtrl
	KeyCtrlV         = 'v' | keyModCtrl
	KeyCtrlW         = 'w' | keyModCtrl
	KeyCtrlX         = 'x' | keyModCtrl
	KeyCtrlY         = 'y' | keyModCtrl
	KeyCtrlZ         = 'z' | keyModCtrl
	KeyCtrlLeft      = KeyLeft | keyModCtrl
	KeyCtrlRight     = KeyRight | keyModCtrl
	KeyCtrlUp        = KeyUp | keyModCtrl
	KeyCtrlDown      = KeyDown | keyModCtrl
	KeyCtrlBackspace = KeyBackspace | keyModCtrl
	KeyCtrlDelete    = KeyDelete | keyModCtrl
	KeyShiftDelete   = KeyDelete | keyModShift
	KeyCtrlInsert    = KeyInsert | keyModCtrl
	KeyCtrlShiftC    = 'c' | keyModCtrl | keyModShift
)

// KeyNone is the zero key.
const KeyNone Key = 0

// Mod mirrors the public package's Mod bits.
type Mod uint8

// Pointer modifier bits.
const (
	ModShift Mod = 1 << iota
	ModCtrl
	ModAlt
)

// Button identifies the mouse button involved in an event, mirroring the
// public package's MouseButton.
type Button int

// Mouse buttons and wheel directions an event can report.
const (
	ButtonNone Button = iota
	ButtonLeft
	ButtonRight
	ButtonMiddle
)

// Event is one raw input event translated from the terminal, before mapping
// to the public package's Event. Down is true only for a new button press;
// Moved reports pointer motion. Err carries a terminal error, if any. Text
// carries a completed bracketed paste when Kind is KindPaste.
type Event struct {
	Kind    Kind
	Key     Key
	X, Y    int
	Button  Button
	Down    bool
	Moved   bool
	Wheel   int
	WheelX  int
	Mods    Mod
	Width   int
	Height  int
	Text    string
	Focused bool
	Err     error
}

// inputParser turns raw terminal bytes into Events. It is fed arbitrary
// chunks; incomplete escape sequences stay buffered until more bytes arrive
// or the caller forces a flush after an escape timeout.
type inputParser struct {
	buf        []byte
	inPaste    bool
	paste      []byte
	lastButton Button
}

func keyEvent(k Key) *Event {
	return &Event{Kind: KindKey, Key: k}
}

// feed appends data and parses complete tokens. When force is true an
// incomplete escape sequence is resolved (a lone ESC becomes Escape).
func (p *inputParser) feed(data []byte, force bool) []Event {
	p.buf = append(p.buf, data...)
	var events []Event
	for len(p.buf) > 0 {
		if p.inPaste {
			marker := []byte("\x1b[201~")
			if idx := bytes.Index(p.buf, marker); idx >= 0 {
				p.paste = append(p.paste, p.buf[:idx]...)
				p.buf = p.buf[idx+len(marker):]
				events = append(events, Event{Kind: KindPaste, Text: string(p.paste)})
				p.paste = nil
				p.inPaste = false
				continue
			}
			keep := suffixPrefix(p.buf, marker)
			if keep < len(p.buf) {
				p.paste = append(p.paste, p.buf[:len(p.buf)-keep]...)
				copy(p.buf, p.buf[len(p.buf)-keep:])
				p.buf = p.buf[:keep]
			}
			if force && len(p.buf) > 0 {
				p.paste = append(p.paste, p.buf...)
				p.buf = p.buf[:0]
				events = append(events, Event{Kind: KindPaste, Text: string(p.paste)})
				p.paste = nil
				p.inPaste = false
			}
			break
		}
		ev, consumed, needMore := p.parseOne(force)
		if needMore {
			break
		}
		if consumed <= 0 {
			break
		}
		p.buf = p.buf[consumed:]
		if ev != nil {
			events = append(events, *ev)
		}
	}
	return events
}

// needsTimeout reports whether the buffered bytes are an incomplete escape
// sequence that should be flushed as a lone Escape after a short delay.
func (p *inputParser) needsTimeout() bool {
	return !p.inPaste && len(p.buf) > 0 && p.buf[0] == 0x1b
}

func (p *inputParser) parseOne(force bool) (*Event, int, bool) {
	b := p.buf
	if b[0] == 0x1b {
		return p.parseEscape(b, force)
	}
	if b[0] < 0x80 {
		return byteKey(b[0]), 1, false
	}
	if !utf8.FullRune(b) && !force {
		return nil, 0, true
	}
	r, size := utf8.DecodeRune(b)
	if r == utf8.RuneError && size == 1 {
		return nil, 1, false
	}
	return keyEvent(Key(r)), size, false
}

func byteKey(c byte) *Event {
	switch c {
	case '\r':
		return keyEvent(KeyEnter)
	case '\t':
		return keyEvent(KeyTab)
	case '\b', 0x7f:
		return keyEvent(KeyBackspace)
	case 0:
		// Legacy Ctrl+Space and Ctrl+@ both arrive as NUL.
		return keyEvent(Key(' ') | keyModCtrl)
	}
	if c < 0x20 {
		var r Key
		switch {
		case c <= 26:
			r = Key('a' + c - 1)
		case c == 0x1c:
			r = '\\'
		case c == 0x1d:
			r = ']'
		case c == 0x1e:
			r = '^'
		case c == 0x1f:
			r = '_'
		default:
			return nil
		}
		return keyEvent(r | keyModCtrl)
	}
	return keyEvent(Key(c))
}

func (p *inputParser) parseEscape(b []byte, force bool) (*Event, int, bool) {
	if len(b) == 1 {
		if force {
			return keyEvent(KeyEscape), 1, false
		}
		return nil, 0, true
	}
	switch b[1] {
	case '[':
		return p.parseCSI(b, force)
	case 'O':
		if len(b) < 3 {
			if force {
				return keyEvent(KeyEscape), 1, false
			}
			return nil, 0, true
		}
		return ss3Key(b[2]), 3, false
	case ']':
		return parseStringEscape(b, force, true)
	case 'P', '^', '_':
		return parseStringEscape(b, force, false)
	case '(', ')':
		if len(b) < 3 {
			if force {
				return keyEvent(KeyEscape), 1, false
			}
			return nil, 0, true
		}
		return nil, 3, false
	case 0x1b:
		return keyEvent(KeyEscape), 1, false
	default:
		rest := b[1:]
		if rest[0] < 0x80 {
			ev := byteKey(rest[0])
			if ev == nil || ev.Kind != KindKey {
				return nil, 2, false
			}
			ev.Key |= keyModAlt
			return ev, 2, false
		}
		if !utf8.FullRune(rest) && !force {
			return nil, 0, true
		}
		r, size := utf8.DecodeRune(rest)
		if r == utf8.RuneError && size == 1 {
			return nil, 2, false
		}
		return keyEvent(Key(r) | keyModAlt), 1 + size, false
	}
}

func ss3Key(c byte) *Event {
	switch c {
	case 'A':
		return keyEvent(KeyUp)
	case 'B':
		return keyEvent(KeyDown)
	case 'C':
		return keyEvent(KeyRight)
	case 'D':
		return keyEvent(KeyLeft)
	case 'H':
		return keyEvent(KeyHome)
	case 'F':
		return keyEvent(KeyEnd)
	case 'P':
		return keyEvent(KeyF1)
	case 'Q':
		return keyEvent(KeyF2)
	case 'R':
		return keyEvent(KeyF3)
	case 'S':
		return keyEvent(KeyF4)
	case 'M':
		return keyEvent(KeyEnter)
	}
	return nil
}

// parseStringEscape consumes an OSC (BEL or ST terminated) or a DCS/PM/APC
// string (ST terminated) and ignores it.
func parseStringEscape(b []byte, force, allowBEL bool) (*Event, int, bool) {
	for i := 2; i < len(b); i++ {
		if allowBEL && b[i] == 0x07 {
			return nil, i + 1, false
		}
		if b[i] == 0x1b {
			if i+1 >= len(b) {
				if force {
					return nil, len(b), false
				}
				return nil, 0, true
			}
			if b[i+1] == '\\' {
				return nil, i + 2, false
			}
		}
	}
	if force {
		return nil, len(b), false
	}
	return nil, 0, true
}

func (p *inputParser) parseCSI(b []byte, force bool) (*Event, int, bool) {
	for i := 2; i < len(b); i++ {
		c := b[i]
		if c >= 0x40 && c <= 0x7e {
			return p.csiEvent(string(b[2:i]), c), i + 1, false
		}
		if c < 0x20 || c == 0x7f {
			return keyEvent(KeyEscape), 1, false
		}
	}
	if force {
		return keyEvent(KeyEscape), 1, false
	}
	return nil, 0, true
}

func (p *inputParser) csiEvent(params string, final byte) *Event {
	if len(params) > 0 && (params[0] == '?' || params[0] == '>' || params[0] == '=') {
		return nil
	}
	if (final == 'M' || final == 'm') && strings.HasPrefix(params, "<") {
		return p.sgrMouse(params, final)
	}
	nums := parseCSIParams(params)
	mod := 0
	if len(nums) >= 2 {
		mod = nums[1]
	}
	mods := modifierKey(mod)
	switch final {
	case 'A':
		return keyEvent(KeyUp | mods)
	case 'B':
		return keyEvent(KeyDown | mods)
	case 'C':
		return keyEvent(KeyRight | mods)
	case 'D':
		return keyEvent(KeyLeft | mods)
	case 'H':
		return keyEvent(KeyHome | mods)
	case 'F':
		return keyEvent(KeyEnd | mods)
	case 'I':
		if params == "" {
			return &Event{Kind: KindFocus, Focused: true}
		}
		return nil
	case 'O':
		if params == "" {
			return &Event{Kind: KindFocus}
		}
		return nil
	case 'Z':
		return keyEvent(KeyTab | keyModShift | mods)
	case 'P':
		return keyEvent(KeyF1 | mods)
	case 'Q':
		return keyEvent(KeyF2 | mods)
	case 'R':
		return keyEvent(KeyF3 | mods)
	case 'S':
		return keyEvent(KeyF4 | mods)
	case 'u':
		if len(nums) == 0 {
			return nil
		}
		//nolint:gosec // kitty key codes are Unicode scalars; out-of-range values are ignored.
		return keyWithMods(rune(nums[0]), mod)
	case '~':
		if len(nums) == 0 {
			return nil
		}
		if nums[0] == 27 && len(nums) >= 3 {
			//nolint:gosec // modifyOtherKeys carries a Unicode scalar here.
			return keyWithMods(rune(nums[2]), nums[1])
		}
		switch nums[0] {
		case 1, 7:
			return keyEvent(KeyHome | mods)
		case 2:
			return keyEvent(KeyInsert | mods)
		case 3:
			return keyEvent(KeyDelete | mods)
		case 4, 8:
			return keyEvent(KeyEnd | mods)
		case 5:
			return keyEvent(KeyPageUp | mods)
		case 6:
			return keyEvent(KeyPageDown | mods)
		case 11:
			return keyEvent(KeyF1 | mods)
		case 12:
			return keyEvent(KeyF2 | mods)
		case 13:
			return keyEvent(KeyF3 | mods)
		case 14:
			return keyEvent(KeyF4 | mods)
		case 15:
			return keyEvent(KeyF5 | mods)
		case 17:
			return keyEvent(KeyF6 | mods)
		case 18:
			return keyEvent(KeyF7 | mods)
		case 19:
			return keyEvent(KeyF8 | mods)
		case 20:
			return keyEvent(KeyF9 | mods)
		case 21:
			return keyEvent(KeyF10 | mods)
		case 23:
			return keyEvent(KeyF11 | mods)
		case 24:
			return keyEvent(KeyF12 | mods)
		case 200:
			p.inPaste = true
			p.paste = p.paste[:0]
			return nil
		case 201:
			return nil
		}
	}
	return nil
}

func (p *inputParser) sgrMouse(params string, final byte) *Event {
	parts := strings.Split(params[1:], ";")
	if len(parts) != 3 {
		return nil
	}
	code, err1 := strconv.Atoi(parts[0])
	x, err2 := strconv.Atoi(parts[1])
	y, err3 := strconv.Atoi(parts[2])
	if err1 != nil || err2 != nil || err3 != nil {
		return nil
	}
	x--
	y--
	if x < 0 || y < 0 {
		return nil
	}
	var mods Mod
	if code&4 != 0 {
		mods |= ModShift
	}
	if code&8 != 0 {
		mods |= ModAlt
	}
	if code&16 != 0 {
		mods |= ModCtrl
	}
	if code&64 != 0 {
		switch code & 3 {
		case 0:
			return &Event{Kind: KindMouse, X: x, Y: y, Wheel: 1, Mods: mods}
		case 1:
			return &Event{Kind: KindMouse, X: x, Y: y, Wheel: -1, Mods: mods}
		case 2:
			return &Event{Kind: KindMouse, X: x, Y: y, WheelX: -1, Mods: mods}
		case 3:
			return &Event{Kind: KindMouse, X: x, Y: y, WheelX: 1, Mods: mods}
		}
		return nil
	}
	if code&32 != 0 {
		return &Event{Kind: KindMouse, X: x, Y: y, Moved: true, Mods: mods}
	}
	var btn Button
	switch code & 3 {
	case 0:
		btn = ButtonLeft
	case 1:
		btn = ButtonMiddle
	case 2:
		btn = ButtonRight
	}
	if final == 'm' {
		if btn == ButtonNone {
			btn = p.lastButton
		}
		p.lastButton = ButtonNone
		return &Event{Kind: KindMouse, X: x, Y: y, Button: btn, Down: false, Mods: mods}
	}
	if btn == ButtonNone {
		return &Event{Kind: KindMouse, X: x, Y: y, Mods: mods}
	}
	p.lastButton = btn
	return &Event{Kind: KindMouse, X: x, Y: y, Button: btn, Down: true, Mods: mods}
}

func parseCSIParams(s string) []int {
	if s == "" {
		return nil
	}
	parts := strings.Split(s, ";")
	nums := make([]int, 0, len(parts))
	for _, part := range parts {
		if i := strings.IndexByte(part, ':'); i >= 0 {
			part = part[:i]
		}
		n := 0
		for i := 0; i < len(part); i++ {
			c := part[i]
			if c < '0' || c > '9' {
				break
			}
			n = n*10 + int(c-'0')
		}
		nums = append(nums, n)
	}
	return nums
}

// modifierKey converts an xterm modifier parameter (1 + bitmask) into Key
// modifier bits: bit 1 shift, bit 2 alt, bit 4 ctrl.
func modifierKey(mod int) Key {
	if mod <= 0 {
		return 0
	}
	m := mod - 1
	var k Key
	if m&1 != 0 {
		k |= keyModShift
	}
	if m&2 != 0 {
		k |= keyModAlt
	}
	if m&4 != 0 {
		k |= keyModCtrl
	}
	return k
}

// keyWithMods maps a kitty keyboard or modifyOtherKeys key code plus xterm
// modifier parameter to an Event.
func keyWithMods(code rune, mod int) *Event {
	mods := modifierKey(mod)
	switch code {
	case 8, 127:
		return keyEvent(KeyBackspace | mods)
	case 9, 57346:
		return keyEvent(KeyTab | mods)
	case 10, 13, 57345:
		return keyEvent(KeyEnter | mods)
	case 27, 57344:
		return keyEvent(KeyEscape | mods)
	case 57347:
		return keyEvent(KeyBackspace | mods)
	case 57348:
		return keyEvent(KeyInsert | mods)
	case 57349:
		return keyEvent(KeyDelete | mods)
	case 57350:
		return keyEvent(KeyLeft | mods)
	case 57351:
		return keyEvent(KeyRight | mods)
	case 57352:
		return keyEvent(KeyUp | mods)
	case 57353:
		return keyEvent(KeyDown | mods)
	case 57354:
		return keyEvent(KeyPageUp | mods)
	case 57355:
		return keyEvent(KeyPageDown | mods)
	case 57356:
		return keyEvent(KeyHome | mods)
	case 57357:
		return keyEvent(KeyEnd | mods)
	}
	if code >= 57364 && code <= 57375 {
		return keyEvent(KeyF1 + Key(code-57364) | mods)
	}
	if code >= 0xE000 && code <= 0xF8FF {
		return nil
	}
	if mods&keyModCtrl != 0 {
		r := code
		if r >= 'A' && r <= 'Z' {
			r += 'a' - 'A'
		}
		if r >= 0x20 && r != 127 {
			return keyEvent(Key(r) | mods)
		}
		return nil
	}
	if code < 0x20 {
		return nil
	}
	r := code
	if mods&keyModShift != 0 && r >= 'a' && r <= 'z' {
		r = unicode.ToUpper(r)
	}
	if mods&keyModAlt != 0 {
		return keyEvent(Key(r) | keyModAlt)
	}
	return keyEvent(Key(r))
}

// suffixPrefix returns the length of the longest suffix of b that is a prefix
// of marker.
func suffixPrefix(b, marker []byte) int {
	maxK := min(len(b), len(marker)-1)
	for k := maxK; k > 0; k-- {
		if bytes.Equal(b[len(b)-k:], marker[:k]) {
			return k
		}
	}
	return 0
}
