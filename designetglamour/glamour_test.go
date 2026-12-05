package designetglamour_test

import (
	"testing"

	"charm.land/glamour/v2"
	xansi "github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nnutter/designet"
	"github.com/nnutter/designet/designetglamour"
)

func TestStyleConfigFormatsHexAndANSIColors(t *testing.T) {
	t.Parallel()

	mocha := designetglamour.StyleConfig(designet.CatppuccinMocha())
	require.NotNil(t, mocha.H1.Color)
	assert.Equal(t, "#cba6f7", *mocha.H1.Color)
	require.NotNil(t, mocha.CodeBlock.Chroma)
	require.NotNil(t, mocha.CodeBlock.Chroma.LiteralString.Color)
	assert.Equal(t, "#a6e3a1", *mocha.CodeBlock.Chroma.LiteralString.Color)

	ansiCfg := designetglamour.StyleConfig(designet.ANSI())
	assert.Nil(t, ansiCfg.Document.Color)
	require.NotNil(t, ansiCfg.H1.Color)
	assert.Equal(t, "4", *ansiCfg.H1.Color)
}

func TestStyleConfigRendersMarkdownAndSwapsWithTheme(t *testing.T) {
	t.Parallel()

	const md = "# Designet\n\nRender `code` and **bold** text.\n"

	mochaRenderer, err := glamour.NewTermRenderer(
		glamour.WithStyles(designetglamour.StyleConfig(designet.CatppuccinMocha())),
	)
	require.NoError(t, err)
	mochaOut, err := mochaRenderer.Render(md)
	require.NoError(t, err)

	nordRenderer, err := glamour.NewTermRenderer(
		glamour.WithStyles(designetglamour.StyleConfig(designet.Nord())),
	)
	require.NoError(t, err)
	nordOut, err := nordRenderer.Render(md)
	require.NoError(t, err)

	assert.Contains(t, mochaOut, "Designet")
	assert.Contains(t, nordOut, "Designet")
	assert.NotEqual(t, mochaOut, nordOut)
}

func TestStyleJSONLoadsIntoGlamour(t *testing.T) {
	t.Parallel()

	raw, err := designetglamour.StyleJSON(designet.TokyoNight())
	require.NoError(t, err)

	renderer, err := glamour.NewTermRenderer(glamour.WithStylesFromJSONBytes(raw))
	require.NoError(t, err)

	out, err := renderer.Render("## Hello\n\n- item one\n")
	require.NoError(t, err)
	plain := xansi.Strip(out)
	assert.Contains(t, plain, "Hello")
	assert.Contains(t, plain, "item one")
}

func TestStyleConfigWithoutColorStripsAllColors(t *testing.T) {
	t.Parallel()

	cfg := designetglamour.StyleConfig(designet.CatppuccinMocha().WithoutColor())
	assert.Nil(t, cfg.Document.Color)
	assert.Nil(t, cfg.H1.Color)
	assert.Nil(t, cfg.Code.Color)
	assert.Nil(t, cfg.Code.BackgroundColor)
	require.NotNil(t, cfg.CodeBlock.Chroma)
	assert.Nil(t, cfg.CodeBlock.Chroma.Keyword.Color)
	assert.Nil(t, cfg.CodeBlock.Chroma.Background.BackgroundColor)

	renderer, err := glamour.NewTermRenderer(glamour.WithStyles(cfg))
	require.NoError(t, err)
	out, err := renderer.Render("# Plain\n\nBody text.\n")
	require.NoError(t, err)
	assert.Contains(t, out, "Plain")
	assert.NotContains(t, out, "38;")
	assert.NotContains(t, out, "48;")
}
