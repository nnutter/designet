// Package designetlog adapts a [designet.Theme] to [log.Styles] for structured
// loggers built with charm.land/log/v2.
//
// The package name avoids colliding with the log import in caller packages.
package designetlog

import (
	"image/color"
	"strings"

	"charm.land/lipgloss/v2"
	"charm.land/log/v2"

	"github.com/nnutter/designet"
)

// Styles builds a [*log.Styles] from the semantic roles of theme.
func Styles(theme designet.Theme) *log.Styles {
	levelStyle := func(level log.Level, fg color.Color) lipgloss.Style {
		return lipgloss.NewStyle().
			SetString(strings.ToUpper(level.String())).
			Bold(true).
			Width(5).
			Foreground(colorOrNone(fg))
	}

	return &log.Styles{
		Timestamp: lipgloss.NewStyle().Foreground(colorOrNone(theme.Text.Muted)),
		Caller:    lipgloss.NewStyle().Faint(true).Foreground(colorOrNone(theme.Text.Muted)),
		Prefix:    lipgloss.NewStyle().Bold(true).Foreground(colorOrNone(theme.Accent.Primary)),
		Message:   lipgloss.NewStyle().Foreground(colorOrNone(theme.Text.Primary)),
		Key:       lipgloss.NewStyle().Foreground(colorOrNone(theme.Text.Secondary)),
		Value:     lipgloss.NewStyle().Foreground(colorOrNone(theme.Text.Primary)),
		Separator: lipgloss.NewStyle().Faint(true).Foreground(colorOrNone(theme.Border.Subtle)),
		Levels: map[log.Level]lipgloss.Style{
			log.DebugLevel: levelStyle(log.DebugLevel, theme.Accent.Tertiary),
			log.InfoLevel:  levelStyle(log.InfoLevel, theme.Status.Info),
			log.WarnLevel:  levelStyle(log.WarnLevel, theme.Status.Warning),
			log.ErrorLevel: levelStyle(log.ErrorLevel, theme.Status.Error),
			log.FatalLevel: levelStyle(log.FatalLevel, theme.Text.Inverse).
				Background(colorOrNone(theme.Status.Error)),
		},
		Keys:   map[string]lipgloss.Style{},
		Values: map[string]lipgloss.Style{},
	}
}

func colorOrNone(c color.Color) color.Color {
	if c == nil {
		return lipgloss.NoColor{}
	}
	return c
}
