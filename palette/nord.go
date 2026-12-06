package palette

import (
	"image/color"

	"charm.land/lipgloss/v2"
)

// NordPalette holds the 16 named colors of the Nord palette across its
// Polar Night, Snow Storm, Frost, and Aurora groups.
type NordPalette struct {
	// Polar Night
	Nord0 color.Color
	Nord1 color.Color
	Nord2 color.Color
	Nord3 color.Color

	// Snow Storm
	Nord4 color.Color
	Nord5 color.Color
	Nord6 color.Color

	// Frost
	Nord7  color.Color
	Nord8  color.Color
	Nord9  color.Color
	Nord10 color.Color

	// Aurora
	Nord11 color.Color
	Nord12 color.Color
	Nord13 color.Color
	Nord14 color.Color
	Nord15 color.Color
}

// Nord is the arctic-inspired Nord color palette.
var Nord = NordPalette{
	Nord0: lipgloss.Color("#2e3440"),
	Nord1: lipgloss.Color("#3b4252"),
	Nord2: lipgloss.Color("#434c5e"),
	Nord3: lipgloss.Color("#4c566a"),

	Nord4: lipgloss.Color("#d8dee9"),
	Nord5: lipgloss.Color("#e5e9f0"),
	Nord6: lipgloss.Color("#eceff4"),

	Nord7:  lipgloss.Color("#8fbcbb"),
	Nord8:  lipgloss.Color("#88c0d0"),
	Nord9:  lipgloss.Color("#81a1c1"),
	Nord10: lipgloss.Color("#5e81ac"),

	Nord11: lipgloss.Color("#bf616a"),
	Nord12: lipgloss.Color("#d08770"),
	Nord13: lipgloss.Color("#ebcb8b"),
	Nord14: lipgloss.Color("#a3be8c"),
	Nord15: lipgloss.Color("#b48ead"),
}
