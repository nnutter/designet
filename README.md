# designet

`designet` gives Go CLIs and TUIs built with Lip Gloss v2 a shared set of semantic color roles, style primitives, and Charm ecosystem adapters so applications can swap themes without scattering raw colors across components.

## Install

Requires Go 1.27 or later.

```sh
go get github.com/nnutter/designet
```

## Quick start

Resolve a theme from an explicit flag, `DESIGNET_THEME`, or the default `ansi` theme (honoring `NO_COLOR`), then pass the resulting `Theme` and `Styles` explicitly to your output, logger, and Fang CLI:

```go
package main

import (
	"fmt"
	"os"

	"charm.land/fang/v2"
	"charm.land/log/v2"
	"github.com/spf13/cobra"

	"github.com/nnutter/designet"
	"github.com/nnutter/designet/designetfang"
	"github.com/nnutter/designet/designetlog"
)

func main() {
	theme, err := designet.Resolve(designet.WithName(os.Getenv("APP_THEME")))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	styles := theme.Styles()
	logger := log.New(os.Stderr)
	logger.SetStyles(designetlog.Styles(theme))

	cmd := &cobra.Command{
		Use:   "demo",
		Short: "Render themed terminal output",
		Run: func(_ *cobra.Command, _ []string) {
			fmt.Println(styles.Title.Render("Designet"))
			fmt.Println(styles.BadgeSuccess.Render("OK"), styles.Body.Render("Theme active: "+theme.Name))
			logger.Info("rendered", "theme", theme.Name)
		},
	}

	if err := fang.Execute(cmd.Context(), cmd, fang.WithColorSchemeFunc(designetfang.ColorSchemeFunc(theme))); err != nil {
		os.Exit(1)
	}
}
```

## Packages

- `github.com/nnutter/designet`: semantic `Theme` roles (`Surface`, `Text`, `Accent`, `Border`, `Status`), built-in themes (`ansi`, `catppuccin-mocha`, `catppuccin-latte`, `tokyo-night`, `nord`), `Styles` primitives (headings, badges, status text, borders, tables, lists), `Registry` (`Lookup`, `Register`, `List`), and `Resolve` (`DESIGNET_THEME` + `NO_COLOR`).
- `github.com/nnutter/designet/palette`: curated raw color palettes (`ANSI`, `CatppuccinMocha`, `CatppuccinLatte`, `TokyoNight`, `Nord`) for defining custom themes.
- `github.com/nnutter/designet/designetfang`: `charm.land/fang/v2` `ColorScheme` adapter.
- `github.com/nnutter/designet/designetglamour`: `charm.land/glamour/v2` `StyleConfig` and Glow-compatible JSON style adapter for Markdown rendering.
- `github.com/nnutter/designet/designetlog`: `charm.land/log/v2` `Styles` adapter.

## Development

```sh
mise install
mise run install
mise run validate
```

## License

MIT.
See [LICENSE](LICENSE).
