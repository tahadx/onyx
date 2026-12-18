package onyx

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/tahadx/onyx/internal/terminal"
)

type fakeScreen struct {
	events     chan terminal.Event
	done       chan struct{}
	fini       bool
	shown      bool
	copied     string
	content    map[[2]int]string
	writes     int
	suspended  bool
	suspends   int
	resumes    int
	suspendErr error
}

func newFakeScreen(events ...terminal.Event) *fakeScreen {
	s := &fakeScreen{
		events: make(chan terminal.Event, len(events)+1),
		done:   make(chan struct{}),
	}
	for _, ev := range events {
		s.events <- ev
	}
	return s
}

func (s *fakeScreen) Size() (int, int)    { return 20, 2 }
func (s *fakeScreen) Sync()               {}
func (s *fakeScreen) Fini()               { s.fini = true }
func (s *fakeScreen) ShowCursor(_, _ int) {}
func (s *fakeScreen) HideCursor()         {}
func (s *fakeScreen) SetContent(x, y int, sym string, _ int, _ terminal.Style) {
	if s.content == nil {
		s.content = make(map[[2]int]string)
	}
	s.content[[2]int{x, y}] = sym
	s.writes++
}
func (s *fakeScreen) PlaceImage(int, int, int, int, []byte) {}
func (s *fakeScreen) Show()                                 { s.shown = true }
func (s *fakeScreen) CopyToClipboard(str string)            { s.copied = str }
func (s *fakeScreen) Suspend() error {
	s.suspended = true
	s.suspends++
	return s.suspendErr
}
func (s *fakeScreen) Resume() (int, int, error) {
	s.suspended = false
	s.resumes++
	// Leaving another program's screen clears the terminal, like switching
	// back to the alternate screen does on a real terminal.
	clear(s.content)
	return 20, 2, nil
}
func (s *fakeScreen) Interrupt() {
	select {
	case <-s.done:
	default:
		close(s.done)
	}
}
func (s *fakeScreen) PollEvent() (terminal.Event, bool) {
	select {
	case ev := <-s.events:
		return ev, true
	case <-s.done:
		return terminal.Event{}, false
	}
}

func TestRunWithFakeScreen(t *testing.T) {
	screen := newFakeScreen(terminal.Event{Kind: terminal.KindKey, Key: terminal.Key('x')})
	old := newScreen
	newScreen = func(bool, *os.File, *os.File, MouseMode) (screenBackend, error) { return screen, nil }
	defer func() { newScreen = old }()

	frames := 0
	var keys []Key
	theme := DefaultTheme()
	theme.Accent = Style{FG: Hex("#00ff00")}
	err := Run(context.Background(), DrawFunc(func(f *Frame) {
		frames++
		keys = append(keys, f.Keys()...)
		if f.Theme().Accent.FG != Hex("#00ff00") {
			t.Errorf("theme Accent = %v", f.Theme().Accent.FG)
		}
		Text{Text: "ok"}.Draw(f, f.Rect())
		if len(keys) > 0 {
			f.Quit()
		}
	}), WithTheme(theme), WithFPS(60), WithColorScheme(ColorSchemeLight))
	if err != nil {
		t.Fatalf("Run = %v", err)
	}
	if frames < 2 || !screen.shown || !screen.fini {
		t.Errorf("frames=%d shown=%v fini=%v", frames, screen.shown, screen.fini)
	}
	if len(keys) == 0 || keys[0] != 'x' {
		t.Errorf("keys = %v", keys)
	}
}

func TestRunPaintsStateChangedAfterDraw(t *testing.T) {
	screen := newFakeScreen(terminal.Event{Kind: terminal.KindKey, Key: terminal.Key('a')})
	old := newScreen
	newScreen = func(bool, *os.File, *os.File, MouseMode) (screenBackend, error) { return screen, nil }
	defer func() { newScreen = old }()

	label := ""
	err := Run(context.Background(), DrawFunc(func(f *Frame) {
		f.Draw(Text{Text: label})
		if len(f.Keys()) > 0 {
			label = "updated"
		}
		if label != "" && len(f.Keys()) == 0 {
			f.Quit()
		}
	}))
	if err != nil {
		t.Fatalf("Run = %v", err)
	}
	if got := screen.content[[2]int{0, 0}]; got != "u" {
		t.Fatalf("painted first cell = %q, want 'u' from paint pass", got)
	}
}

