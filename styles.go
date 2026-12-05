package designet

import (
	"image/color"

	"charm.land/lipgloss/v2"
	"charm.land/lipgloss/v2/list"
	"charm.land/lipgloss/v2/table"
)

// Styles holds pre-built Lip Gloss v2 style primitives derived from a [Theme].
type Styles struct {
	// Theme is the semantic theme from which these styles were built.
	Theme Theme

	// Headings and text.
	Title    lipgloss.Style
	Subtitle lipgloss.Style
	Heading  lipgloss.Style
	Body     lipgloss.Style
	Subtle   lipgloss.Style
	Muted    lipgloss.Style
	Code     lipgloss.Style

	// Filled badges and tags.
	BadgeInfo    lipgloss.Style
	BadgeSuccess lipgloss.Style
	BadgeWarning lipgloss.Style
	BadgeError   lipgloss.Style
	BadgeNeutral lipgloss.Style

	// Inline status text.
	Info    lipgloss.Style
	Success lipgloss.Style
	Warning lipgloss.Style
	Error   lipgloss.Style

	// Borders and containers.
	Box           lipgloss.Style
	BoxFocused    lipgloss.Style
	Border        lipgloss.Style
	BorderFocused lipgloss.Style
	Divider       lipgloss.Style

	// Structured components.
	Table TableStyles
	List  ListStyles
}

// TableStyles holds Lip Gloss v2 styles for tables and a constructor for a
// pre-styled [table.Table].
type TableStyles struct {
	Header      lipgloss.Style
	Cell        lipgloss.Style
	SelectedRow lipgloss.Style
	Border      lipgloss.Style
}

// NewTable returns a [table.Table] pre-configured with rounded borders and the
// themed header, cell, and border styles.
func (s TableStyles) NewTable(headers ...string) *table.Table {
	t := table.New().
		Border(lipgloss.RoundedBorder()).
		BorderStyle(s.Border).
		StyleFunc(func(row, _ int) lipgloss.Style {
			if row == table.HeaderRow {
				return s.Header
			}
			return s.Cell
		})
	if len(headers) > 0 {
		t.Headers(headers...)
	}
	return t
}

// ListStyles holds Lip Gloss v2 styles for lists and a constructor for a
// pre-styled [list.List].
type ListStyles struct {
	Item       lipgloss.Style
	Enumerator lipgloss.Style
	Indenter   lipgloss.Style
}

// NewList returns a [list.List] pre-configured with the themed item,
// enumerator, and indenter styles.
func (s ListStyles) NewList(items ...any) *list.List {
	return list.New(items...).
		ItemStyle(s.Item).
		EnumeratorStyle(s.Enumerator).
		IndenterStyle(s.Indenter)
}

// NewStyles constructs pre-built Lip Gloss v2 style primitives from theme.
func NewStyles(theme Theme) Styles {
	textPrimary := colorOrNone(theme.Text.Primary)
	textSecondary := colorOrNone(theme.Text.Secondary)
	textMuted := colorOrNone(theme.Text.Muted)
	textInverse := colorOrNone(theme.Text.Inverse)

	accentPrimary := colorOrNone(theme.Accent.Primary)
	accentSecondary := colorOrNone(theme.Accent.Secondary)

	surfaceElevated := colorOrNone(theme.Surface.Surface)
	surfaceOverlay := colorOrNone(theme.Surface.Overlay)

	borderDefault := colorOrNone(theme.Border.Default)
	borderFocused := colorOrNone(theme.Border.Focused)
	borderSubtle := colorOrNone(theme.Border.Subtle)

	statusInfo := colorOrNone(theme.Status.Info)
	statusSuccess := colorOrNone(theme.Status.Success)
	statusWarning := colorOrNone(theme.Status.Warning)
	statusError := colorOrNone(theme.Status.Error)

	badge := func(fg, bg color.Color) lipgloss.Style {
		return lipgloss.NewStyle().
			Bold(true).
			Foreground(fg).
			Background(bg).
			Padding(0, 1)
	}

	return Styles{
		Theme: theme,

		Title:    lipgloss.NewStyle().Bold(true).Foreground(accentPrimary),
		Subtitle: lipgloss.NewStyle().Bold(true).Foreground(accentSecondary),
		Heading:  lipgloss.NewStyle().Bold(true).Foreground(textPrimary),
		Body:     lipgloss.NewStyle().Foreground(textPrimary),
		Subtle:   lipgloss.NewStyle().Foreground(textSecondary),
		Muted:    lipgloss.NewStyle().Faint(true).Foreground(textMuted),
		Code: lipgloss.NewStyle().
			Foreground(accentSecondary).
			Background(surfaceElevated).
			Padding(0, 1),

		BadgeInfo:    badge(textInverse, statusInfo),
		BadgeSuccess: badge(textInverse, statusSuccess),
		BadgeWarning: badge(textInverse, statusWarning),
		BadgeError:   badge(textInverse, statusError),
		BadgeNeutral: badge(textPrimary, surfaceOverlay),

		Info:    lipgloss.NewStyle().Foreground(statusInfo),
		Success: lipgloss.NewStyle().Foreground(statusSuccess),
		Warning: lipgloss.NewStyle().Foreground(statusWarning),
		Error:   lipgloss.NewStyle().Foreground(statusError),

		Box: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(borderDefault).
			Foreground(textPrimary).
			Padding(0, 1),
		BoxFocused: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(borderFocused).
			Foreground(textPrimary).
			Padding(0, 1),
		Border:        lipgloss.NewStyle().Foreground(borderDefault),
		BorderFocused: lipgloss.NewStyle().Foreground(borderFocused),
		Divider:       lipgloss.NewStyle().Foreground(borderSubtle),

		Table: TableStyles{
			Header: lipgloss.NewStyle().
				Bold(true).
				Foreground(accentPrimary).
				Padding(0, 1),
			Cell: lipgloss.NewStyle().
				Foreground(textPrimary).
				Padding(0, 1),
			SelectedRow: lipgloss.NewStyle().
				Bold(true).
				Foreground(textPrimary).
				Background(surfaceOverlay).
				Padding(0, 1),
			Border: lipgloss.NewStyle().Foreground(borderSubtle),
		},
		List: ListStyles{
			Item:       lipgloss.NewStyle().Foreground(textPrimary),
			Enumerator: lipgloss.NewStyle().Foreground(accentPrimary).PaddingRight(1),
			Indenter:   lipgloss.NewStyle().Foreground(borderSubtle),
		},
	}
}

func colorOrNone(c color.Color) color.Color {
	if c == nil {
		return lipgloss.NoColor{}
	}
	return c
}
