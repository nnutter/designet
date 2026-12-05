// Package designetfang adapts a [designet.Theme] to a [fang.ColorScheme] for
// CLIs built with charm.land/fang/v2.
//
// The package name avoids colliding with the fang import in caller packages.
package designetfang

import (
	"image/color"

	"charm.land/fang/v2"
	"charm.land/lipgloss/v2"

	"github.com/nnutter/designet"
)

// ColorScheme maps the semantic roles of theme onto a [fang.ColorScheme].
func ColorScheme(theme designet.Theme) fang.ColorScheme {
	return fang.ColorScheme{
		Base:           colorOrNone(theme.Text.Primary),
		Title:          colorOrNone(theme.Accent.Primary),
		Description:    colorOrNone(theme.Text.Secondary),
		Codeblock:      colorOrNone(theme.Surface.Surface),
		Program:        colorOrNone(theme.Accent.Primary),
		DimmedArgument: colorOrNone(theme.Text.Muted),
		Comment:        colorOrNone(theme.Text.Muted),
		Flag:           colorOrNone(theme.Accent.Tertiary),
		FlagDefault:    colorOrNone(theme.Text.Muted),
		Command:        colorOrNone(theme.Accent.Secondary),
		QuotedString:   colorOrNone(theme.Status.Success),
		Argument:       colorOrNone(theme.Text.Primary),
		Help:           colorOrNone(theme.Text.Secondary),
		Dash:           colorOrNone(theme.Border.Subtle),
		ErrorHeader: [2]color.Color{
			colorOrNone(theme.Text.Inverse),
			colorOrNone(theme.Status.Error),
		},
		ErrorDetails: colorOrNone(theme.Status.Error),
	}
}

// ColorSchemeFunc wraps [ColorScheme] as a [fang.ColorSchemeFunc] suitable for
// passing directly to [fang.WithColorSchemeFunc].
func ColorSchemeFunc(theme designet.Theme) fang.ColorSchemeFunc {
	cs := ColorScheme(theme)
	return func(lipgloss.LightDarkFunc) fang.ColorScheme {
		return cs
	}
}

func colorOrNone(c color.Color) color.Color {
	if c == nil {
		return lipgloss.NoColor{}
	}
	return c
}