type testApp struct {
	frames int
	quit   bool
}

func (a *testApp) Draw(f *Frame) {
	a.frames++
	Text{Text: "hi"}.Draw(f, f.Rect())
	if len(f.Keys()) > 0 {
		a.quit = true
		f.Quit()
	}
}

func TestRunDrawsApp(t *testing.T) {
	screen := newFakeScreen(terminal.Event{Kind: terminal.KindKey, Key: terminal.Key('x')})
	old := newScreen
	newScreen = func(bool, *os.File, *os.File, MouseMode) (screenBackend, error) { return screen, nil }
	defer func() { newScreen = old }()

	app := &testApp{}
	if err := Run(context.Background(), app); err != nil {
		t.Fatalf("Run = %v", err)
	}
	if app.frames < 1 || !app.quit {
		t.Fatalf("frames=%d quit=%v", app.frames, app.quit)
	}
	if got := screen.content[[2]int{0, 0}]; got != "h" {
		t.Fatalf("first cell = %q, want 'h'", got)
	}
}

func TestRunCancel(t *testing.T) {
	screen := newFakeScreen()
	old := newScreen
	newScreen = func(bool, *os.File, *os.File, MouseMode) (screenBackend, error) { return screen, nil }
	defer func() { newScreen = old }()

	ctx, cancel := context.WithCancel(context.Background())
	started := make(chan struct{})
	runErr := make(chan error, 1)
	go func() {
		runErr <- Run(ctx, DrawFunc(func(f *Frame) {
			select {
			case <-started:
			default:
				close(started)
			}
		}))
	}()
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for first frame")
	}
	cancel()
	select {
	case err := <-runErr:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("Run = %v, want context.Canceled", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for cancel")
	}
	if !screen.fini {
		t.Error("terminal was not restored")
	}
}

func TestRunAlreadyCanceled(t *testing.T) {
	old := newScreen
	newScreen = func(bool, *os.File, *os.File, MouseMode) (screenBackend, error) {
		t.Fatal("screen created for canceled context")
		return nil, nil
	}
	defer func() { newScreen = old }()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := Run(ctx, DrawFunc(func(f *Frame) {}))
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Run = %v, want context.Canceled", err)
	}
}

func TestRunPasteArrivesAsPaste(t *testing.T) {
	screen := newFakeScreen(terminal.Event{Kind: terminal.KindPaste, Text: "ab\nc"})
	old := newScreen
	newScreen = func(bool, *os.File, *os.File, MouseMode) (screenBackend, error) { return screen, nil }
	defer func() { newScreen = old }()

	var pastes []string
	var keys []Key
	err := Run(context.Background(), DrawFunc(func(f *Frame) {
		if keys := f.Keys(); len(keys) > 0 {
			f.Quit()
		}
		if ps := f.Pastes(); len(ps) > 0 {
			pastes = append(pastes, ps...)
			keys = f.Keys()
			got := f.ConsumePastes()
			if len(got) != 1 || got[0] != "ab\nc" {
				t.Fatalf("ConsumePastes = %q", got)
			}
			f.Quit()
		}
	}))
	if err != nil {
		t.Fatalf("Run = %v", err)
	}
	if len(pastes) != 1 || pastes[0] != "ab\nc" || len(keys) != 0 {
		t.Fatalf("pastes = %q keys = %v", pastes, keys)
	}
}

func TestRunRestoresTerminalOnPanic(t *testing.T) {
	screen := newFakeScreen()
	old := newScreen
	newScreen = func(bool, *os.File, *os.File, MouseMode) (screenBackend, error) { return screen, nil }
	defer func() { newScreen = old }()

	defer func() {
		if recover() == nil {
			t.Fatal("Run did not re-panic")
		}
		if !screen.fini {
			t.Fatal("terminal was not restored before re-panic")
		}
	}()
	_ = Run(context.Background(), DrawFunc(func(f *Frame) { panic("boom") }))
}

