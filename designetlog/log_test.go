package designetlog_test

import (
	"bytes"
	"testing"

	"charm.land/log/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nnutter/designet"
	"github.com/nnutter/designet/designetlog"
)

func TestStylesPopulateAllLevelsAndRenderWithLogger(t *testing.T) {
	t.Parallel()

	styles := designetlog.Styles(designet.CatppuccinMocha())
	require.NotNil(t, styles)

	for _, level := range []log.Level{
		log.DebugLevel,
		log.InfoLevel,
		log.WarnLevel,
		log.ErrorLevel,
		log.FatalLevel,
	} {
		_, ok := styles.Levels[level]
		assert.True(t, ok, "missing style for level %s", level)
	}

	var buf bytes.Buffer
	logger := log.New(&buf)
	logger.SetStyles(styles)
	logger.Info("ready", "theme", "catppuccin-mocha")

	out := buf.String()
	assert.Contains(t, out, "INFO")
	assert.Contains(t, out, "ready")
	assert.Contains(t, out, "catppuccin-mocha")
}

func TestStylesSwapWithTheme(t *testing.T) {
	t.Parallel()

	mocha := designetlog.Styles(designet.CatppuccinMocha())
	nord := designetlog.Styles(designet.Nord())

	assert.NotEqual(
		t,
		mocha.Levels[log.ErrorLevel].Render(),
		nord.Levels[log.ErrorLevel].Render(),
	)
}

func TestStylesWithoutColorEmitNoColorEscapes(t *testing.T) {
	t.Parallel()

	styles := designetlog.Styles(designet.Nord().WithoutColor())
	rendered := styles.Levels[log.ErrorLevel].Render()

	assert.Contains(t, rendered, "ERROR")
	assert.NotContains(t, rendered, "38;")
	assert.NotContains(t, rendered, "48;")
}
