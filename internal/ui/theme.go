package ui

import "image/color"

// Tokens contains the design system color tokens.
// All colors are lowercase hex values without the # prefix in code,
// but the actual values include the #.
type Tokens struct {
	// Background colors
	Bg0      color.RGBA // #0B0C0E - window
	Bg1      color.RGBA // #121316 - panels
	Surface  color.RGBA // #17181C - rows
	Raised   color.RGBA // #1D1F24 - hover

	// Text colors
	Text     color.RGBA // #E8E6E1 - warm bone
	Dim      color.RGBA // #8C8A85
	Faint    color.RGBA // #5A5955

	// Accent colors
	Accent   color.RGBA // #F2B544 - sodium (selection, progress)
	Danger   color.RGBA // #E5534B - risk tier only
	Ok       color.RGBA // #7DB88A - done states only

	// Paper/ receipt colors
	Paper    color.RGBA // #ECE8DF - thermal paper
	Ink      color.RGBA // #1A1A18 - receipt text

	// Radius values (in pixels)
	RadiusSmall  int
	RadiusMedium int
	RadiusLarge  int

	// Spacing scale (in pixels)
	SpacingSmall  int
	SpacingMedium int
	SpacingLarge  int
	SpacingXLarge int
}

// NewTokens creates the default design tokens for arch-clear.
func NewTokens() *Tokens {
	t := &Tokens{
		// Background colors (from the design tokens)
		// These are RGBA values; the actual # color values are:
		// bg0: #0B0C0E, bg1: #121316, surface: #17181C, raised: #1D1F24
		Bg0: color.RGBA{11, 12, 14, 255},
		Bg1: color.RGBA{18, 19, 22, 255},
		Surface: color.RGBA{23, 24, 28, 255},
		Raised: color.RGBA{29, 31, 36, 255},

		// Text colors
		// text: #E8E6E1, dim: #8C8A85, faint: #5A5955
		Text: color.RGBA{232, 230, 225, 255},
		Dim:  color.RGBA{140, 138, 133, 255},
		Faint: color.RGBA{90, 89, 85, 255},

		// Accent colors
		// accent: #F2B544 (sodium), danger: #E5534B, ok: #7DB88A
		Accent: color.RGBA{242, 181, 68, 255},
		Danger: color.RGBA{229, 83, 75, 255},
		Ok:     color.RGBA{125, 184, 138, 255},

		// Paper / receipt colors
		// paper: #ECE8DF, ink: #1A1A18
		Paper: color.RGBA{236, 232, 223, 255},
		Ink:   color.RGBA{26, 26, 24, 255},

		// Radius values (in pixels)
		RadiusSmall:  8,
		RadiusMedium: 12,
		RadiusLarge:  18,

		// Spacing scale (in pixels)
		SpacingSmall:  4,
		SpacingMedium: 8,
		SpacingLarge:  16,
		SpacingXLarge: 32,
	}

	return t
}