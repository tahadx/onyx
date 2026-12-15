package onyx

import (
	"os"
	"strconv"
	"strings"
)

// ColorScheme describes whether the terminal background is dark or light.
type ColorScheme uint8

const (
	// ColorSchemeDark is a dark background.
	ColorSchemeDark ColorScheme = iota
	// ColorSchemeLight is a bright background.
	ColorSchemeLight
)

func detectColorScheme() ColorScheme {
	v := os.Getenv("COLORFGBG")
	if v == "" {
		return ColorSchemeDark
	}
	parts := strings.Split(v, ";")
	if len(parts) < 2 {
		return ColorSchemeDark
	}
	bg, err := strconv.Atoi(parts[len(parts)-1])
	if err != nil {
		return ColorSchemeDark
	}
	if bg > 7 {
		return ColorSchemeLight
	}
	return ColorSchemeDark
}
