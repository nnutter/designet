package designet_test

import (
	"fmt"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nnutter/designet"
)

func TestDefaultRegistryContainsBuiltins(t *testing.T) {
	t.Parallel()

	r := designet.NewDefaultRegistry()
	assert.Equal(t, []string{
		"ansi",
		"catppuccin-latte",
		"catppuccin-mocha",
		"nord",
		"tokyo-night",
	}, r.List())
}

func TestRegistryLookupNormalization(t *testing.T) {
	t.Parallel()

	r := designet.NewDefaultRegistry()

	type testCase struct {
		query string
		want  string
		ok    bool
	}

	cases := []testCase{
		{query: "ansi", want: "ansi", ok: true},
		{query: "  NORD  ", want: "nord", ok: true},
		{query: "Tokyo-Night", want: "tokyo-night", ok: true},
		{query: "", ok: false},
		{query: "   ", ok: false},
		{query: "unknown", ok: false},
	}

	for _, tc := range cases {
		t.Run(tc.query, func(t *testing.T) {
			t.Parallel()

			got, ok := r.Lookup(tc.query)
			assert.Equal(t, tc.ok, ok)
			if tc.ok {
				assert.Equal(t, tc.want, got.Name)
			}
		})
	}
}

func TestRegistryRegisterValidation(t *testing.T) {
	t.Parallel()

	custom := designet.ANSI()
	custom.Name = "  Custom-Theme  "

	r, err := designet.NewRegistry(custom)
	require.NoError(t, err)

	got, ok := r.Lookup("custom-theme")
	require.True(t, ok)
	assert.Equal(t, "custom-theme", got.Name)

	err = r.Register(designet.Theme{Name: "   "})
	require.ErrorIs(t, err, designet.ErrInvalidTheme)

	err = r.Register(designet.Theme{Name: "CUSTOM-THEME"})
	require.ErrorIs(t, err, designet.ErrThemeExists)
}

func TestRegistryConcurrentAccess(t *testing.T) {
	t.Parallel()

	r := designet.NewDefaultRegistry()

	var wg sync.WaitGroup
	for i := range 16 {
		wg.Go(func() {
			theme := designet.ANSI()
			theme.Name = fmt.Sprintf("custom-%d", i)
			err := r.Register(theme)
			assert.NoError(t, err)
			_, ok := r.Lookup(theme.Name)
			assert.True(t, ok)
			_ = r.List()
		})
	}
	wg.Wait()

	assert.Len(t, r.List(), 5+16)
}

func TestPackageLevelLookupAndList(t *testing.T) {
	t.Parallel()

	theme, ok := designet.Lookup("nord")
	require.True(t, ok)
	assert.Equal(t, designet.Nord(), theme)
	assert.Contains(t, designet.List(), "ansi")
}
