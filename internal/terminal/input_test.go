package terminal

import (
	"bytes"
	"strings"
	"testing"
)

func keysOf(events []Event) []Key {
	var keys []Key
	for _, ev := range events {
		if ev.Kind == KindKey {
			keys = append(keys, ev.Key)
		}
	}
	return keys
}

func TestParserKeys(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  []Key
	}{
		{"ascii", "abc", []Key{'a', 'b', 'c'}},
		{"utf8", "é", []Key{'é'}},
		{"enter", "\r", []Key{KeyEnter}},
		{"tab", "\t", []Key{KeyTab}},
		{"del", "\x7f", []Key{KeyBackspace}},
		{"bs", "\x08", []Key{KeyBackspace}},
		{"ctrl-c", "\x03", []Key{KeyCtrlC}},
		{"ctrl-z", "\x1a", []Key{KeyCtrlZ}},
		{"up", "\x1b[A", []Key{KeyUp}},
		{"down", "\x1b[B", []Key{KeyDown}},
		{"right", "\x1b[C", []Key{KeyRight}},
		{"left", "\x1b[D", []Key{KeyLeft}},
		{"shift-right", "\x1b[1;2C", []Key{KeyShiftRight}},
		{"shift-up", "\x1b[1;2A", []Key{KeyShiftUp}},
		{"ctrl-home", "\x1b[1;5H", []Key{KeyCtrlHome}},
		{"shift-end", "\x1b[1;2F", []Key{KeyShiftEnd}},
		{"backtab", "\x1b[Z", []Key{KeyBacktab}},
		{"home-tilde", "\x1b[1~", []Key{KeyHome}},
		{"end-tilde", "\x1b[4~", []Key{KeyEnd}},
		{"insert", "\x1b[2~", []Key{KeyInsert}},
		{"delete", "\x1b[3~", []Key{KeyDelete}},
		{"page-up", "\x1b[5~", []Key{KeyPageUp}},
		{"page-down", "\x1b[6~", []Key{KeyPageDown}},
		{"ss3-up", "\x1bOA", []Key{KeyUp}},
		{"ss3-f1", "\x1bOP", []Key{KeyF1}},
		{"f5", "\x1b[15~", []Key{KeyF5}},
		{"f12", "\x1b[24~", []Key{KeyF12}},
		{"alt-x", "\x1bx", []Key{'x' | keyModAlt}},
		{"unknown-csi", "\x1b[99zq", []Key{'q'}},
		{"osc-ignored", "\x1b]52;c;aGk=\x07x", []Key{'x'}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var p inputParser
			evs := p.feed([]byte(tt.input), false)
			got := keysOf(evs)
			if len(got) != len(tt.want) {
				t.Fatalf("keys = %v, want %v (events %+v)", got, tt.want, evs)
			}
			for i := range got {
				if got[i] != tt.want[i] {
					t.Fatalf("keys = %v, want %v", got, tt.want)
				}
			}
		})
	}
}

func TestParserEscapeTimeoutAndSplit(t *testing.T) {
	var p inputParser
	if evs := p.feed([]byte("\x1b"), false); len(evs) != 0 {
		t.Fatalf("lone esc emitted early: %+v", evs)
	}
	if !p.needsTimeout() {
		t.Fatal("lone esc should schedule a timeout")
	}
	evs := p.feed(nil, true)
	if len(evs) != 1 || evs[0].Key != KeyEscape {
		t.Fatalf("forced esc = %+v", evs)
	}

	p = inputParser{}
	if evs := p.feed([]byte("\x1b["), false); len(evs) != 0 {
		t.Fatalf("incomplete CSI emitted: %+v", evs)
	}
	evs = p.feed([]byte("A"), false)
	if len(evs) != 1 || evs[0].Key != KeyUp {
		t.Fatalf("split CSI = %+v", evs)
	}

	p = inputParser{}
	if evs := p.feed([]byte{0xc3}, false); len(evs) != 0 {
		t.Fatalf("incomplete UTF-8 emitted: %+v", evs)
	}
	evs = p.feed([]byte{0xa9}, false)
	if len(evs) != 1 || evs[0].Key != 'é' {
		t.Fatalf("split UTF-8 = %+v", evs)
	}
}

