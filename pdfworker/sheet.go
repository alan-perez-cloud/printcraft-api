package main

import (
	"fmt"
	"os"

	"github.com/tdewolff/canvas"
	"github.com/tdewolff/canvas/renderers/pdf"
)

// Hoja A4 para imprimir en papel adhesivo y cortar a mano (diseño "A · cuadrícula").
// Todas las medidas en mm, medidas desde la esquina superior izquierda de la hoja;
// top() las convierte al sistema de canvas (origen abajo a la izquierda).
const (
	pageW    = 210.0
	pageH    = 297.0
	margin   = 12.0
	keySize  = 14.0 // tamaño final de cada sticker
	cutColor = "#8d978a"
	inkColor = "#202b1d"
	mutedCol = "#5f6b54"
	brandGrn = "#2f4a34"
	creamCol = "#f1f5ec"
)

// Filas del teclado: k0–k12 números, k13–k25 arriba, k26–k36 medio, k37–k46 abajo.
var keyboardRows = [][2]int{{0, 13}, {13, 26}, {26, 37}, {37, 47}}

type sheetFonts struct {
	primary, secondary  *canvas.FontFamily
	syne, inter, interB *canvas.FontFamily
}

func loadSheetFonts(d *Design) (*sheetFonts, error) {
	f := &sheetFonts{}
	f.primary = canvas.NewFontFamily("primary")
	if err := f.primary.LoadFontFile(fontPathFor(d.PrimaryAlphabet), canvas.FontRegular); err != nil {
		return nil, fmt.Errorf("loading primary font (%s): %w", d.PrimaryAlphabet, err)
	}
	if d.SecondaryAlphabet != "" {
		f.secondary = canvas.NewFontFamily("secondary")
		if err := f.secondary.LoadFontFile(fontPathFor(d.SecondaryAlphabet), canvas.FontRegular); err != nil {
			return nil, fmt.Errorf("loading secondary font (%s): %w", d.SecondaryAlphabet, err)
		}
	}
	f.syne = canvas.NewFontFamily("syne")
	if err := f.syne.LoadFont(fontSyne800, 0, canvas.FontRegular); err != nil {
		return nil, fmt.Errorf("loading Syne: %w", err)
	}
	f.inter = canvas.NewFontFamily("inter")
	if err := f.inter.LoadFont(fontInter400, 0, canvas.FontRegular); err != nil {
		return nil, fmt.Errorf("loading Inter: %w", err)
	}
	f.interB = canvas.NewFontFamily("interB")
	if err := f.interB.LoadFont(fontInter700, 0, canvas.FontRegular); err != nil {
		return nil, fmt.Errorf("loading Inter bold: %w", err)
	}
	return f, nil
}

// familyFor elige la fuente del alfabeto al que pertenece un texto.
func (f *sheetFonts) familyFor(d *Design, alphabet string) *canvas.FontFamily {
	if alphabet == d.SecondaryAlphabet && f.secondary != nil {
		return f.secondary
	}
	return f.primary
}

func top(y float64) float64 { return pageH - y }

func mmToPt(mm float64) float64 { return mm / 0.352778 }

func face(fam *canvas.FontFamily, sizeMM float64, hex string) *canvas.FontFace {
	return fam.Face(mmToPt(sizeMM), canvas.Hex(hex), canvas.FontRegular, canvas.FontNormal)
}

// text dibuja una línea con su línea base en y (mm desde arriba).
func text(ctx *canvas.Context, fc *canvas.FontFace, s string, x, baseline float64, align canvas.TextAlign) float64 {
	if s == "" {
		return 0
	}
	ctx.DrawText(x, top(baseline), canvas.NewTextLine(fc, s, align))
	return fc.TextWidth(s)
}

func capHeight(fc *canvas.FontFace) float64 {
	m := fc.Metrics()
	if m.CapHeight > 0 {
		return m.CapHeight
	}
	return m.Ascent * 0.72
}

func fillRect(ctx *canvas.Context, x, y, w, h, r float64, hex string) {
	ctx.SetFillColor(canvas.Hex(hex))
	ctx.SetStrokeColor(canvas.Transparent)
	if r > 0 {
		ctx.DrawPath(x, top(y+h), canvas.RoundedRectangle(w, h, r))
	} else {
		ctx.DrawPath(x, top(y+h), canvas.Rectangle(w, h))
	}
}

func line(ctx *canvas.Context, x1, y1, x2, y2, width float64, hex string, dashed bool) {
	ctx.SetFillColor(canvas.Transparent)
	ctx.SetStrokeColor(canvas.Hex(hex))
	ctx.SetStrokeWidth(width)
	if dashed {
		ctx.SetDashes(0, 1.0, 0.8)
	}
	p := &canvas.Path{}
	p.MoveTo(x1, top(y1))
	p.LineTo(x2, top(y2))
	ctx.DrawPath(0, 0, p)
	ctx.SetDashes(0)
}

