// Package theme contains the five local VICTORIA palettes and their Fyne theme.
package theme

import (
	"image/color"
	"strings"

	"fyne.io/fyne/v2"
	fynetheme "fyne.io/fyne/v2/theme"
)

// Palette is a complete set of local colours; no remote theme service is used.
type Palette struct {
	Name       string
	Label      string
	Background color.NRGBA
	Surface    color.NRGBA
	OnSurface  color.NRGBA
	Muted      color.NRGBA
	Accent     color.NRGBA
	Accent2    color.NRGBA
	Light      bool
}

var palettes = []Palette{
	{Name: "blue", Label: "Blue", Background: color.NRGBA{R: 10, G: 26, B: 47, A: 255}, Surface: color.NRGBA{R: 16, G: 35, B: 60, A: 255}, OnSurface: color.NRGBA{R: 234, G: 242, B: 251, A: 255}, Muted: color.NRGBA{R: 146, G: 170, B: 194, A: 255}, Accent: color.NRGBA{R: 16, G: 201, B: 141, A: 255}, Accent2: color.NRGBA{R: 77, G: 163, B: 255, A: 255}},
	{Name: "red", Label: "Red", Background: color.NRGBA{R: 33, G: 10, B: 16, A: 255}, Surface: color.NRGBA{R: 46, G: 17, B: 24, A: 255}, OnSurface: color.NRGBA{R: 251, G: 237, B: 239, A: 255}, Muted: color.NRGBA{R: 199, G: 156, B: 166, A: 255}, Accent: color.NRGBA{R: 16, G: 201, B: 141, A: 255}, Accent2: color.NRGBA{R: 77, G: 163, B: 255, A: 255}},
	{Name: "white", Label: "White", Background: color.NRGBA{R: 244, G: 247, B: 250, A: 255}, Surface: color.NRGBA{R: 255, G: 255, B: 255, A: 255}, OnSurface: color.NRGBA{R: 20, G: 32, B: 46, A: 255}, Muted: color.NRGBA{R: 93, G: 112, B: 133, A: 255}, Accent: color.NRGBA{R: 13, G: 166, B: 120, A: 255}, Accent2: color.NRGBA{R: 59, G: 130, B: 246, A: 255}, Light: true},
	{Name: "black", Label: "Black", Background: color.NRGBA{R: 11, G: 11, B: 13, A: 255}, Surface: color.NRGBA{R: 21, G: 21, B: 24, A: 255}, OnSurface: color.NRGBA{R: 244, G: 244, B: 245, A: 255}, Muted: color.NRGBA{R: 162, G: 162, B: 171, A: 255}, Accent: color.NRGBA{R: 16, G: 201, B: 141, A: 255}, Accent2: color.NRGBA{R: 77, G: 163, B: 255, A: 255}},
	{Name: "green", Label: "Green", Background: color.NRGBA{R: 8, G: 27, B: 18, A: 255}, Surface: color.NRGBA{R: 13, G: 40, B: 26, A: 255}, OnSurface: color.NRGBA{R: 234, G: 247, B: 240, A: 255}, Muted: color.NRGBA{R: 150, G: 187, B: 167, A: 255}, Accent: color.NRGBA{R: 16, G: 201, B: 141, A: 255}, Accent2: color.NRGBA{R: 77, G: 163, B: 255, A: 255}},
}

// Palettes returns a copy so callers cannot mutate the global palette list.
func Palettes() []Palette {
	return append([]Palette(nil), palettes...)
}

// PaletteByName looks up a persisted palette name.
func PaletteByName(name string) (Palette, bool) {
	for _, palette := range palettes {
		if strings.EqualFold(palette.Name, name) {
			return palette, true
		}
	}
	return Palette{}, false
}

// PaletteTheme delegates fonts/icons/sizes to Fyne and overrides local colors.
type PaletteTheme struct {
	base    fyne.Theme
	palette Palette
}

// NewPaletteTheme creates a Fyne theme for a palette.
func NewPaletteTheme(palette Palette) *PaletteTheme {
	return &PaletteTheme{base: fynetheme.DefaultTheme(), palette: palette}
}

func (t *PaletteTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	switch name {
	case fynetheme.ColorNameBackground:
		return t.palette.Background
	case fynetheme.ColorNameButton:
		return t.palette.Surface
	case fynetheme.ColorNameForeground:
		return t.palette.OnSurface
	case fynetheme.ColorNamePrimary, fynetheme.ColorNameHyperlink:
		return t.palette.Accent
	case fynetheme.ColorNamePlaceHolder, fynetheme.ColorNameDisabled:
		return t.palette.Muted
	case fynetheme.ColorNameForegroundOnPrimary:
		return color.NRGBA{R: 4, G: 21, B: 13, A: 255}
	case fynetheme.ColorNameSeparator:
		return color.NRGBA{R: t.palette.Muted.R, G: t.palette.Muted.G, B: t.palette.Muted.B, A: 40}
	default:
		return t.base.Color(name, variant)
	}
}

func (t *PaletteTheme) Font(style fyne.TextStyle) fyne.Resource {
	return t.base.Font(style)
}

func (t *PaletteTheme) Icon(name fyne.ThemeIconName) fyne.Resource {
	return t.base.Icon(name)
}

func (t *PaletteTheme) Size(name fyne.ThemeSizeName) float32 {
	return t.base.Size(name)
}

const themePreferenceKey = "victoria.theme"

// Apply installs a palette and persists only its name locally.
func Apply(app fyne.App, palette Palette) {
	app.Settings().SetTheme(NewPaletteTheme(palette))
	app.Preferences().SetString(themePreferenceKey, palette.Name)
}

// LoadTheme returns the saved palette, falling back to Blue.
func LoadTheme(app fyne.App) Palette {
	name := app.Preferences().StringWithFallback(themePreferenceKey, "blue")
	if palette, ok := PaletteByName(name); ok {
		return palette
	}
	palette, _ := PaletteByName("blue")
	return palette
}