func TestParserPaste(t *testing.T) {
	var p inputParser
	evs := p.feed([]byte("a\x1b[200~hello\nworld\x1b[201~b"), false)
	if len(evs) != 3 || evs[0].Key != 'a' || evs[2].Key != 'b' {
		t.Fatalf("events = %+v", evs)
	}
	if evs[1].Kind != KindPaste || evs[1].Text != "hello\nworld" {
		t.Fatalf("paste = %+v", evs[1])
	}

	p = inputParser{}
	if evs := p.feed([]byte("\x1b[200~ab\x1b[20"), false); len(evs) != 0 {
		t.Fatalf("partial paste emitted %+v", evs)
	}
	evs = p.feed([]byte("1~z"), false)
	if len(evs) != 2 || evs[0].Kind != KindPaste || evs[0].Text != "ab" || evs[1].Key != 'z' {
		t.Fatalf("split paste = %+v", evs)
	}
}

func TestParserMouse(t *testing.T) {
	tests := []struct {
		name   string
		seq    string
		x, y   int
		button Button
		down   bool
		wheel  int
	}{
		{"left press", "\x1b[<0;3;4M", 2, 3, ButtonLeft, true, 0},
		{"left release", "\x1b[<0;3;4m", 2, 3, ButtonLeft, false, 0},
		{"drag motion", "\x1b[<32;3;4M", 2, 3, ButtonNone, false, 0},
		{"hover motion", "\x1b[<35;3;4M", 2, 3, ButtonNone, false, 0},
		{"right press", "\x1b[<2;1;1M", 0, 0, ButtonRight, true, 0},
		{"middle press", "\x1b[<1;5;6M", 4, 5, ButtonMiddle, true, 0},
		{"wheel up", "\x1b[<64;5;6M", 4, 5, ButtonNone, false, 1},
		{"wheel down", "\x1b[<65;5;6M", 4, 5, ButtonNone, false, -1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var p inputParser
			evs := p.feed([]byte(tt.seq), false)
			if len(evs) != 1 {
				t.Fatalf("events = %+v", evs)
			}
			ev := evs[0]
			if ev.Kind != KindMouse || ev.X != tt.x || ev.Y != tt.y || ev.Button != tt.button || ev.Down != tt.down || ev.Wheel != tt.wheel {
				t.Errorf("event = %+v", ev)
			}
		})
	}
}

func TestParserMouseReleaseWithoutCode(t *testing.T) {
	var p inputParser
	p.feed([]byte("\x1b[<0;2;2M"), false)
	evs := p.feed([]byte("\x1b[<3;2;2m"), false)
	if len(evs) != 1 || evs[0].Button != ButtonLeft || evs[0].Down {
		t.Fatalf("release = %+v", evs)
	}
}

func TestAppendSGR(t *testing.T) {
	rgb := 1<<24 | 0xff<<16 | 0x88<<8
	idx := 1<<25 | 42
	st := Style{FG: rgb, BG: idx, Mods: int(ModBold | ModUnderline)}
	out := string(appendSGR(nil, st, profileTrueColor))
	if !strings.HasPrefix(out, "\x1b[0;38;2;255;136;0;48;5;42;1;4m") {
		t.Errorf("truecolor SGR = %q", out)
	}
	out = string(appendSGR(nil, Style{FG: rgb}, profileANSI256))
	if !strings.Contains(out, ";38;5;") {
		t.Errorf("256 SGR = %q", out)
	}
	if got := string(appendSGR(nil, st, profileAscii)); got != "\x1b[0;1;4m" {
		t.Errorf("NO_COLOR SGR = %q", got)
	}
	if got := string(appendSGR(nil, st, profilePlain)); got != "\x1b[0m" {
		t.Errorf("plain SGR = %q", got)
	}
}

