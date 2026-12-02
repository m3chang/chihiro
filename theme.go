package main

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

// Dracula palette — https://draculatheme.com/contribute
var (
	draculaBg          = color.NRGBA{0x28, 0x2a, 0x36, 0xff}
	draculaBgDark      = color.NRGBA{0x21, 0x22, 0x2c, 0xff}
	draculaCurrentLine = color.NRGBA{0x44, 0x47, 0x5a, 0xff}
	draculaFg          = color.NRGBA{0xf8, 0xf8, 0xf2, 0xff}
	draculaComment     = color.NRGBA{0x62, 0x72, 0xa4, 0xff}
	draculaCyan        = color.NRGBA{0x8b, 0xe9, 0xfd, 0xff}
	draculaGreen       = color.NRGBA{0x50, 0xfa, 0x7b, 0xff}
	draculaOrange      = color.NRGBA{0xff, 0xb8, 0x6c, 0xff}
	draculaPink        = color.NRGBA{0xff, 0x79, 0xc6, 0xff}
	draculaPurple      = color.NRGBA{0xbd, 0x93, 0xf9, 0xff}
	draculaRed         = color.NRGBA{0xff, 0x55, 0x55, 0xff}
	draculaYellow      = color.NRGBA{0xf1, 0xfa, 0x8c, 0xff}
)

// draculaTheme 以 Fyne 內建深色主題為基底，換上 Dracula 配色。
type draculaTheme struct{}

var _ fyne.Theme = draculaTheme{}

func withAlpha(c color.NRGBA, a uint8) color.NRGBA {
	c.A = a
	return c
}

func (draculaTheme) Color(name fyne.ThemeColorName, _ fyne.ThemeVariant) color.Color {
	switch name {
	case theme.ColorNameBackground:
		return draculaBg
	case theme.ColorNameHeaderBackground, theme.ColorNameMenuBackground, theme.ColorNameOverlayBackground:
		return draculaBgDark
	case theme.ColorNameInputBackground:
		return draculaBgDark
	case theme.ColorNameInputBorder, theme.ColorNameSeparator, theme.ColorNameButton, theme.ColorNameDisabledButton:
		return draculaCurrentLine
	case theme.ColorNameForeground:
		return draculaFg
	case theme.ColorNameDisabled, theme.ColorNamePlaceHolder:
		return draculaComment
	case theme.ColorNamePrimary, theme.ColorNameFocus:
		return draculaPurple
	case theme.ColorNameForegroundOnPrimary, theme.ColorNameForegroundOnError,
		theme.ColorNameForegroundOnSuccess, theme.ColorNameForegroundOnWarning:
		return draculaBg
	case theme.ColorNameHyperlink:
		return draculaPink
	case theme.ColorNameSuccess:
		return draculaGreen
	case theme.ColorNameWarning:
		return draculaOrange
	case theme.ColorNameError:
		return draculaRed
	case theme.ColorNameSelection:
		return withAlpha(draculaCurrentLine, 0xcc)
	case theme.ColorNameHover:
		return withAlpha(draculaFg, 0x14)
	case theme.ColorNamePressed:
		return withAlpha(draculaFg, 0x28)
	case theme.ColorNameScrollBar:
		return withAlpha(draculaComment, 0x99)
	}
	return theme.DefaultTheme().Color(name, theme.VariantDark)
}

func (draculaTheme) Font(s fyne.TextStyle) fyne.Resource     { return theme.DefaultTheme().Font(s) }
func (draculaTheme) Icon(n fyne.ThemeIconName) fyne.Resource { return theme.DefaultTheme().Icon(n) }
func (draculaTheme) Size(n fyne.ThemeSizeName) float32       { return theme.DefaultTheme().Size(n) }
