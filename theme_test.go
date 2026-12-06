package designet_test

import (
	"image/color"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/stretchr/testify/assert"

	"github.com/nnutter/designet"
)

func allRoleColors(theme designet.Theme) []color.Color {
	return []color.Color{
		theme.Surface.Base,
		theme.Surface.Surface,
		theme.Surface.Overlay,
		theme.Text.Primary,
		theme.Text.Secondary,
		theme.Text.Muted,
		theme.Text.Inverse,
		theme.Accent.Primary,
		theme.Accent.Secondary,
		theme.Accent.Tertiary,
		theme.Border.Default,
		theme.Border.Focused,
		theme.Border.Subtle,
		theme.Status.Info,
		theme.Status.Success,
		theme.Status.Warning,
		theme.Status.Error,
	}
}

func TestDefaultThemeIsANSI(t *testing.T) {
	t.Parallel()

	assert.Equal(t, designet.ANSI(), designet.Default())
	assert.Equal(t, "ansi", designet.Default().Name)
}

func TestBuiltinThemesPopulateAllRoles(t *testing.T) {
	t.Parallel()

	type testCase struct {
		name  string
		dark  bool
		theme designet.Theme
	}

	cases := []testCase{
		{name: "ansi", dark: true, theme: designet.ANSI()},
		{name: "catppuccin-mocha", dark: true, theme: designet.CatppuccinMocha()},
		{name: "catppuccin-latte", dark: false, theme: designet.CatppuccinLatte()},
		{name: "tokyo-night", dark: true, theme: designet.TokyoNight()},
		{name: "nord", dark: true, theme: designet.Nord()},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tc.name, tc.theme.Name)
			assert.Equal(t, tc.dark, tc.theme.Dark)
			for _, c := range allRoleColors(tc.theme) {
				assert.NotNil(t, c)
			}
		})
	}
}

func TestThemeWithoutColorStripsAllColorRoles(t *testing.T) {
	t.Parallel()

	original := designet.CatppuccinMocha()
	stripped := original.WithoutColor()

	assert.Equal(t, original.Name, stripped.Name)
	assert.Equal(t, original.Dark, stripped.Dark)

	none := lipgloss.NoColor{}
	for _, c := range allRoleColors(stripped) {
		assert.Equal(t, none, c)
	}

	// Original theme value must remain intact.
	assert.NotEqual(t, none, original.Accent.Primary)
}