func TestScreenOutput(t *testing.T) {
	var buf bytes.Buffer
	s := &Screen{out: &buf, curX: -1, curY: -1, profile: profileTrueColor}
	s.width.Store(10)
	s.height.Store(2)
	s.SetContent(0, 0, "hi", 2, Style{})
	s.SetContent(2, 0, "x", 1, Style{Mods: int(ModBold)})
	s.ShowCursor(3, 0)
	s.Show()
	got := buf.String()
	if !strings.Contains(got, "hi") || !strings.Contains(got, "x") || !strings.Contains(got, ";1m") {
		t.Errorf("output = %q", got)
	}
	if !strings.Contains(got, "\x1b[?25h") {
		t.Errorf("cursor not shown: %q", got)
	}
	if !strings.Contains(got, "\x1b[1;1H") {
		t.Errorf("cursor move missing: %q", got)
	}
}

func TestClipboardSequence(t *testing.T) {
	got := clipboardSequence("hi")
	want := "\x1b]52;c;aGk=\x07"
	if got != want {
		t.Errorf("clipboardSequence(hi) = %q, want %q", got, want)
	}
}

func TestParserModernKeyProtocols(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  Key
	}{
		{"kitty ctrl-a", "\x1b[97;5u", KeyCtrlA},
		{"kitty ctrl-shift-c", "\x1b[99;6u", KeyCtrlShiftC},
		{"ctrl-insert", "\x1b[2;5~", KeyCtrlInsert},
		{"shift-delete", "\x1b[3;2~", KeyShiftDelete},
		{"kitty enter", "\x1b[13u", KeyEnter},
		{"kitty escape", "\x1b[27u", KeyEscape},
		{"kitty tab", "\x1b[9u", KeyTab},
		{"kitty shift-tab", "\x1b[9;2u", KeyBacktab},
		{"kitty backspace", "\x1b[127u", KeyBackspace},
		{"kitty ctrl-backspace", "\x1b[127;5u", KeyCtrlBackspace},
		{"ctrl-right csi", "\x1b[1;5C", KeyCtrlRight},
		{"ctrl-left csi", "\x1b[1;5D", KeyCtrlLeft},
		{"ctrl-up csi", "\x1b[1;5A", KeyCtrlUp},
		{"ctrl-down csi", "\x1b[1;5B", KeyCtrlDown},
		{"ctrl-delete", "\x1b[3;5~", KeyCtrlDelete},
		{"mok ctrl-c", "\x1b[27;5;99~", KeyCtrlC},
		{"mok shift-tab", "\x1b[27;2;9~", KeyBacktab},
		{"mok ctrl-backspace", "\x1b[27;5;127~", KeyCtrlBackspace},
		{"mok enter", "\x1b[27;1;13~", KeyEnter},
		{"mok escape", "\x1b[27;1;27~", KeyEscape},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var p inputParser
			evs := p.feed([]byte(tt.input), false)
			if len(evs) != 1 || evs[0].Kind != KindKey || evs[0].Key != tt.want {
				t.Fatalf("events = %+v, want key %d", evs, tt.want)
			}
		})
	}
}

func FuzzInputParser(f *testing.F) {
	seeds := []string{
		"a", "é", "\x1b", "\x1b[A", "\x1b[1;5C", "\x1b[200~hi\n\x1b[201~",
		"\x1b[<0;3;4M", "\x1b[<65;5;6M", "\x1b[97;5u", "\x1b[27;5;99~",
		"\x1b]52;c;aGk=\x07", "\x1bOP",
	}
	for _, s := range seeds {
		f.Add([]byte(s))
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		var p inputParser
		for len(data) > 0 {
			n := min(len(data), 7)
			for _, ev := range p.feed(data[:n], false) {
				switch ev.Kind {
				case KindKey:
					if ev.Key == 0 {
						t.Fatalf("zero key event from %q", data)
					}
				case KindMouse:
					if ev.X < 0 || ev.Y < 0 {
						t.Fatalf("negative mouse coords %+v", ev)
					}
				}
			}
			data = data[n:]
		}
		_ = p.feed(nil, true)
	})
}