func outline(ctx *canvas.Context, x, y, w, h, r float64) {
	ctx.SetFillColor(canvas.Transparent)
	ctx.SetStrokeColor(canvas.Hex(cutColor))
	ctx.SetStrokeWidth(0.2)
	ctx.SetDashes(0, 1.0, 0.8)
	ctx.DrawPath(x, top(y+h), canvas.RoundedRectangle(w, h, r))
	ctx.SetDashes(0)
}

func renderSheet(d *Design, outPath string) error {
	if len(d.Keys) < 47 {
		return fmt.Errorf("se esperaban 47 teclas, hay %d", len(d.Keys))
	}
	fonts, err := loadSheetFonts(d)
	if err != nil {
		return err
	}
	c := canvas.New(pageW, pageH)
	ctx := canvas.NewContext(c)
	fillRect(ctx, 0, 0, pageW, pageH, 0, "#ffffff")

	siteLinks = nil
	y := drawHeader(ctx, fonts, d)
	y = drawKeyBlock(ctx, fonts, d, y)
	y = drawBonus(ctx, fonts, d, y+10)
	drawSteps(ctx, fonts, y+14)
	drawFooter(ctx, fonts)

	f, err := os.Create(outPath)
	if err != nil {
		return fmt.Errorf("creating output file: %w", err)
	}
	defer f.Close()
	r := pdf.New(f, c.W, c.H, nil)
	c.RenderTo(r)
	// Enlaces invisibles (sin borde ni color) sobre cada "leprintcraft.com".
	for _, rect := range siteLinks {
		r.AddLink(siteURL, rect)
	}
	return r.Close()
}

func drawHeader(ctx *canvas.Context, f *sheetFonts, d *Design) float64 {
	w := text(ctx, face(f.syne, 6.2, inkColor), "LePrintCraft", margin, margin+5, canvas.Left)
	// La tienda es leprintcraft.com: la dirección va junto al nombre.
	url := face(f.interB, 3.0, brandGrn)
	uw := text(ctx, url, "leprintcraft.com", margin+w+3, margin+5, canvas.Left)
	siteLinks = append(siteLinks, linkRect(margin+w+3, margin+5, uw, url))
	combo := displayName(d.PrimaryAlphabet)
	if d.SecondaryAlphabet != "" {
		combo += " + " + displayName(d.SecondaryAlphabet)
	}
	sub := "Keyboard stickers · " + combo + " · " + keyModeName[d.KeyMode]
	text(ctx, face(f.inter, 2.9, mutedCol), sub, margin, margin+11, canvas.Left)

	// Barra de control: si mide 50 mm, la impresión salió al 100 %.
	right := pageW - margin
	text(ctx, face(f.interB, 2.7, inkColor), "Print at 100% · Actual size", right, margin+3, canvas.Right)
	line(ctx, right-50, margin+6.5, right, margin+6.5, 0.25, inkColor, false)
	line(ctx, right-50, margin+5, right-50, margin+6.5, 0.25, inkColor, false)
	line(ctx, right, margin+5, right, margin+6.5, 0.25, inkColor, false)
	text(ctx, face(f.inter, 2.4, mutedCol), "This bar must measure 50 mm", right, margin+10.5, canvas.Right)

	text(ctx, face(f.inter, 2.6, mutedCol), "Your 47 keys, in keyboard order: numbers, top row, middle row, bottom row", margin, margin+26, canvas.Left)
	return margin + 30
}

func drawKeyBlock(ctx *canvas.Context, f *sheetFonts, d *Design, y0 float64) float64 {
	x0 := margin
	full := 13 * keySize
	for ri, row := range keyboardRows {
		y := y0 + float64(ri)*keySize
		n := row[1] - row[0]
		for j := 0; j < n; j++ {
			drawKey(ctx, f, d, d.Keys[row[0]+j], x0+float64(j)*keySize, y)
		}
		// Líneas de corte: verticales dentro de la fila, horizontales a todo lo ancho.
		for j := 0; j <= n; j++ {
			x := x0 + float64(j)*keySize
			line(ctx, x, y, x, y+keySize, 0.15, cutColor, false)
		}
		if ri == 0 {
			line(ctx, x0, y, x0+full, y, 0.15, cutColor, false)
		}
		w := full
		if ri == len(keyboardRows)-1 {
			w = float64(n) * keySize
		}
		line(ctx, x0, y+keySize, x0+w, y+keySize, 0.15, cutColor, false)
	}
	// Marcas de corte en el margen, alineadas con cada línea horizontal.
	for i := 0; i <= len(keyboardRows); i++ {
		y := y0 + float64(i)*keySize
		line(ctx, x0-6, y, x0-2, y, 0.2, inkColor, false)
		line(ctx, x0+full+2, y, x0+full+6, y, 0.2, inkColor, false)
	}
	return y0 + float64(len(keyboardRows))*keySize
}

