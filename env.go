package designet

import (
	"cmp"
	"fmt"
	"os"
	"strings"
)

const (
	// EnvTheme is the environment variable that selects the active theme when
	// no explicit theme name is provided by the caller.
	EnvTheme = "DESIGNET_THEME"

	// EnvNoColor is the standard NO_COLOR environment variable
	// (https://no-color.org/). When set to any non-empty string, Resolve strips
	// all color roles from the resolved theme.
	EnvNoColor = "NO_COLOR"
)

type resolveConfig struct {
	name     string
	registry *Registry
	getenv   func(string) string
}

// ResolveOption configures [Resolve].
type ResolveOption func(*resolveConfig)

// WithName sets an explicit theme name (for example from a --theme CLI flag),
// taking precedence over DESIGNET_THEME and the default ANSI theme.
func WithName(name string) ResolveOption {
	return func(cfg *resolveConfig) {
		cfg.name = name
	}
}

// WithRegistry sets the Registry used by [Resolve]. When omitted or nil,
// Resolve uses the package default registry.
func WithRegistry(r *Registry) ResolveOption {
	return func(cfg *resolveConfig) {
		cfg.registry = r
	}
}

// WithGetenv overrides environment variable lookup for [Resolve]. When omitted
// or nil, Resolve uses [os.Getenv].
func WithGetenv(fn func(string) string) ResolveOption {
	return func(cfg *resolveConfig) {
		cfg.getenv = fn
	}
}

// Resolve selects a Theme using the precedence:
//
//  1. Explicit name passed via [WithName]
//  2. DESIGNET_THEME environment variable
//  3. Default theme ("ansi")
//
// When NO_COLOR is set to a non-empty value, Resolve returns the selected theme
// with all color roles stripped via [Theme.WithoutColor].
func Resolve(opts ...ResolveOption) (Theme, error) {
	cfg := resolveConfig{
		registry: defaultRegistry,
		getenv:   os.Getenv,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}
	if cfg.registry == nil {
		cfg.registry = defaultRegistry
	}
	if cfg.getenv == nil {
		cfg.getenv = os.Getenv
	}

	name := cmp.Or(
		strings.TrimSpace(cfg.name),
		strings.TrimSpace(cfg.getenv(EnvTheme)),
		Default().Name,
	)

	theme, ok := cfg.registry.Lookup(name)
	if !ok {
		return Theme{}, fmt.Errorf("%w: %q", ErrThemeNotFound, name)
	}

	if cfg.getenv(EnvNoColor) != "" {
		return theme.WithoutColor(), nil
	}

	return theme, nil
}