func TestTerminalKeyConstantsMatchPublic(t *testing.T) {
	pairs := []struct {
		pub  Key
		term terminal.Key
	}{
		{KeyEnter, terminal.KeyEnter},
		{KeyEscape, terminal.KeyEscape},
		{KeyTab, terminal.KeyTab},
		{KeyBacktab, terminal.KeyBacktab},
		{KeyBackspace, terminal.KeyBackspace},
		{KeyDelete, terminal.KeyDelete},
		{KeyPageUp, terminal.KeyPageUp},
		{KeyDown, terminal.KeyDown},
		{KeyShiftRight, terminal.KeyShiftRight},
		{KeyCtrlHome, terminal.KeyCtrlHome},
		{KeyCtrlA, terminal.KeyCtrlA},
		{KeyCtrlC, terminal.KeyCtrlC},
		{KeyCtrlZ, terminal.KeyCtrlZ},
		{KeyF1, terminal.KeyF1},
		{KeyF12, terminal.KeyF12},
	}
	for _, pair := range pairs {
		if Key(pair.term) != pair.pub {
			t.Errorf("Key(%d) = %d, want %d", pair.term, Key(pair.term), pair.pub)
		}
	}
}

func TestExitReasons(t *testing.T) {
	screen := newFakeScreen()
	old := newScreen
	newScreen = func(bool, *os.File, *os.File, MouseMode) (screenBackend, error) { return screen, nil }
	defer func() { newScreen = old }()

	p := NewProgram(DrawFunc(func(f *Frame) { f.Quit() }))
	if err := p.Run(context.Background()); err != nil {
		t.Fatal(err)
	}
	if p.Exit() != ExitQuit {
		t.Fatalf("quit exit = %v", p.Exit())
	}

	screen = newFakeScreen(terminal.Event{Kind: terminal.KindKey, Key: terminal.KeyCtrlC})
	newScreen = func(bool, *os.File, *os.File, MouseMode) (screenBackend, error) { return screen, nil }
	p = NewProgram(DrawFunc(func(f *Frame) {}))
	if err := p.Run(context.Background()); err != nil {
		t.Fatal(err)
	}
	if p.Exit() != ExitInterrupt {
		t.Fatalf("interrupt exit = %v", p.Exit())
	}
}

func TestSuspendRestoresAroundFunc(t *testing.T) {
	screen := newFakeScreen(terminal.Event{Kind: terminal.KindKey, Key: terminal.Key('e')})
	old := newScreen
	newScreen = func(bool, *os.File, *os.File, MouseMode) (screenBackend, error) { return screen, nil }
	defer func() { newScreen = old }()

	var ran, during bool
	err := Run(context.Background(), DrawFunc(func(f *Frame) {
		if len(f.Keys()) > 0 {
			f.Suspend(func() error {
				ran = true
				during = screen.suspended
				return nil
			})
		}
		if ran {
			f.Quit()
		}
	}))
	if err != nil {
		t.Fatal(err)
	}
	if !ran || !during || screen.suspended || screen.suspends != 1 || screen.resumes != 1 || !screen.fini {
		t.Fatalf("ran=%v during=%v suspended=%v suspends=%d resumes=%d fini=%v", ran, during, screen.suspended, screen.suspends, screen.resumes, screen.fini)
	}
}

func TestFocusRepaintsUnchangedFrame(t *testing.T) {
	screen := newFakeScreen(
		terminal.Event{Kind: terminal.KindFocus, Focused: true},
		terminal.Event{Kind: terminal.KindKey, Key: terminal.Key('q')},
	)
	old := newScreen
	newScreen = func(bool, *os.File, *os.File, MouseMode) (screenBackend, error) { return screen, nil }
	defer func() { newScreen = old }()

	err := Run(context.Background(), DrawFunc(func(f *Frame) {
		Text{Text: "ok"}.Draw(f, f.Rect())
		for _, k := range f.Keys() {
			if k == 'q' {
				f.Quit()
			}
		}
	}))
	if err != nil {
		t.Fatal(err)
	}
	if screen.writes < 42 {
		t.Fatalf("focus did not repaint the full frame: writes=%d", screen.writes)
	}
}

