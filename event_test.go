package onyx

import (
	"testing"

	"github.com/tahadx/onyx/internal/terminal"
)

func TestKeyRuneAndNamed(t *testing.T) {
	if !Key('a').IsRune() || Key('a').Rune() != 'a' {
		t.Error("rune key detection failed")
	}
	if KeyEnter.IsRune() || KeyEnter.Rune() != 0 {
		t.Error("named key reported as rune")
	}
	if KeyNone.IsRune() {
		t.Error("KeyNone is a rune")
	}
}

func TestToEventKinds(t *testing.T) {
	if ev := toEvent(terminal.Event{Kind: terminal.KindKey, Key: terminal.KeyEnter}); ev.kind != eventKey || ev.key != KeyEnter {
		t.Errorf("key event = %+v", ev)
	}
	if ev := toEvent(terminal.Event{Kind: terminal.KindMouse, X: 2, Y: 3, Button: terminal.ButtonLeft, Down: true}); ev.kind != eventMouse || ev.x != 2 || !ev.down {
		t.Errorf("mouse event = %+v", ev)
	}
	if ev := toEvent(terminal.Event{Kind: terminal.KindResize, Width: 8, Height: 4}); ev.kind != eventResize || ev.width != 8 {
		t.Errorf("resize event = %+v", ev)
	}
}

func TestKeyModifiersAndString(t *testing.T) {
	if KeyCtrlA != Ctrl('a') || Alt('x').Mods() != ModAlt {
		t.Fatalf("modifier constructors: Ctrl('a')=%v Alt('x')=%v", Ctrl('a'), Alt('x'))
	}
	if got := Ctrl(Shift('c')).Mods(); got != ModCtrl|ModShift {
		t.Errorf("Ctrl(Shift('c')).Mods() = %v", got)
	}
	if !Ctrl('a').IsRune() {
		// A modified character key still carries its base rune for matching,
		// but IsRune is reserved for unmodified printable text input.
	} else {
		t.Error("Ctrl('a').IsRune() = true, want false")
	}
	if got := Ctrl('a').Rune(); got != 'a' {
		t.Errorf("Ctrl('a').Rune() = %q", got)
	}
	if KeyEnter.IsRune() || KeyEnter.Rune() != 0 {
		t.Error("KeyEnter reported as rune")
	}
	cases := map[string]Key{
		"ctrl+a":       Ctrl('a'),
		"alt+x":        Alt('x'),
		"ctrl+alt+_":   Ctrl(Alt('_')),
		"shift+tab":    KeyBacktab,
		"ctrl+enter":   Ctrl(KeyEnter),
		"ctrl+f1":      Ctrl(KeyF1),
		"ctrl+space":   Ctrl(' '),
		"ctrl+shift+c": KeyCtrlShiftC,
	}
	for want, k := range cases {
		if got := k.String(); got != want {
			t.Errorf("String(%v) = %q, want %q", int(k), got, want)
		}
	}
	if got := KeyTab.WithMod(ModShift); got != KeyBacktab {
		t.Errorf("KeyTab.WithMod(Shift) = %v, want KeyBacktab", got)
	}
}
