package designet

import (
	"image/color"

	"charm.land/lipgloss/v2"
)

// Theme binds palette colors to semantic UI roles.
//
// Theme is an immutable value type that callers pass explicitly to style
// constructors and adapters.
type Theme struct {
	// Name is the canonical identifier for the theme (for example "ansi" or
	// "catppuccin-mocha").
	Name string

	// Dark reports whether the theme is designed for a dark terminal
	// background.
	Dark bool

	Surface SurfaceRoles
	Text    TextRoles
	Accent  AccentRoles
	Border  BorderRoles
	Status  StatusRoles
}

// Styles builds the pre-configured Lip Gloss v2 style primitives for t.
func (t Theme) Styles() Styles {
	return NewStyles(t)
}

// WithoutColor returns a copy of t with every semantic color role replaced by
// lipgloss.NoColor{}, preserving Name and Dark metadata.
//
// Styles built from the returned theme keep structural attributes such as
// bold, faint, borders, and padding while emitting no color escape sequences.
func (t Theme) WithoutColor() Theme {
	none := lipgloss.NoColor{}
	return Theme{
		Name: t.Name,
		Dark: t.Dark,
		Surface: SurfaceRoles{
			Base:    none,
			Surface: none,
			Overlay: none,
		},
		Text: TextRoles{
			Primary:   none,
			Secondary: none,
			Muted:     none,
			Inverse:   none,
		},
		Accent: AccentRoles{
			Primary:   none,
			Secondary: none,
			Tertiary:  none,
		},
		Border: BorderRoles{
			Default: none,
			Focused: none,
			Subtle:  none,
		},
		Status: StatusRoles{
			Info:    none,
			Success: none,
			Warning: none,
			Error:   none,
		},
	}
}

// SurfaceRoles defines background colors for containers and highlights.
type SurfaceRoles struct {
	// Base is the primary canvas background. It is lipgloss.NoColor{} for
	// terminal-native themes such as ANSI.
	Base color.Color

	// Surface is an elevated container, panel, or codeblock background.
	Surface color.Color

	// Overlay is a highlighted surface such as a selected table row.
	Overlay color.Color
}

// TextRoles defines foreground colors for typography.
type TextRoles struct {
	// Primary is the main body text color.
	Primary color.Color

	// Secondary is subdued text used for descriptions and subtitles.
	Secondary color.Color

	// Muted is low-emphasis text used for comments, timestamps, and hints.
	Muted color.Color

	// Inverse is high-contrast text placed on filled accent or status badges.
	Inverse color.Color
}

// AccentRoles defines brand and interactive emphasis colors.
type AccentRoles struct {
	// Primary is the main accent used for titles and focused controls.
	Primary color.Color

	// Secondary is a supporting accent used for subtitles, commands, and links.
	Secondary color.Color

	// Tertiary is an auxiliary accent used for flags and tags.
	Tertiary color.Color
}

// BorderRoles defines colors for structural borders and dividers.
type BorderRoles struct {
	// Default is the color for inactive or structural borders.
	Default color.Color

	// Focused is the color for active or focused borders.
	Focused color.Color

	// Subtle is the color for dividers and inner table separators.
	Subtle color.Color
}

// StatusRoles defines semantic colors for feedback and severity levels.
type StatusRoles struct {
	Info    color.Color
	Success color.Color
	Warning color.Color
	Error   color.Color
}

// Default returns the default theme (ANSI).
func Default() Theme {
	return ANSI()
}
