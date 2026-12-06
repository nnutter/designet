package designet_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/nnutter/designet"
)

func TestStylesSwapWithTheme(t *testing.T) {
	t.Parallel()

	mocha := designet.CatppuccinMocha().Styles()
	nord := designet.Nord().Styles()

	assert.NotEqual(t, mocha.Title.Render("Designet"), nord.Title.Render("Designet"))
	assert.NotEqual(t, mocha.BadgeError.Render("ERR"), nord.BadgeError.Render("ERR"))
	assert.NotEqual(t, mocha.Box.Render("panel"), nord.Box.Render("panel"))
}

func TestStylesWithoutColorPreservesStructureWithoutColorEscapes(t *testing.T) {
	t.Parallel()

	noColor := designet.CatppuccinMocha().WithoutColor().Styles()

	// Title stays bold ("\x1b[1m") without foreground RGB/ANSI color codes.
	renderedTitle := noColor.Title.Render("Heading")
	assert.Contains(t, renderedTitle, "Heading")
	assert.NotContains(t, renderedTitle, "38;")
	assert.NotContains(t, renderedTitle, "48;")

	// Box keeps rounded border glyphs without color codes.
	renderedBox := noColor.Box.Render("content")
	assert.Contains(t, renderedBox, "╭")
	assert.Contains(t, renderedBox, "content")
	assert.NotContains(t, renderedBox, "38;")
}

func TestTableAndListHelpersRenderThemedContent(t *testing.T) {
	t.Parallel()

	styles := designet.TokyoNight().Styles()

	tbl := styles.Table.NewTable("Theme", "Mode").
		Row("tokyo-night", "dark").
		Row("catppuccin-latte", "light")
	tblOut := tbl.Render()
	assert.Contains(t, tblOut, "Theme")
	assert.Contains(t, tblOut, "tokyo-night")
	assert.Contains(t, tblOut, "╭")

	lst := styles.List.NewList("palettes", "themes", "styles")
	lstOut := lst.String()
	assert.Contains(t, lstOut, "palettes")
	assert.Contains(t, lstOut, "themes")
	assert.Contains(t, lstOut, "styles")
}
