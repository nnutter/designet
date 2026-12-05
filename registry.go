package designet

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"sync"
)

var (
	// ErrInvalidTheme is returned when registering a theme with an empty name.
	ErrInvalidTheme = errors.New("invalid theme")

	// ErrThemeExists is returned when registering a theme whose normalized name
	// is already present in the registry.
	ErrThemeExists = errors.New("theme already registered")

	// ErrThemeNotFound is returned when resolving a theme name that is not
	// registered.
	ErrThemeNotFound = errors.New("theme not found")
)

var defaultRegistry = NewDefaultRegistry()

// Registry stores named themes for lookup by CLI flags, config files, and
// environment variables.
//
// Registry is safe for concurrent use by multiple goroutines.
type Registry struct {
	mu     sync.RWMutex
	themes map[string]Theme
}

// List returns the sorted names of all themes in the registry.
func (r *Registry) List() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()

	return slices.Sorted(maps.Keys(r.themes))
}

// Lookup returns the theme registered under name, matching case-insensitively
// after trimming surrounding whitespace.
func (r *Registry) Lookup(name string) (Theme, bool) {
	key := normalizeThemeName(name)
	if key == "" {
		return Theme{}, false
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	theme, ok := r.themes[key]
	return theme, ok
}

// Register adds theme to the registry under its normalized name.
//
// It returns ErrInvalidTheme if theme.Name is blank, or ErrThemeExists if a
// theme with the same normalized name is already registered.
func (r *Registry) Register(theme Theme) error {
	key := normalizeThemeName(theme.Name)
	if key == "" {
		return fmt.Errorf("%w: theme name must not be empty", ErrInvalidTheme)
	}
	theme.Name = key

	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.themes[key]; exists {
		return fmt.Errorf("%w: %q", ErrThemeExists, key)
	}
	r.themes[key] = theme
	return nil
}

// NewRegistry creates an isolated Registry populated with the supplied themes.
func NewRegistry(themes ...Theme) (*Registry, error) {
	r := &Registry{
		themes: make(map[string]Theme, len(themes)),
	}
	for _, theme := range themes {
		if err := r.Register(theme); err != nil {
			return nil, err
		}
	}
	return r, nil
}

// NewDefaultRegistry creates a Registry pre-populated with all built-in themes.
func NewDefaultRegistry() *Registry {
	r := &Registry{
		themes: make(map[string]Theme, 5),
	}
	for _, theme := range []Theme{
		ANSI(),
		CatppuccinMocha(),
		CatppuccinLatte(),
		TokyoNight(),
		Nord(),
	} {
		key := normalizeThemeName(theme.Name)
		theme.Name = key
		r.themes[key] = theme
	}
	return r
}

// Lookup returns the theme registered under name in the default registry.
func Lookup(name string) (Theme, bool) {
	return defaultRegistry.Lookup(name)
}

// Register adds theme to the default registry.
func Register(theme Theme) error {
	return defaultRegistry.Register(theme)
}

// List returns the sorted names of all themes in the default registry.
func List() []string {
	return defaultRegistry.List()
}

func normalizeThemeName(name string) string {
	return strings.ToLower(strings.TrimSpace(name))
}
