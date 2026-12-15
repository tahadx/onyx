package onyx

import "testing"

func TestDetectColorScheme(t *testing.T) {
	t.Setenv("COLORFGBG", "15;0")
	if got := detectColorScheme(); got != ColorSchemeDark {
		t.Errorf("dark = %v", got)
	}
	t.Setenv("COLORFGBG", "0;15")
	if got := detectColorScheme(); got != ColorSchemeLight {
		t.Errorf("light = %v", got)
	}
	t.Setenv("COLORFGBG", "")
	if got := detectColorScheme(); got != ColorSchemeDark {
		t.Errorf("default = %v", got)
	}
}
