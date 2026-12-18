package onyx

var (
	semanticPrimary    = LightDark(Hex("#0066cc"), Hex("#58a6ff"))
	semanticError      = LightDark(Hex("#cc0000"), Hex("#ff6b6b"))
	semanticSuccess    = LightDark(Hex("#007700"), Hex("#3fb950"))
	semanticWarning    = LightDark(Hex("#9a6700"), Hex("#d29922"))
	semanticMuted      = LightDark(Hex("#5f6672"), Hex("#8b949e"))
	semanticBorder     = LightDark(Hex("#7a9bb8"), Hex("#4a6b85"))
	semanticSelection  = LightDark(Hex("#cce5ff"), Hex("#1f4b7a"))
	semanticBackground = LightDark(Hex("#ffffff"), Hex("#0d1117"))
	semanticSurface    = LightDark(Hex("#f6f8fa"), Hex("#161b22"))
	semanticSurfaceAlt = LightDark(Hex("#eaeef2"), Hex("#21262d"))
	semanticBorderSoft = LightDark(Hex("#d0d7de"), Hex("#30363d"))
	semanticText       = LightDark(Hex("#1a1a2e"), Hex("#e0e0e0"))
	semanticInline     = LightDark(Hex("#8a6a1a"), Hex("#d2c36c"))
)

// Theme is the frame's set of semantic styles. Widgets use these when their
// own Style is zero. Customize by assigning fields on DefaultTheme.
//
// Background is the page background. Surface and SurfaceAlt are opaque panel
// colors for cards, dialogs and subtle fills; a zero Surface keeps panels
// transparent. BorderMuted is a quieter border/divider when a zero slot falls
// back to Border. Code styles fenced code blocks and InlineCode styles inline
// code (zero InlineCode falls back to Code).
type Theme struct {
	Title       Style
	Text        Style
	Muted       Style
	Accent      Style
	Success     Style
	Warning     Style
	Danger      Style
	Border      Style
	BorderMuted Style
	Selection   Style
	Code        Style
	InlineCode  Style
	Background  Color
	Surface     Color
	SurfaceAlt  Color
}

// DefaultTheme returns onyx's built-in theme. Its colors are adaptive: they
// resolve for light and dark terminals automatically.
func DefaultTheme() Theme {
	title := Style{FG: semanticPrimary, Bold: true}
	return Theme{
		Title:       title,
		Text:        Style{FG: semanticText},
		Muted:       Style{FG: semanticMuted},
		Accent:      Style{FG: semanticPrimary},
		Success:     Style{FG: semanticSuccess},
		Warning:     Style{FG: semanticWarning},
		Danger:      Style{FG: semanticError},
		Border:      Style{FG: semanticBorder},
		BorderMuted: Style{FG: semanticBorderSoft},
		Selection:   Style{BG: semanticSelection},
		Code:        Style{FG: semanticText, BG: semanticSurfaceAlt},
		InlineCode:  Style{FG: semanticInline},
		Background:  semanticBackground,
		Surface:     semanticSurface,
		SurfaceAlt:  semanticSurfaceAlt,
	}
}

// borderMutedStyle returns BorderMuted when configured, falling back to Border.
func (t Theme) borderMutedStyle() Style {
	if t.BorderMuted.isZero() {
		return t.Border
	}
	return t.BorderMuted
}

func (t Theme) resolve(scheme ColorScheme) Theme {
	dark := scheme == ColorSchemeDark
	t.Title = t.Title.resolve(dark)
	t.Text = t.Text.resolve(dark)
	t.Muted = t.Muted.resolve(dark)
	t.Accent = t.Accent.resolve(dark)
	t.Success = t.Success.resolve(dark)
	t.Warning = t.Warning.resolve(dark)
	t.Danger = t.Danger.resolve(dark)
	t.Border = t.Border.resolve(dark)
	t.BorderMuted = t.BorderMuted.resolve(dark)
	t.Selection = t.Selection.resolve(dark)
	t.Code = t.Code.resolve(dark)
	t.InlineCode = t.InlineCode.resolve(dark)
	t.Background = t.Background.resolve(dark)
	t.Surface = t.Surface.resolve(dark)
	t.SurfaceAlt = t.SurfaceAlt.resolve(dark)
	return t
}
