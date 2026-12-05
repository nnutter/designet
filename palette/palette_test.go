package palette_test

import (
	"image/color"
	"reflect"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nnutter/designet/palette"
)

func TestPalettesHaveValidColors(t *testing.T) {
	t.Parallel()

	type testCase struct {
		name string
		pal  any
	}

	cases := []testCase{
		{name: "ANSI", pal: palette.ANSI},
		{name: "CatppuccinMocha", pal: palette.CatppuccinMocha},
		{name: "CatppuccinLatte", pal: palette.CatppuccinLatte},
		{name: "TokyoNight", pal: palette.TokyoNight},
		{name: "Nord", pal: palette.Nord},
	}

	noColor := lipgloss.NoColor{}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			v := reflect.ValueOf(tc.pal)
			typ := v.Type()
			require.Positive(t, v.NumField())

			for i := range v.NumField() {
				fieldName := typ.Field(i).Name
				raw := v.Field(i).Interface()
				c, ok := raw.(color.Color)
				require.True(t, ok, "field %s must implement color.Color", fieldName)
				assert.NotNil(t, c, "field %s must not be nil", fieldName)
				assert.NotEqual(t, noColor, c, "field %s must not be lipgloss.NoColor", fieldName)
			}
		})
	}
}
