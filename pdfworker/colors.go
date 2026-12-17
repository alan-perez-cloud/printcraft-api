package main

import "fmt"

// ColorSet: colores para una tecla según su key_mode (iguales a los del personalizador web).
// Bg = fondo, FgPrimary = carácter principal, FgCorner = shift+altgr del principal
// (el mismo color, más suave), FgSecondary = color por defecto del alfabeto secundario
// (se usa solo si el diseño no trae su propio secondary_color).
type ColorSet struct {
	Bg          string
	FgPrimary   string
	FgCorner    string
	FgSecondary string
}

var keyModePalette = map[string]ColorSet{
	"white": {Bg: "#ffffff", FgPrimary: "#202b1d", FgCorner: "#5c6658", FgSecondary: "#C4166C"},
	"black": {Bg: "#2c2b26", FgPrimary: "#eef1ea", FgCorner: "#b8bab3", FgSecondary: "#FF7AB4"},
	"gray":  {Bg: "#77736A", FgPrimary: "#ffffff", FgCorner: "#dddcd9", FgSecondary: "#FFE066"},
}

func paletteForKeyMode(mode string) (ColorSet, error) {
	c, ok := keyModePalette[mode]
	if !ok {
		return ColorSet{}, fmt.Errorf("key_mode desconocido: %q", mode)
	}
	return c, nil
}
