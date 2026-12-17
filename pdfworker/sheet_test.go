package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// TestRenderSamples genera PDFs de muestra sin base de datos, con los teclados de testdata/.
// Uso: FONT_DIR=<carpeta con las fuentes> SAMPLE_OUT=<carpeta> go test -run TestRenderSamples
func TestRenderSamples(t *testing.T) {
	out := os.Getenv("SAMPLE_OUT")
	if out == "" {
		t.Skip("SAMPLE_OUT no definido")
	}
	cases := []struct{ pri, sec, mode string }{
		{"russian", "qwerty_us", "white"},
		{"russian", "qwerty_us", "gray"},
		{"russian", "qwerty_us", "black"},
		{"hangul", "qwerty_us", "white"},
		{"hiragana", "qwerty_us", "gray"},
		{"azerty_fr", "", "white"},
		{"qwertz_de", "russian", "white"},
		{"cangjie", "qwerty_us", "white"},
	}
	for _, tc := range cases {
		d, err := sampleDesign(tc.pri, tc.sec, tc.mode)
		if err != nil {
			t.Fatal(err)
		}
		name := tc.pri
		if tc.sec != "" {
			name += "+" + tc.sec
		}
		path := filepath.Join(out, name+"_"+tc.mode+".pdf")
		if err := renderSheet(d, path); err != nil {
			t.Fatalf("%s: %v", path, err)
		}
	}
}

func loadTestLayout(name string) ([]LayoutKey, error) {
	raw, err := os.ReadFile(filepath.Join("testdata", name+".json"))
	if err != nil {
		return nil, err
	}
	var keys []LayoutKey
	return keys, json.Unmarshal(raw, &keys)
}

// sampleDesign arma un Design igual que buildDesign, pero leyendo los teclados de testdata/.
func sampleDesign(pri, sec, mode string) (*Design, error) {
	pk, err := loadTestLayout(pri)
	if err != nil {
		return nil, err
	}
	var sk []LayoutKey
	if sec != "" {
		if sk, err = loadTestLayout(sec); err != nil {
			return nil, err
		}
	}
	pal, err := paletteForKeyMode(mode)
	if err != nil {
		return nil, err
	}
	val := func(p *string) string {
		if p == nil {
			return ""
		}
		return *p
	}
	keys := make([]Key, len(pk))
	for i, k := range pk {
		keys[i] = Key{Base: k.Base, Shift: val(k.Shift), AltGr: val(k.AltGr),
			Bg: pal.Bg, FgPrimary: pal.FgPrimary, FgCorner: pal.FgCorner, FgSecondary: pal.FgSecondary}
		if sk != nil {
			keys[i].SecondaryChar = sk[i].Base
			keys[i].SecondaryShift = val(sk[i].Shift)
			keys[i].SecondaryAltGr = val(sk[i].AltGr)
		}
	}
	return &Design{Keys: keys, PrimaryAlphabet: pri, SecondaryAlphabet: sec, KeyMode: mode}, nil
}
