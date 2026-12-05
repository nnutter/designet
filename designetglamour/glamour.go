// Package designetglamour adapts a [designet.Theme] to Glamour v2
// ([ansi.StyleConfig]) and Glow-compatible JSON styles for Markdown rendering.
//
// The package name avoids colliding with the glamour import in caller packages.
package designetglamour

import (
	"encoding/json"
	"fmt"
	"image/color"
	"strconv"

	"charm.land/glamour/v2/ansi"
	"charm.land/lipgloss/v2"
	xansi "github.com/charmbracelet/x/ansi"

	"github.com/nnutter/designet"
)

// StyleConfig maps the semantic roles of theme onto a Glamour v2
// [ansi.StyleConfig] suitable for [glamour.WithStyles].
func StyleConfig(theme designet.Theme) ansi.StyleConfig {
	textPrimary := colorString(theme.Text.Primary)
	textSecondary := colorString(theme.Text.Secondary)
	textMuted := colorString(theme.Text.Muted)

	accentPrimary := colorString(theme.Accent.Primary)
	accentSecondary := colorString(theme.Accent.Secondary)
	accentTertiary := colorString(theme.Accent.Tertiary)

	surfaceElevated := colorString(theme.Surface.Surface)
	borderSubtle := colorString(theme.Border.Subtle)

	statusInfo := colorString(theme.Status.Info)
	statusSuccess := colorString(theme.Status.Success)
	statusWarning := colorString(theme.Status.Warning)
	statusError := colorString(theme.Status.Error)

	return ansi.StyleConfig{
		Document: ansi.StyleBlock{
			StylePrimitive: ansi.StylePrimitive{
				BlockPrefix: "\n",
				BlockSuffix: "\n",
				Color:       textPrimary,
			},
			Margin: new(uint(2)),
		},
		BlockQuote: ansi.StyleBlock{
			StylePrimitive: ansi.StylePrimitive{
				Color:  textSecondary,
				Italic: new(true),
			},
			Indent:      new(uint(1)),
			IndentToken: new("│ "),
		},
		List: ansi.StyleList{
			LevelIndent: 2,
		},
		Heading: ansi.StyleBlock{
			StylePrimitive: ansi.StylePrimitive{
				BlockSuffix: "\n",
				Color:       accentPrimary,
				Bold:        new(true),
			},
		},
		H1: ansi.StyleBlock{
			StylePrimitive: ansi.StylePrimitive{
				Prefix: "# ",
				Color:  accentPrimary,
				Bold:   new(true),
			},
		},
		H2: ansi.StyleBlock{
			StylePrimitive: ansi.StylePrimitive{
				Prefix: "## ",
				Color:  accentSecondary,
				Bold:   new(true),
			},
		},
		H3: ansi.StyleBlock{
			StylePrimitive: ansi.StylePrimitive{
				Prefix: "### ",
				Color:  accentSecondary,
				Bold:   new(true),
			},
		},
		H4: ansi.StyleBlock{
			StylePrimitive: ansi.StylePrimitive{
				Prefix: "#### ",
				Color:  accentTertiary,
				Bold:   new(true),
			},
		},
		H5: ansi.StyleBlock{
			StylePrimitive: ansi.StylePrimitive{
				Prefix: "##### ",
				Color:  textSecondary,
				Bold:   new(true),
			},
		},
		H6: ansi.StyleBlock{
			StylePrimitive: ansi.StylePrimitive{
				Prefix: "###### ",
				Color:  textMuted,
				Bold:   new(true),
			},
		},
		Strikethrough: ansi.StylePrimitive{
			CrossedOut: new(true),
		},
		Emph: ansi.StylePrimitive{
			Italic: new(true),
		},
		Strong: ansi.StylePrimitive{
			Bold: new(true),
		},
		HorizontalRule: ansi.StylePrimitive{
			Color:  borderSubtle,
			Format: "\n--------\n",
		},
		Item: ansi.StylePrimitive{
			BlockPrefix: "• ",
		},
		Enumeration: ansi.StylePrimitive{
			BlockPrefix: ". ",
			Color:       accentPrimary,
		},
		Task: ansi.StyleTask{
			Ticked:   "[✓] ",
			Unticked: "[ ] ",
		},
		Link: ansi.StylePrimitive{
			Color:     accentSecondary,
			Underline: new(true),
		},
		LinkText: ansi.StylePrimitive{
			Color: accentPrimary,
			Bold:  new(true),
		},
		Image: ansi.StylePrimitive{
			Color:     accentSecondary,
			Underline: new(true),
		},
		ImageText: ansi.StylePrimitive{
			Color:  accentTertiary,
			Format: "Image: {{.text}} →",
		},
		Code: ansi.StyleBlock{
			StylePrimitive: ansi.StylePrimitive{
				Prefix:          " ",
				Suffix:          " ",
				Color:           accentSecondary,
				BackgroundColor: surfaceElevated,
			},
		},
		CodeBlock: ansi.StyleCodeBlock{
			StyleBlock: ansi.StyleBlock{
				StylePrimitive: ansi.StylePrimitive{
					Color: textPrimary,
				},
				Margin: new(uint(2)),
			},
			Chroma: &ansi.Chroma{
				Text:                ansi.StylePrimitive{Color: textPrimary},
				Error:               ansi.StylePrimitive{Color: statusError},
				Comment:             ansi.StylePrimitive{Color: textMuted},
				CommentPreproc:      ansi.StylePrimitive{Color: accentTertiary},
				Keyword:             ansi.StylePrimitive{Color: accentPrimary},
				KeywordReserved:     ansi.StylePrimitive{Color: accentPrimary},
				KeywordNamespace:    ansi.StylePrimitive{Color: accentPrimary},
				KeywordType:         ansi.StylePrimitive{Color: statusInfo},
				Operator:            ansi.StylePrimitive{Color: accentTertiary},
				Punctuation:         ansi.StylePrimitive{Color: textSecondary},
				Name:                ansi.StylePrimitive{Color: textPrimary},
				NameBuiltin:         ansi.StylePrimitive{Color: accentSecondary},
				NameTag:             ansi.StylePrimitive{Color: accentPrimary},
				NameAttribute:       ansi.StylePrimitive{Color: statusWarning},
				NameClass:           ansi.StylePrimitive{Color: statusInfo},
				NameConstant:        ansi.StylePrimitive{Color: statusWarning},
				NameDecorator:       ansi.StylePrimitive{Color: accentTertiary},
				NameException:       ansi.StylePrimitive{Color: statusError},
				NameFunction:        ansi.StylePrimitive{Color: accentSecondary},
				NameOther:           ansi.StylePrimitive{Color: textPrimary},
				Literal:             ansi.StylePrimitive{Color: statusWarning},
				LiteralNumber:       ansi.StylePrimitive{Color: statusWarning},
				LiteralDate:         ansi.StylePrimitive{Color: statusWarning},
				LiteralString:       ansi.StylePrimitive{Color: statusSuccess},
				LiteralStringEscape: ansi.StylePrimitive{Color: accentTertiary},
				GenericDeleted:      ansi.StylePrimitive{Color: statusError},
				GenericEmph:         ansi.StylePrimitive{Italic: new(true)},
				GenericInserted:     ansi.StylePrimitive{Color: statusSuccess},
				GenericStrong:       ansi.StylePrimitive{Bold: new(true)},
				GenericSubheading:   ansi.StylePrimitive{Color: accentSecondary},
				Background:          ansi.StylePrimitive{BackgroundColor: surfaceElevated},
			},
		},
		Table: ansi.StyleTable{
			CenterSeparator: new("┼"),
			ColumnSeparator: new("│"),
			RowSeparator:    new("─"),
		},
		DefinitionTerm: ansi.StylePrimitive{
			Bold:  new(true),
			Color: accentPrimary,
		},
		DefinitionDescription: ansi.StylePrimitive{
			BlockPrefix: "\n🠶 ",
		},
	}
}

// StyleJSON marshals [StyleConfig](theme) as indented JSON compatible with
// [glamour.WithStylesFromJSONBytes] and the Glow CLI (--style / GLAMOUR_STYLE).
func StyleJSON(theme designet.Theme) ([]byte, error) {
	data, err := json.MarshalIndent(StyleConfig(theme), "", "  ")
	if err != nil {
		return nil, fmt.Errorf("marshal glamour style config: %w", err)
	}
	return data, nil
}

func colorString(c color.Color) *string {
	if c == nil {
		return nil
	}
	switch v := c.(type) {
	case lipgloss.NoColor:
		return nil
	case xansi.BasicColor:
		return new(strconv.Itoa(int(v)))
	case lipgloss.ANSIColor:
		return new(strconv.Itoa(int(v)))
	default:
		r, g, b, _ := c.RGBA()
		return new(fmt.Sprintf("#%02x%02x%02x", r>>8, g>>8, b>>8))
	}
}