func TestParserExtendedKeysAndMouse(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  Key
	}{
		{"alt-x-csi", "\x1b[120;3u", 'x' | keyModAlt},
		{"ctrl-alt-a", "\x1b\x01", 'a' | keyModCtrl | keyModAlt},
		{"ctrl-shift-c", "\x1b[99;6u", KeyCtrlShiftC},
		{"ctrl-slash-kitty", "\x1b[47;5u", '/' | keyModCtrl},
		{"ctrl-space-kitty", "\x1b[32;5u", ' ' | keyModCtrl},
		{"ctrl-space-legacy", "\x00", ' ' | keyModCtrl},
		{"ctrl-backslash", "\x1c", '\\' | keyModCtrl},
		{"alt-enter", "\x1b[13;3u", KeyEnter | keyModAlt},
		{"shift-pageup", "\x1b[5;2~", KeyPageUp | keyModShift},
		{"ctrl-shift-right", "\x1b[1;6C", KeyRight | keyModCtrl | keyModShift},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var p inputParser
			evs := p.feed([]byte(tt.input), false)
			if len(evs) != 1 || evs[0].Kind != KindKey || evs[0].Key != tt.want {
				t.Fatalf("events = %+v, want key %d (%x)", evs, tt.want, int(tt.want))
			}
		})
	}

	var p inputParser
	evs := p.feed([]byte("\x1b[<4;3;4M"), false)
	if len(evs) != 1 || evs[0].Kind != KindMouse || evs[0].Button != ButtonLeft || !evs[0].Down || evs[0].Mods&ModShift == 0 {
		t.Fatalf("shift click = %+v", evs)
	}
	evs = p.feed([]byte("\x1b[<66;3;4M"), false)
	if len(evs) != 1 || evs[0].WheelX != -1 {
		t.Fatalf("wheel left = %+v", evs)
	}
	evs = p.feed([]byte("\x1b[<35;5;6M"), false)
	if len(evs) != 1 || !evs[0].Moved || evs[0].X != 4 || evs[0].Y != 5 {
		t.Fatalf("motion = %+v", evs)
	}
}

func TestFocusEvents(t *testing.T) {
	var p inputParser
	in := p.feed([]byte("\x1b[I\x1b[O"), false)
	if len(in) != 2 || in[0].Kind != KindFocus || !in[0].Focused || in[1].Kind != KindFocus || in[1].Focused {
		t.Fatalf("focus events = %+v", in)
	}
}

func TestSeqModesOnMouseModes(t *testing.T) {
	click := seqModesOn(MouseClick)
	if !strings.Contains(click, "\x1b[?1002h") || strings.Contains(click, "\x1b[?1003h") {
		t.Errorf("MouseClick modes = %q", click)
	}
	all := seqModesOn(MouseAll)
	if !strings.Contains(all, "\x1b[?1003h") {
		t.Errorf("MouseAll modes = %q", all)
	}
	off := seqModesOn(MouseOff)
	if strings.Contains(off, "\x1b[?1000h") || strings.Contains(off, "\x1b[?1002h") || strings.Contains(off, "\x1b[?1003h") {
		t.Errorf("MouseOff enables mouse: %q", off)
	}
	if !strings.Contains(off, "\x1b[?1004h") {
		t.Errorf("MouseOff should keep focus reporting: %q", off)
	}
	if !strings.Contains(seqModesOff, "\x1b[?1002l") || !strings.Contains(seqModesOff, "\x1b[?1004l") {
		t.Errorf("teardown does not disable input modes: %q", seqModesOff)
	}
}

func TestDetectProfileHonorsNoColorAndDumb(t *testing.T) {
	t.Setenv("TERM", "xterm-256color")
	t.Setenv("NO_COLOR", "1")
	if got := detectProfile(); got != profileAscii {
		t.Errorf("NO_COLOR profile = %d, want attributes-only profile", got)
	}
	t.Setenv("TERM", "dumb")
	if got := detectProfile(); got != profilePlain {
		t.Errorf("TERM=dumb profile = %d, want plain profile", got)
	}
}
