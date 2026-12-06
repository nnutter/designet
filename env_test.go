package designet_test

import (
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nnutter/designet"
)

func mapGetenv(env map[string]string) func(string) string {
	return func(key string) string {
		return env[key]
	}
}

func TestResolvePrecedence(t *testing.T) {
	t.Parallel()

	r := designet.NewDefaultRegistry()

	type testCase struct {
		name     string
		explicit string
		env      map[string]string
		wantName string
		wantErr  error
	}

	cases := []testCase{
		{
			name:     "defaults to ansi when nothing set",
			wantName: "ansi",
		},
		{
			name:     "uses DESIGNET_THEME when explicit name is empty",
			env:      map[string]string{designet.EnvTheme: "nord"},
			wantName: "nord",
		},
		{
			name:     "explicit name overrides DESIGNET_THEME",
			explicit: "tokyo-night",
			env:      map[string]string{designet.EnvTheme: "nord"},
			wantName: "tokyo-night",
		},
		{
			name:     "unknown theme returns ErrThemeNotFound",
			explicit: "does-not-exist",
			wantErr:  designet.ErrThemeNotFound,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := designet.Resolve(
				designet.WithName(tc.explicit),
				designet.WithRegistry(r),
				designet.WithGetenv(mapGetenv(tc.env)),
			)
			if tc.wantErr != nil {
				require.ErrorIs(t, err, tc.wantErr)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tc.wantName, got.Name)
		})
	}
}

func TestResolveNoColor(t *testing.T) {
	t.Parallel()

	r := designet.NewDefaultRegistry()
	none := lipgloss.NoColor{}

	t.Run("non-empty NO_COLOR strips colors", func(t *testing.T) {
		t.Parallel()

		got, err := designet.Resolve(
			designet.WithName("catppuccin-mocha"),
			designet.WithRegistry(r),
			designet.WithGetenv(mapGetenv(map[string]string{
				designet.EnvNoColor: "1",
			})),
		)
		require.NoError(t, err)
		assert.Equal(t, "catppuccin-mocha", got.Name)
		assert.Equal(t, none, got.Accent.Primary)
		assert.Equal(t, none, got.Status.Error)
	})

	t.Run("empty NO_COLOR preserves colors", func(t *testing.T) {
		t.Parallel()

		got, err := designet.Resolve(
			designet.WithName("catppuccin-mocha"),
			designet.WithRegistry(r),
			designet.WithGetenv(mapGetenv(map[string]string{
				designet.EnvNoColor: "",
			})),
		)
		require.NoError(t, err)
		assert.Equal(t, designet.CatppuccinMocha(), got)
	})
}
