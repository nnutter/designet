package designetfang_test

import (
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/stretchr/testify/assert"

	"github.com/nnutter/designet"
	"github.com/nnutter/designet/designetfang"
)

func TestColorSchemeMapsThemeRoles(t *testing.T) {
	t.Parallel()

	theme := designet.CatppuccinMocha()
	cs := designetfang.ColorScheme(theme)

	assert.Equal(t, theme.Text.Primary, cs.Base)
	assert.Equal(t, theme.Accent.Primary, cs.Title)
	assert.Equal(t, theme.Text.Secondary, cs.Description)
	assert.Equal(t, theme.Surface.Surface, cs.Codeblock)
	assert.Equal(t, theme.Accent.Secondary, cs.Command)
	assert.Equal(t, theme.Accent.Tertiary, cs.Flag)
	assert.Equal(t, theme.Status.Success, cs.QuotedString)
	assert.Equal(t, theme.Text.Inverse, cs.ErrorHeader[0])
	assert.Equal(t, theme.Status.Error, cs.ErrorHeader[1])
	assert.Equal(t, theme.Status.Error, cs.ErrorDetails)
}

func TestColorSchemeFuncSwapsWithTheme(t *testing.T) {
	t.Parallel()

	mochaFn := designetfang.ColorSchemeFunc(designet.CatppuccinMocha())
	nordFn := designetfang.ColorSchemeFunc(designet.Nord())

	ld := lipgloss.LightDark(true)
	assert.NotEqual(t, mochaFn(ld), nordFn(ld))
}

func TestColorSchemeWithoutColorUsesNoColor(t *testing.T) {
	t.Parallel()

	cs := designetfang.ColorScheme(designet.TokyoNight().WithoutColor())
	none := lipgloss.NoColor{}

	assert.Equal(t, none, cs.Title)
	assert.Equal(t, none, cs.Command)
	assert.Equal(t, none, cs.ErrorHeader[0])
	assert.Equal(t, none, cs.ErrorHeader[1])
	assert.Equal(t, none, cs.ErrorDetails)
}
