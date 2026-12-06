// Package palette defines curated raw color palettes using standard
// [image/color.Color] values compatible with Lip Gloss v2.
//
// Palettes contain raw named colors without semantic role bindings. Themes in
// the parent designet package map palette colors onto semantic roles.
package palette

import (
	"image/color"

	"charm.land/lipgloss/v2"
)

// ANSIPalette holds the standard 16 ANSI 4-bit terminal colors.
type ANSIPalette struct {
	Black   color.Color
	Red     color.Color
	Green   color.Color
	Yellow  color.Color
	Blue    color.Color
	Magenta color.Color
	Cyan    color.Color
	White   color.Color

	BrightBlack   color.Color
	BrightRed     color.Color
	BrightGreen   color.Color
	BrightYellow  color.Color
	BrightBlue    color.Color
	BrightMagenta color.Color
	BrightCyan    color.Color
	BrightWhite   color.Color
}

// ANSI is the standard 16-color ANSI palette that adapts to the user's
// terminal color scheme.
var ANSI = ANSIPalette{
	Black:   lipgloss.Black,
	Red:     lipgloss.Red,
	Green:   lipgloss.Green,
	Yellow:  lipgloss.Yellow,
	Blue:    lipgloss.Blue,
	Magenta: lipgloss.Magenta,
	Cyan:    lipgloss.Cyan,
	White:   lipgloss.White,

	BrightBlack:   lipgloss.BrightBlack,
	BrightRed:     lipgloss.BrightRed,
	BrightGreen:   lipgloss.BrightGreen,
	BrightYellow:  lipgloss.BrightYellow,
	BrightBlue:    lipgloss.BrightBlue,
	BrightMagenta: lipgloss.BrightMagenta,
	BrightCyan:    lipgloss.BrightCyan,
	BrightWhite:   lipgloss.BrightWhite,
}
