package onyx

import (
	"fmt"
	"strings"

	"github.com/tahadx/onyx/internal/terminal"
)

// Mod is a set of keyboard or pointer modifiers.
type Mod uint8

const (
	// ModShift is the Shift modifier.
	ModShift Mod = 1 << iota
	// ModCtrl is the Control modifier.
	ModCtrl
	// ModAlt is the Alt or Option modifier.
	ModAlt
)

// Key is one key press: a printable rune value (for example 'q' or ' ') or a
// named key constant such as KeyEnter or KeyDown. Modifiers are carried on
// the key; Ctrl('a'), Alt('x'), and Ctrl('q') build modified keys. An
// unmodified key compares directly: k == 'q' or k == KeyDown.
type Key int

const (
	keyNamed    Key = 1 << 21
	keyModShift Key = 1 << 24
	keyModCtrl  Key = 1 << 25
	keyModAlt   Key = 1 << 26
	keyModMask      = keyModShift | keyModCtrl | keyModAlt
)

// Named keys.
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

// Modified named keys and common control keys. Ctrl(r) and Alt(r) build any
// modified character key, for example Ctrl('/') or Alt('1').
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

// KeyNone is the zero key, reported for an unrecognized key.
const KeyNone Key = 0

// Ctrl returns k with the Control modifier added.
func Ctrl(k Key) Key { return k | keyModCtrl }

// Alt returns k with the Alt modifier added.
func Alt(k Key) Key { return k | keyModAlt }

// Shift returns k with the Shift modifier added.
func Shift(k Key) Key { return k | keyModShift }

// Mods returns k's modifiers.
func (k Key) Mods() Mod {
	var m Mod
	if k&keyModShift != 0 {
		m |= ModShift
	}
	if k&keyModCtrl != 0 {
		m |= ModCtrl
	}
	if k&keyModAlt != 0 {
		m |= ModAlt
	}
	return m
}

// WithMod replaces k's modifiers with m.
func (k Key) WithMod(m Mod) Key {
	k &^= keyModMask
	if m&ModShift != 0 {
		k |= keyModShift
	}
	if m&ModCtrl != 0 {
		k |= keyModCtrl
	}
	if m&ModAlt != 0 {
		k |= keyModAlt
	}
	return k
}

func (k Key) base() Key { return k &^ keyModMask }

// IsRune reports whether k is an unmodified printable rune key.
func (k Key) IsRune() bool {
	return k.Mods() == 0 && k.base() > 0 && k.base() < keyNamed
}

// Rune returns the base rune for a character key, including modified keys
// such as Ctrl('a'), or 0 for named keys.
func (k Key) Rune() rune {
	b := k.base()
	if b <= 0 || b >= keyNamed {
		return 0
	}
	return rune(b)
}

// String returns a readable key name such as "enter", "ctrl+c", or "shift+tab".
func (k Key) String() string {
	var parts []string
	if k&keyModCtrl != 0 {
		parts = append(parts, "ctrl")
	}
	if k&keyModAlt != 0 {
		parts = append(parts, "alt")
	}
	if k&keyModShift != 0 {
		parts = append(parts, "shift")
	}
	base := k.base()
	var name string
	if r := k.Rune(); r != 0 {
		if r == ' ' {
			name = "space"
		} else {
			name = string(r)
		}
	} else {
		switch base {
		case KeyEnter:
			name = "enter"
		case KeyEscape:
			name = "esc"
		case KeyTab:
			name = "tab"
		case KeyBackspace:
			name = "backspace"
		case KeyDelete:
			name = "delete"
		case KeyInsert:
			name = "insert"
		case KeyHome:
			name = "home"
		case KeyEnd:
			name = "end"
		case KeyUp:
			name = "up"
		case KeyDown:
			name = "down"
		case KeyLeft:
			name = "left"
		case KeyRight:
			name = "right"
		case KeyPageUp:
			name = "pageup"
		case KeyPageDown:
			name = "pagedown"
		case KeyF1:
			name = "f1"
		case KeyF2:
			name = "f2"
		case KeyF3:
			name = "f3"
		case KeyF4:
			name = "f4"
		case KeyF5:
			name = "f5"
		case KeyF6:
			name = "f6"
		case KeyF7:
			name = "f7"
		case KeyF8:
			name = "f8"
		case KeyF9:
			name = "f9"
		case KeyF10:
			name = "f10"
		case KeyF11:
			name = "f11"
		case KeyF12:
			name = "f12"
		default:
			name = fmt.Sprintf("key(%#x)", int(base))
		}
	}
	parts = append(parts, name)
	return strings.Join(parts, "+")
}

// MouseButton identifies the button involved in a mouse event.
type MouseButton int

const (
	// ButtonNone is no mouse button.
	ButtonNone MouseButton = iota
	// ButtonLeft is the left mouse button.
	ButtonLeft
	// ButtonRight is the right mouse button.
	ButtonRight
	// ButtonMiddle is the middle mouse button.
	ButtonMiddle
)

// Mouse is this frame's pointer state. X and Y are the latest pointer position;
// Known is false until the first mouse event arrives. Moved is true when the
// pointer moved this frame. Clicked is true on the frame a button goes down
// and does not repeat while it is held; Released is true on the frame it goes
// up; Down is true while a button is held. Button names the button involved in
// the press/release or currently held (left, right, or middle). Use ButtonLeft
// to test for the primary click. Wheel carries the vertical wheel delta and
// WheelX carries the horizontal delta (positive scrolls right). Mods holds the
// pointer modifiers from the latest mouse event.
type Mouse struct {
	X, Y     int
	Known    bool
	Moved    bool
	Clicked  bool // left/right/middle press edge
	Released bool // release edge
	Down     bool // a button is currently held
	Button   MouseButton
	Wheel    int
	WheelX   int
	Mods     Mod
}

type eventKind int

const (
	eventKey eventKind = iota
	eventMouse
	eventResize
	eventPaste
)

type event struct {
	kind     eventKind
	key      Key
	paste    string
	x, y     int
	button   MouseButton
	down     bool
	moved    bool
	wheel    int
	wheelX   int
	mods     Mod
	width    int
	height   int
	consumed bool
}

func toEvent(ev terminal.Event) event {
	switch ev.Kind {
	case terminal.KindKey:
		return event{kind: eventKey, key: Key(ev.Key)}
	case terminal.KindPaste:
		return event{kind: eventPaste, paste: ev.Text}
	case terminal.KindMouse:
		return event{
			kind:   eventMouse,
			x:      ev.X,
			y:      ev.Y,
			button: MouseButton(ev.Button),
			down:   ev.Down,
			moved:  ev.Moved,
			wheel:  ev.Wheel,
			wheelX: ev.WheelX,
			mods:   Mod(ev.Mods),
		}
	case terminal.KindResize:
		return event{kind: eventResize, width: ev.Width, height: ev.Height}
	default:
		return event{}
	}
}
