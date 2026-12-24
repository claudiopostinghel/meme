package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/fogleman/gg"
	"github.com/golang/freetype/truetype"
)

// Il contorno si ottiene ridisegnando la stessa scritta lungo un cerchietto,
// come fa il comando originale; il raggio pero' segue la dimensione del testo,
// perche' nei riquadri piccoli tre pixel fissi mangerebbero le lettere.
const (
	interlinea = 1.4
	corpoMax   = 85.0
	corpoMin   = 8.0
)

// genera scrive il PNG e restituisce il percorso del file.
func genera(t Template, valori []string) (string, error) {
	if err := scaricaImg(t); err != nil {
		return "", err
	}
	img, err := carica(t.Slug)
	if err != nil {
		return "", err
	}

	ctx := gg.NewContextForImage(img)
	larg, alt := float64(ctx.Width()), float64(ctx.Height())

	for i, f := range t.Frasi {
		if i >= len(valori) {
			break
		}
		testo := applicaStile(strings.TrimSpace(valori[i]), f.Stile)
		if testo == "" {
			continue
		}
		scrivi(ctx, testo, f, larg, alt)
	}

	// Nel terminale il PNG va su disco (uscita.go), nel browser alla pagina
	// (web_js.go): quello che torna e' il nome da mostrare.
	return salva(ctx, nomeFile(t.Slug))
}

// scrivi mette una riga dentro il suo riquadro: prima il contorno, poi il
// testo. Le coordinate del riquadro sono frazioni del lato dell'immagine,
// percio' valgono uguali su qualunque dimensione.
func scrivi(ctx *gg.Context, testo string, f Frase, larg, alt float64) {
	bx, by := f.X*larg, f.Y*alt
	bl, ba := f.L*larg, f.A*alt
	if bl <= 0 || ba <= 0 {
		return
	}

	dim := corpo(ctx, testo, bl, ba)

	// Dove si appoggia il testo dentro il riquadro.
	x, ancoraX, allinea := bx+bl/2, 0.5, gg.AlignCenter
	switch f.Allinea {
	case "left":
		x, ancoraX, allinea = bx, 0, gg.AlignLeft
	case "right":
		x, ancoraX, allinea = bx+bl, 1, gg.AlignRight
	}
	y := by + ba/2

	ctx.Push()
	defer ctx.Pop()
	if f.Angolo != 0 {
		// memegen conta gli angoli in senso antiorario, gg in senso orario.
		ctx.RotateAbout(gg.Radians(-f.Angolo), bx+bl/2, y)
	}

	raggio := dim / 22
	if raggio < 1 {
		raggio = 1
	}
	ctx.SetHexColor(contorno(f.Colore))
	for a := 0.0; a < 2*math.Pi; a += 0.35 {
		ctx.DrawStringWrapped(testo,
			x+math.Sin(a)*raggio, y+math.Cos(a)*raggio,
			ancoraX, 0.5, bl, interlinea, allinea)
	}

	ctx.SetHexColor(esadecimale(f.Colore))
	ctx.DrawStringWrapped(testo, x, y, ancoraX, 0.5, bl, interlinea, allinea)
}

// corpo sceglie la dimensione piu' grande con cui il testo, andando a capo da
// solo, sta ancora dentro il riquadro, e la lascia montata sul contesto.
func corpo(ctx *gg.Context, testo string, largh, alt float64) float64 {
	dim := corpoMin
	for d := corpoMax; d > corpoMin; d-- {
		if err := faccia(ctx, d); err != nil {
			return d
		}
		righe := ctx.WordWrap(testo, largh)

		var maxL float64
		for _, r := range righe {
			// MeasureString da' l'altezza dei glifi disegnati, che per una riga
			// senza lettere basse e' molto meno dello spazio che occupa: per
			// l'ingombro verticale ci vuole l'altezza del font.
			if l, _ := ctx.MeasureString(r); l > maxL {
				maxL = l
			}
		}
		if maxL <= largh && ctx.FontHeight()*interlinea*float64(len(righe)) <= alt {
			return d
		}
		dim = d
	}
	faccia(ctx, dim)
	return dim
}

// applicaStile rende il testo come lo vuole il template: quasi tutti gridano in
// maiuscolo, qualcuno alterna le lettere per fare il verso a chi parla.
func applicaStile(s, stile string) string {
	switch stile {
	case "upper":
		return strings.ToUpper(s)
	case "lower":
		return strings.ToLower(s)
	case "mock":
		var b strings.Builder
		alto := false
		for _, r := range s {
			if unicode.IsLetter(r) {
				if alto {
					b.WriteRune(unicode.ToUpper(r))
				} else {
					b.WriteRune(unicode.ToLower(r))
				}
				alto = !alto
				continue
			}
			b.WriteRune(r)
		}
		return b.String()
	}
	return s
}

// I config.yml di memegen scrivono il colore o in esadecimale o col nome CSS,
// che PIL sa leggere e gg no: passato com'e' a SetHexColor diventa nero, e col
// contorno nero addosso la riga si mangia da sola. I nomi che compaiono nel
// catalogo li traduciamo qui.
var coloriCSS = map[string]string{
	"white":         "#FFFFFF",
	"black":         "#000000",
	"khaki":         "#F0E68C",
	"palegoldenrod": "#EEE8AA",
	"maroon":        "#800000",
}

// esadecimale traduce i colori come li scrive memegen. Quello che non e' ne'
// un nome noto ne' un esadecimale valido diventa bianco: e' il colore di gran
// lunga piu' comune, ed e' comunque meglio di un nero che non si legge.
func esadecimale(c string) string {
	if c == "" {
		return "#FFFFFF"
	}
	if e, ok := coloriCSS[strings.ToLower(c)]; ok {
		return e
	}
	if l := len(c); (l == 4 || l == 7) && c[0] == '#' {
		if _, err := strconv.ParseUint(c[1:], 16, 32); err == nil {
			return c
		}
	}
	return "#FFFFFF"
}

// contorno e' il colore del bordo: chiaro dietro un testo scuro, scuro dietro
// un testo chiaro, cosi' la scritta si stacca comunque dallo sfondo.
func contorno(c string) string {
	if chiaro(esadecimale(c)) {
		return "#000"
	}
	return "#FFF"
}

func chiaro(esa string) bool {
	var r, g, b int
	switch len(esa) {
	case 4:
		fmt.Sscanf(esa, "#%1x%1x%1x", &r, &g, &b)
		r, g, b = r*17, g*17, b*17
	case 7:
		fmt.Sscanf(esa, "#%02x%02x%02x", &r, &g, &b)
	default:
		return true
	}
	return float64(r)*0.299+float64(g)*0.587+float64(b)*0.114 > 128
}

// faccia monta il carattere alla dimensione chiesta (vedi caricaFont): quello
// che cambia a ogni giro e' solo la dimensione.
func faccia(ctx *gg.Context, dim float64) error {
	ctx.SetFontFace(truetype.NewFace(caricaFont(), &truetype.Options{Size: dim}))
	return nil
}

func nomeFile(slug string) string {
	return fmt.Sprintf("meme-%s-%s.png", slug, time.Now().Format("20060102-150405"))
}
