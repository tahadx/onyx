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
	semanticText       = LightDark(Hex("#1a1a2e"), Hex("#e0e0e0"))
)

// Theme is the frame's set of semantic styles. Widgets use these when their
// own Style is zero. Customize by assigning fields on DefaultTheme.
type Theme struct {
	Title      Style
	Text       Style
	Muted      Style
	Accent     Style
	Success    Style
	Warning    Style
	Danger     Style
	Border     Style
	Selection  Style
	Background Color
}

// DefaultTheme returns onyx's built-in theme. Its colors are adaptive: they
// resolve for light and dark terminals automatically.
func DefaultTheme() Theme {
	title := Style{FG: semanticPrimary, Bold: true}
	return Theme{
		Title:      title,
		Text:       Style{FG: semanticText},
		Muted:      Style{FG: semanticMuted},
		Accent:     Style{FG: semanticPrimary},
		Success:    Style{FG: semanticSuccess},
		Warning:    Style{FG: semanticWarning},
		Danger:     Style{FG: semanticError},
		Border:     Style{FG: semanticBorder},
		Selection:  Style{BG: semanticSelection},
		Background: semanticBackground,
	}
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
	t.Selection = t.Selection.resolve(dark)
	t.Background = t.Background.resolve(dark)
	return t
}