func TestSuspendResumeRepaintsUnchangedFrame(t *testing.T) {
	screen := newFakeScreen(terminal.Event{Kind: terminal.KindKey, Key: terminal.Key('e')})
	old := newScreen
	newScreen = func(bool, *os.File, *os.File, MouseMode) (screenBackend, error) { return screen, nil }
	defer func() { newScreen = old }()

	err := Run(context.Background(), DrawFunc(func(f *Frame) {
		Text{Text: "ok"}.Draw(f, f.Rect())
		for _, k := range f.Keys() {
			switch k {
			case 'e':
				f.Suspend(func() error {
					screen.events <- terminal.Event{Kind: terminal.KindKey, Key: terminal.Key('q')}
					return nil
				})
			case 'q':
				f.Quit()
			}
		}
	}))
	if err != nil {
		t.Fatal(err)
	}
	if screen.suspends != 1 || screen.resumes != 1 {
		t.Fatalf("suspends=%d resumes=%d", screen.suspends, screen.resumes)
	}
	if got := screen.content[[2]int{0, 0}]; got != "o" {
		t.Fatalf("frame was not repainted after resume: cell=%q", got)
	}
	if got := screen.content[[2]int{1, 0}]; got != "k" {
		t.Fatalf("frame was not repainted after resume: cell=%q", got)
	}
}

func TestSuspendErrorAbortsRun(t *testing.T) {
	screen := newFakeScreen(terminal.Event{Kind: terminal.KindKey, Key: terminal.Key('e')})
	old := newScreen
	newScreen = func(bool, *os.File, *os.File, MouseMode) (screenBackend, error) { return screen, nil }
	defer func() { newScreen = old }()

	err := Run(context.Background(), DrawFunc(func(f *Frame) {
		if len(f.Keys()) > 0 {
			f.Suspend(func() error { return errors.New("editor failed") })
		}
	}))
	if err == nil || err.Error() != "editor failed" {
		t.Fatalf("Run = %v", err)
	}
	if screen.suspended || screen.resumes != 1 || !screen.fini {
		t.Fatalf("suspended=%v resumes=%d fini=%v", screen.suspended, screen.resumes, screen.fini)
	}
}

func TestPaintingPassHasNoInput(t *testing.T) {
	f := NewTestFrame(10, 1)
	var passes, fresh int
	f.Press('a')
	f.Draw(func(fr *Frame) {
		passes++
		if fr.Painting() {
			if len(fr.Keys()) != 0 {
				t.Errorf("paint keys = %v", fr.Keys())
			}
			return
		}
		fresh++
		if len(fr.Keys()) != 1 {
			t.Errorf("keys = %v", fr.Keys())
		}
	})
	if passes != 2 || fresh != 1 {
		t.Fatalf("passes=%d fresh=%d", passes, fresh)
	}
}

func TestTestFrameCopiesToClipboard(t *testing.T) {
	f := NewTestFrame(4, 1)
	f.Draw(func(fr *Frame) { fr.Copy("hello") })
	if got := f.Copied(); got != "hello" {
		t.Errorf("Copied = %q", got)
	}
}

func TestNewTerminalKeyConstantsMatchPublic(t *testing.T) {
	pairs := []struct {
		pub  Key
		term terminal.Key
	}{
		{KeyCtrlLeft, terminal.KeyCtrlLeft},
		{KeyCtrlRight, terminal.KeyCtrlRight},
		{KeyCtrlUp, terminal.KeyCtrlUp},
		{KeyCtrlDown, terminal.KeyCtrlDown},
		{KeyCtrlBackspace, terminal.KeyCtrlBackspace},
		{KeyCtrlDelete, terminal.KeyCtrlDelete},
		{KeyShiftDelete, terminal.KeyShiftDelete},
		{KeyCtrlInsert, terminal.KeyCtrlInsert},
		{KeyCtrlShiftC, terminal.KeyCtrlShiftC},
	}
	for _, pair := range pairs {
		if Key(pair.term) != pair.pub {
			t.Errorf("Key(%d) = %d, want %d", pair.term, Key(pair.term), pair.pub)
		}
	}
}

func TestWithInlineSetsConfig(t *testing.T) {
	var cfg runConfig
	WithInline()(&cfg)
	if !cfg.inline {
		t.Fatal("WithInline did not set inline")
	}
}

func TestWithMouseAndIOSetConfig(t *testing.T) {
	var cfg runConfig
	WithMouse(MouseAll)(&cfg)
	if cfg.mouse != MouseAll {
		t.Fatalf("mouse = %v, want MouseAll", cfg.mouse)
	}
	in, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatal(err)
	}
	defer in.Close()
	out, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer out.Close()
	WithIO(in, out)(&cfg)
	if cfg.in != in || cfg.out != out {
		t.Fatal("WithIO did not set files")
	}
}