// drawKey: centro = base del principal; arriba izq. = shift (principal y luego secundario);
// arriba der. = base del secundario; abajo der. = AltGr (principal y luego secundario en la esquina).
func drawKey(ctx *canvas.Context, f *sheetFonts, d *Design, k Key, x, y float64) {
	fillRect(ctx, x, y, keySize, keySize, 0, k.Bg)
	pri, sec := f.primary, f.secondary

	base := face(pri, 5.4, k.FgPrimary)
	text(ctx, base, k.Base, x+keySize/2, y+keySize/2+capHeight(base)/2+0.3, canvas.Center)

	corner := face(pri, 2.3, k.FgCorner)
	sx := x + 1.1
	sx += text(ctx, corner, k.Shift, sx, y+1.0+capHeight(corner), canvas.Left)
	if sec != nil && k.SecondaryShift != "" {
		secCorner := face(sec, 2.3, k.FgSecondary)
		text(ctx, secCorner, k.SecondaryShift, sx+0.6, y+1.0+capHeight(secCorner), canvas.Left)
	}
	if sec != nil && k.SecondaryChar != "" {
		secBase := face(sec, 3.1, k.FgSecondary)
		text(ctx, secBase, k.SecondaryChar, x+keySize-1.1, y+0.9+capHeight(secBase), canvas.Right)
	}

	ag := face(pri, 2.2, k.FgCorner)
	ax := x + keySize - 1.1
	if sec != nil && k.SecondaryAltGr != "" {
		secAg := face(sec, 2.2, k.FgSecondary)
		ax -= text(ctx, secAg, k.SecondaryAltGr, ax, y+keySize-1.0, canvas.Right) + 0.5
	}
	text(ctx, ag, k.AltGr, ax, y+keySize-1.0, canvas.Right)
}

func drawBonus(ctx *canvas.Context, f *sheetFonts, d *Design, y float64) float64 {
	text(ctx, face(f.inter, 2.6, mutedCol), "Bonus stickers", margin, y-4, canvas.Left)
	k := d.Keys[0]

	// Barra espaciadora: "espacio" en los idiomas del cliente.
	spaceW := 100.0
	fillRect(ctx, margin, y, spaceW, keySize, 2.2, k.Bg)
	outline(ctx, margin, y, spaceW, keySize, 2.2)
	parts := []struct {
		s   string
		fam *canvas.FontFamily
	}{{spaceWord[d.PrimaryAlphabet], f.primary}}
	if d.SecondaryAlphabet != "" && spaceWord[d.SecondaryAlphabet] != "" && spaceWord[d.SecondaryAlphabet] != parts[0].s {
		parts = append(parts, struct {
			s   string
			fam *canvas.FontFamily
		}{"·", f.interB}, struct {
			s   string
			fam *canvas.FontFamily
		}{spaceWord[d.SecondaryAlphabet], f.familyFor(d, d.SecondaryAlphabet)})
	}
	total, gap := 0.0, 2.0
	for i, p := range parts {
		total += face(p.fam, 3.4, k.FgPrimary).TextWidth(p.s)
		if i > 0 {
			total += gap
		}
	}
	px := margin + (spaceW-total)/2
	for _, p := range parts {
		fc := face(p.fam, 3.4, k.FgPrimary)
		px += text(ctx, fc, p.s, px, y+keySize/2+capHeight(fc)/2, canvas.Left) + gap
	}
	text(ctx, face(f.interB, 2.0, k.FgCorner), "leprintcraft.com", margin+spaceW-2.4, y+keySize-1.8, canvas.Right)

	// Tecla L·P·C (favicon) como sticker de marca.
	logoX, logoS := margin+spaceW+8, 28.0
	drawLogo(ctx, logoX, y, logoS)
	outline(ctx, logoX, y, logoS, logoS, logoS*0.145)

	// "Estoy aprendiendo…" en el idioma que el cliente aprende (el principal).
	phrase, ok := learningPhrase[d.PrimaryAlphabet]
	if ok {
		ly := y + keySize + 6
		big := face(f.primary, 6.0, creamCol)
		small := face(f.inter, 2.4, "#c9d3c3")
		w := big.TextWidth(phrase[0]) + 12
		if w < 62 {
			w = 62
		}
		h := 19.0
		if phrase[1] == "" {
			h = 15
		}
		fillRect(ctx, margin, ly, w, h, 4, brandGrn)
		outline(ctx, margin, ly, w, h, 4)
		text(ctx, big, phrase[0], margin+6, ly+3+capHeight(big), canvas.Left)
		text(ctx, small, phrase[1], margin+6, ly+h-3.2, canvas.Left)
		return ly + h
	}
	return y + logoS
}

