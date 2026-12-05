package palette

import (
	"image/color"

	"charm.land/lipgloss/v2"
)

// TokyoNightPalette holds the named colors of the Tokyo Night palette.
type TokyoNightPalette struct {
	Bg            color.Color
	BgDark        color.Color
	BgHighlight   color.Color
	TerminalBlack color.Color

	Fg       color.Color
	FgDark   color.Color
	FgGutter color.Color
	Dark3    color.Color
	Comment  color.Color

	Blue    color.Color
	Blue0   color.Color
	Blue1   color.Color
	Cyan    color.Color
	Magenta color.Color
	Purple  color.Color
	Orange  color.Color
	Yellow  color.Color
	Green   color.Color
	Green1  color.Color
	Teal    color.Color
	Red     color.Color
	Red1    color.Color
}

// TokyoNight is the dark Tokyo Night color palette.
var TokyoNight = TokyoNightPalette{
	Bg:            lipgloss.Color("#1a1b26"),
	BgDark:        lipgloss.Color("#16161e"),
	BgHighlight:   lipgloss.Color("#292e42"),
	TerminalBlack: lipgloss.Color("#414868"),

	Fg:       lipgloss.Color("#c0caf5"),
	FgDark:   lipgloss.Color("#a9b1d6"),
	FgGutter: lipgloss.Color("#3b4261"),
	Dark3:    lipgloss.Color("#545c7e"),
	Comment:  lipgloss.Color("#565f89"),

	Blue:    lipgloss.Color("#7aa2f7"),
	Blue0:   lipgloss.Color("#3d59a1"),
	Blue1:   lipgloss.Color("#2ac3de"),
	Cyan:    lipgloss.Color("#7dcfff"),
	Magenta: lipgloss.Color("#bb9af7"),
	Purple:  lipgloss.Color("#9d7cd8"),
	Orange:  lipgloss.Color("#ff9e64"),
	Yellow:  lipgloss.Color("#e0af68"),
	Green:   lipgloss.Color("#9ece6a"),
	Green1:  lipgloss.Color("#73daca"),
	Teal:    lipgloss.Color("#1abc9c"),
	Red:     lipgloss.Color("#f7768e"),
	Red1:    lipgloss.Color("#db4b4b"),
}
