package designet

import (
	"charm.land/lipgloss/v2"

	"github.com/nnutter/designet/palette"
)

// ANSI returns the default 4-bit ANSI theme.
//
// Base surfaces and primary text use lipgloss.NoColor{} so output blends into
// the user's terminal background and foreground while accents and status roles
// follow the terminal's ANSI palette.
func ANSI() Theme {
	p := palette.ANSI
	none := lipgloss.NoColor{}
	return Theme{
		Name: "ansi",
		Dark: true,
		Surface: SurfaceRoles{
			Base:    none,
			Surface: none,
			Overlay: p.BrightBlack,
		},
		Text: TextRoles{
			Primary:   none,
			Secondary: p.White,
			Muted:     p.BrightBlack,
			Inverse:   p.Black,
		},
		Accent: AccentRoles{
			Primary:   p.Blue,
			Secondary: p.Cyan,
			Tertiary:  p.Magenta,
		},
		Border: BorderRoles{
			Default: p.BrightBlack,
			Focused: p.Blue,
			Subtle:  p.BrightBlack,
		},
		Status: StatusRoles{
			Info:    p.Cyan,
			Success: p.Green,
			Warning: p.Yellow,
			Error:   p.Red,
		},
	}
}

// CatppuccinMocha returns the dark Catppuccin Mocha theme.
func CatppuccinMocha() Theme {
	p := palette.CatppuccinMocha
	return Theme{
		Name: "catppuccin-mocha",
		Dark: true,
		Surface: SurfaceRoles{
			Base:    p.Base,
			Surface: p.Surface0,
			Overlay: p.Surface1,
		},
		Text: TextRoles{
			Primary:   p.Text,
			Secondary: p.Subtext0,
			Muted:     p.Overlay1,
			Inverse:   p.Crust,
		},
		Accent: AccentRoles{
			Primary:   p.Mauve,
			Secondary: p.Blue,
			Tertiary:  p.Pink,
		},
		Border: BorderRoles{
			Default: p.Surface2,
			Focused: p.Mauve,
			Subtle:  p.Surface1,
		},
		Status: StatusRoles{
			Info:    p.Sky,
			Success: p.Green,
			Warning: p.Yellow,
			Error:   p.Red,
		},
	}
}

// CatppuccinLatte returns the light Catppuccin Latte theme.
func CatppuccinLatte() Theme {
	p := palette.CatppuccinLatte
	return Theme{
		Name: "catppuccin-latte",
		Dark: false,
		Surface: SurfaceRoles{
			Base:    p.Base,
			Surface: p.Surface0,
			Overlay: p.Surface1,
		},
		Text: TextRoles{
			Primary:   p.Text,
			Secondary: p.Subtext0,
			Muted:     p.Overlay1,
			Inverse:   p.Base,
		},
		Accent: AccentRoles{
			Primary:   p.Mauve,
			Secondary: p.Blue,
			Tertiary:  p.Pink,
		},
		Border: BorderRoles{
			Default: p.Surface2,
			Focused: p.Mauve,
			Subtle:  p.Surface1,
		},
		Status: StatusRoles{
			Info:    p.Sky,
			Success: p.Green,
			Warning: p.Yellow,
			Error:   p.Red,
		},
	}
}

// TokyoNight returns the dark Tokyo Night theme.
func TokyoNight() Theme {
	p := palette.TokyoNight
	return Theme{
		Name: "tokyo-night",
		Dark: true,
		Surface: SurfaceRoles{
			Base:    p.Bg,
			Surface: p.BgHighlight,
			Overlay: p.TerminalBlack,
		},
		Text: TextRoles{
			Primary:   p.Fg,
			Secondary: p.FgDark,
			Muted:     p.Comment,
			Inverse:   p.BgDark,
		},
		Accent: AccentRoles{
			Primary:   p.Blue,
			Secondary: p.Cyan,
			Tertiary:  p.Magenta,
		},
		Border: BorderRoles{
			Default: p.FgGutter,
			Focused: p.Blue,
			Subtle:  p.BgHighlight,
		},
		Status: StatusRoles{
			Info:    p.Blue1,
			Success: p.Green,
			Warning: p.Yellow,
			Error:   p.Red,
		},
	}
}

// Nord returns the dark Nord theme.
func Nord() Theme {
	p := palette.Nord
	return Theme{
		Name: "nord",
		Dark: true,
		Surface: SurfaceRoles{
			Base:    p.Nord0,
			Surface: p.Nord1,
			Overlay: p.Nord2,
		},
		Text: TextRoles{
			Primary:   p.Nord6,
			Secondary: p.Nord4,
			Muted:     p.Nord3,
			Inverse:   p.Nord0,
		},
		Accent: AccentRoles{
			Primary:   p.Nord8,
			Secondary: p.Nord9,
			Tertiary:  p.Nord15,
		},
		Border: BorderRoles{
			Default: p.Nord3,
			Focused: p.Nord8,
			Subtle:  p.Nord2,
		},
		Status: StatusRoles{
			Info:    p.Nord8,
			Success: p.Nord14,
			Warning: p.Nord13,
			Error:   p.Nord11,
		},
	}
}