// drawLogo dibuja logo_leprintcraft.svg (110×110) en un cuadrado de lado s.
func drawLogo(ctx *canvas.Context, x, y, s float64) {
	k := s / 110
	ctx.Push()
	ctx.ComposeView(canvas.Identity.Translate(x, top(y)).Scale(k, -k))
	ctx.SetStrokeColor(canvas.Transparent)
	ctx.SetFillColor(canvas.Hex("#050504"))
	ctx.DrawPath(0, 0, canvas.RoundedRectangle(110, 110, 16))
	ctx.SetFillColor(canvas.Hex("#2c2b26"))
	ctx.DrawPath(5, 4, canvas.RoundedRectangle(100, 96, 13))
	glyph := func(d string, m canvas.Matrix, fill string, stroke float64) {
		p := canvas.MustParseSVGPath(d).Transform(m)
		ctx.SetFillColor(canvas.Hex(fill))
		if stroke > 0 {
			ctx.SetStrokeColor(canvas.Hex(fill))
			ctx.SetStrokeWidth(stroke)
		} else {
			ctx.SetStrokeColor(canvas.Transparent)
		}
		ctx.DrawPath(0, 0, p)
	}
	glyph(logoPathL, canvas.Identity.Translate(-24.8, -22.7).Scale(3.69, 3.69), "#f1f5ec", 0.35*3.69)
	glyph(logoPathP, canvas.Identity.Translate(6.75, 6.18).Scale(0.27, 0.27), "#f1f5ec", 0)
	glyph(logoPathC, canvas.Identity, "#6fd19a", 1.2)
	ctx.Pop()
}

func drawSteps(ctx *canvas.Context, f *sheetFonts, y float64) {
	steps := [][2]string{
		{"Print", "A4 sticker paper, at 100% (Actual size). Check the 50 mm bar."},
		{"Cut", "Long straight lines first, then each key. A ruler and a cutter make it faster."},
		{"Stick", "Clean the keys, peel each sticker and press it on, starting with the number row."},
	}
	colW := (pageW - 2*margin - 12) / 3
	for i, s := range steps {
		x := margin + float64(i)*(colW+6)
		ctx.SetFillColor(canvas.Hex(brandGrn))
		ctx.SetStrokeColor(canvas.Transparent)
		ctx.DrawPath(x+3, top(y+3), canvas.Circle(3))
		num := face(f.interB, 3.0, creamCol)
		text(ctx, num, fmt.Sprint(i+1), x+3, y+3+capHeight(num)/2, canvas.Center)
		tx := x + 8.4
		title := face(f.interB, 2.8, inkColor)
		text(ctx, title, s[0], tx, y+capHeight(title)+0.4, canvas.Left)
		body := face(f.inter, 2.5, mutedCol)
		box := canvas.NewTextBox(body, s[1], colW-8.4, 0, canvas.Left, canvas.Top, nil)
		ctx.DrawText(tx, top(y+4.6), box)
	}
}

func drawFooter(ctx *canvas.Context, f *sheetFonts) {
	y := pageH - margin - 2
	site := face(f.inter, 2.4, mutedCol)
	sw := text(ctx, site, "leprintcraft.com", margin, y, canvas.Left)
	siteLinks = append(siteLinks, linkRect(margin, y, sw, site))

	// Marca madre, pequeña: "Drio" claro + "Cloud" ámbar sobre azul marino.
	drio, cloud := face(f.inter, 2.2, "#DCE3F7"), face(f.inter, 2.2, "#F5B83D")
	w := drio.TextWidth("Drio") + 0.6 + cloud.TextWidth("Cloud") + 3.2
	x := pageW - margin - w
	fillRect(ctx, x, y-3.4, w, 4.8, 1, "#24335f")
	tx := x + 1.6
	tx += text(ctx, drio, "Drio", tx, y, canvas.Left) + 0.6
	text(ctx, cloud, "Cloud", tx, y, canvas.Left)
}

const siteURL = "https://leprintcraft.com"

// siteLinks: zonas clicables de la hoja que se está generando.
var siteLinks []canvas.Rect

// linkRect: rectángulo que cubre un texto dibujado con su línea base en y (mm desde arriba).
func linkRect(x, baseline, w float64, fc *canvas.FontFace) canvas.Rect {
	m := fc.Metrics()
	return canvas.Rect{X0: x - 0.5, Y0: top(baseline + m.Descent + 0.5), X1: x + w + 0.5, Y1: top(baseline - m.Ascent - 0.3)}
}
