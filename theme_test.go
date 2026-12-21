package onyx

import "testing"

func TestDefaultThemeResolves(t *testing.T) {
	th := DefaultTheme()
	if !th.Title.FG.isAdaptive() || !th.Selection.BG.isAdaptive() || !th.Background.isAdaptive() {
		t.Errorf("default theme does not carry adaptive colors: %+v", th)
	}
	dark := th.resolve(ColorSchemeDark)
	if dark.Title.FG != Hex("#58a6ff") || !dark.Title.Bold {
		t.Errorf("dark Title = %+v", dark.Title)
	}
	if dark.Text.FG != Hex("#e0e0e0") || dark.Muted.FG != Hex("#8b949e") {
		t.Errorf("dark text/muted = %+v %+v", dark.Text, dark.Muted)
	}
	if dark.Selection.BG != Hex("#1f4b7a") {
		t.Errorf("dark Selection = %+v", dark.Selection)
	}
	if dark.Background != Hex("#0d1117") {
		t.Errorf("dark Background = %v", dark.Background)
	}
	light := th.resolve(ColorSchemeLight)
	if light.Title.FG != Hex("#0066cc") || light.Text.FG != Hex("#1a1a2e") {
		t.Errorf("light theme = %+v", light)
	}
	if light.Background != Hex("#ffffff") {
		t.Errorf("light Background = %v", light.Background)
	}
}

func TestThemeCustomization(t *testing.T) {
	th := DefaultTheme()
	th.Accent = Style{FG: Hex("#00e5a0"), Bold: true}
	th.Background = Hex("#111111")
	th = th.resolve(ColorSchemeDark)
	if th.Accent.FG != Hex("#00e5a0") || !th.Accent.Bold {
		t.Errorf("custom Accent = %+v", th.Accent)
	}
	if th.Background != Hex("#111111") {
		t.Errorf("custom Background = %v", th.Background)
	}
	f := NewTestFrame(10, 1)
	f.SetTheme(th)
	if got := f.Theme().Accent.FG; got != Hex("#00e5a0") {
		t.Errorf("frame theme Accent = %v", got)
	}
}

func TestFrameSetThemeUpdatesBackground(t *testing.T) {
	f := NewTestFrame(4, 1)
	f.SetTheme(Theme{Background: Hex("#123456")})
	if got := f.Theme().Background; got != Hex("#123456") {
		t.Fatalf("theme Background = %v", got)
	}
	if got := f.Buffer().background; got != Hex("#123456") {
		t.Fatalf("buffer background = %v", got)
	}
}

func TestThemeSurfaceAndCodeSlots(t *testing.T) {
	th := DefaultTheme().resolve(ColorSchemeDark)
	if th.Surface != Hex("#161b22") || th.SurfaceAlt != Hex("#21262d") {
		t.Errorf("surfaces = %v %v", th.Surface, th.SurfaceAlt)
	}
	if th.BorderMuted.FG != Hex("#30363d") {
		t.Errorf("BorderMuted = %+v", th.BorderMuted)
	}
	if th.Code.BG != Hex("#21262d") || th.Code.FG != th.Text.FG {
		t.Errorf("Code = %+v", th.Code)
	}
	if th.InlineCode.FG != Hex("#d2c36c") {
		t.Errorf("InlineCode = %+v", th.InlineCode)
	}
	// A zero BorderMuted falls back to Border.
	custom := Theme{Border: Style{FG: Hex("#abcdef")}}
	if got := custom.borderMutedStyle(); got != custom.Border {
		t.Errorf("border fallback = %+v", got)
	}
}
