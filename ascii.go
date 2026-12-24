package main

import (
	"fmt"
	"image"
	_ "image/jpeg"
	"math"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// Un carattere a mezzo blocco copre due pixel verticali: il colore di primo
// piano disegna quello sopra, lo sfondo quello sotto. E' il modo piu' denso di
// mostrare un'immagine in un terminale senza uscire dal testo.
const mezzoBlocco = "▀"

var (
	cacheImg  = map[string]image.Image{}
	cacheArte = map[string][]string{}
	cachePx   = map[string][]rgb{}

	// I fotogrammi coi riquadri sono sedici per riga di testo e valgono solo
	// per il meme che si sta scrivendo adesso: stanno per conto loro e si
	// buttano appena si cambia meme o dimensione, invece di accumularsi in
	// cacheArte per tutta la sessione.
	cacheFrame  = map[string][]string{}
	frameChiave string
)

func carica(slug string) (image.Image, error) {
	if img, ok := cacheImg[slug]; ok {
		return img, nil
	}
	f, err := apriImg(slug)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	img, _, err := image.Decode(f)
	if err != nil {
		return nil, err
	}
	cacheImg[slug] = img
	return img, nil
}

// riquadro e' il posto dove finira' una riga di testo, nelle stesse frazioni
// del lato che usa Frase. Serve solo a marcarlo sull'anteprima.
type riquadro struct {
	X, Y, L, A float64
	acceso     bool // la riga che si sta scrivendo adesso
}

// anteprima rende il template come righe di testo colorato, il piu' grandi
// possibile dentro cols x rows, mantenendo le proporzioni.
func anteprima(slug string, cols, rows int) []string {
	return anteprimaMarcata(slug, cols, rows, nil, 0)
}

// anteprimaMarcata e' l'anteprima con i riquadri del testo evidenziati sopra:
// senza, quando si scrive non si sa dove andra' a finire quello che si scrive.
// Il passo e' il fotogramma del respiro del riquadro acceso: cambia solo
// quello, quindi entra nella chiave della cache insieme al resto.
func anteprimaMarcata(slug string, cols, rows int, rq []riquadro, passo int) []string {
	if cols < 4 || rows < 2 {
		return nil
	}
	dove, chiave := cacheArte, fmt.Sprintf("%s|%d|%d", slug, cols, rows)
	if len(rq) > 0 {
		if frameChiave != chiave {
			cacheFrame, frameChiave = map[string][]string{}, chiave
		}
		dove = cacheFrame
	}
	chiave += "|" + firma(rq, passo)
	if righe, ok := dove[chiave]; ok {
		return righe
	}

	img, err := carica(slug)
	if err != nil {
		return []string{"(no preview)"}
	}
	b := img.Bounds()
	iw, ih := b.Dx(), b.Dy()

	// I pixel campionati sono quadrati: una cella e' larga 1 pixel e alta 2.
	hpx := rows * 2
	wpx := int(math.Round(float64(hpx) * float64(iw) / float64(ih)))
	if wpx > cols {
		wpx = cols
		hpx = int(math.Round(float64(wpx) * float64(ih) / float64(iw)))
		if hpx%2 == 1 {
			hpx--
		}
	}
	if wpx < 2 || hpx < 2 {
		return nil
	}

	// I pixel ridotti non dipendono dai riquadri: si rifanno una volta per
	// dimensione, non a ogni fotogramma dell'animazione.
	chiavePx := fmt.Sprintf("%s|%d|%d", slug, wpx, hpx)
	base, ok := cachePx[chiavePx]
	if !ok {
		base = riduci(img, wpx, hpx)
		cachePx[chiavePx] = base
	}
	px := make([]rgb, len(base))
	copy(px, base)
	marca(px, wpx, hpx, rq, passo)
	righe := make([]string, 0, hpx/2)
	var sb strings.Builder
	for y := 0; y < hpx; y += 2 {
		sb.Reset()
		for x := 0; x < wpx; x++ {
			sopra := px[y*wpx+x]
			sotto := px[(y+1)*wpx+x]
			st := lipgloss.NewStyle().
				Foreground(lipgloss.Color(esa(sopra))).
				Background(lipgloss.Color(esa(sotto)))
			sb.WriteString(st.Render(mezzoBlocco))
		}
		righe = append(righe, sb.String())
	}
	dove[chiave] = righe
	return righe
}

type rgb [3]float64

func esa(c rgb) string {
	return fmt.Sprintf("#%02x%02x%02x", uint8(c[0]), uint8(c[1]), uint8(c[2]))
}

// riduci scala l'immagine facendo la media dei pixel sorgente che finiscono in
// ogni pixel di destinazione: su una riduzione forte rende molto meglio del
// prendere un pixel a caso.
func riduci(img image.Image, w, h int) []rgb {
	b := img.Bounds()
	iw, ih := b.Dx(), b.Dy()
	out := make([]rgb, w*h)

	for y := 0; y < h; y++ {
		y0 := b.Min.Y + y*ih/h
		y1 := b.Min.Y + (y+1)*ih/h
		if y1 <= y0 {
			y1 = y0 + 1
		}
		for x := 0; x < w; x++ {
			x0 := b.Min.X + x*iw/w
			x1 := b.Min.X + (x+1)*iw/w
			if x1 <= x0 {
				x1 = x0 + 1
			}
			var sr, sg, sb, n float64
			for yy := y0; yy < y1; yy++ {
				for xx := x0; xx < x1; xx++ {
					r, g, bl, _ := img.At(xx, yy).RGBA()
					sr += float64(r >> 8)
					sg += float64(g >> 8)
					sb += float64(bl >> 8)
					n++
				}
			}
			out[y*w+x] = rgb{sr / n, sg / n, sb / n}
		}
	}
	return out
}

// La tinta dei riquadri: quella accesa e' l'accento del tema, quella spenta un
// grigio che si vede appena. Sono rgb e non lipgloss.Color perche' vanno
// mescolate coi pixel prima che diventino caratteri.
var (
	tintaAccesa = rgb{180, 140, 242}
	tintaSpenta = rgb{152, 140, 178}
)

// Quanto la tinta copre il pixel: il bordo molto, il dentro quel tanto che
// basta a leggere il riquadro come una macchia, senza nascondere l'immagine.
// Il riquadro acceso respira fra il minimo e il massimo.
const (
	dentroAccesoMin = 0.12
	dentroAccesoMax = 0.60
	bordoAccesoMin  = 0.40
	bordoAccesoMax  = 1.00
	dentroSpento    = 0.10
	bordoSpento     = 0.52

	// Un giro di respiro: a un battito ogni 90ms fa poco piu' di un secondo.
	passiRespiro = 14
)

// respiro va da 0 a 1 e torna, con la sinusoide: la salita e la discesa
// rallentano agli estremi, che e' quello che rende il pulsare organico invece
// che una luce che si accende e si spegne.
func respiro(passo int) float64 { return respiroSu(passo, passiRespiro) }

// respiroSu e' lo stesso giro su un numero di passi qualunque: lo usa anche
// l'onda di colore del titolo, che ha un ritmo suo.
func respiroSu(passo, passi int) float64 {
	a := 2 * math.Pi * float64(((passo%passi)+passi)%passi) / float64(passi)
	return 0.5 - 0.5*math.Cos(a)
}

func firma(rq []riquadro, passo int) string {
	if len(rq) == 0 {
		return ""
	}
	acceso := -1
	for i, r := range rq {
		if r.acceso {
			acceso = i
		}
	}
	if acceso < 0 {
		passo = 0
	}
	return fmt.Sprintf("%d.%d.%d", len(rq), acceso, ((passo%passiRespiro)+passiRespiro)%passiRespiro)
}

func mescola(c, t rgb, q float64) rgb {
	return rgb{
		c[0] + (t[0]-c[0])*q,
		c[1] + (t[1]-c[1])*q,
		c[2] + (t[2]-c[2])*q,
	}
}

// marca sporca i pixel dentro ogni riquadro, prima che diventino caratteri.
// La rotazione della frase non e' considerata: il riquadro girato lo si
// disegnerebbe a scalini, e per dire "il testo va qui" basta il rettangolo.
func marca(px []rgb, w, h int, rq []riquadro, passo int) {
	r0 := respiro(passo)
	for _, r := range rq {
		x0, x1 := scala(r.X, w), scala(r.X+r.L, w)
		y0, y1 := scala(r.Y, h), scala(r.Y+r.A, h)
		// Un riquadro schiacciato a niente non si vedrebbe: gli si da' almeno
		// un pixel, cosi' anche le righe sottili restano indicate.
		if x1 <= x0 {
			x1 = x0 + 1
		}
		if y1 <= y0 {
			y1 = y0 + 1
		}
		tinta, dentro, bordo := tintaSpenta, dentroSpento, bordoSpento
		if r.acceso {
			tinta = tintaAccesa
			dentro = dentroAccesoMin + (dentroAccesoMax-dentroAccesoMin)*r0
			bordo = bordoAccesoMin + (bordoAccesoMax-bordoAccesoMin)*r0
		}
		for y := y0; y < y1 && y < h; y++ {
			for x := x0; x < x1 && x < w; x++ {
				q := dentro
				if x == x0 || x == x1-1 || y == y0 || y == y1-1 {
					q = bordo
				}
				px[y*w+x] = mescola(px[y*w+x], tinta, q)
			}
		}
	}
}

func scala(f float64, n int) int {
	v := int(math.Round(f * float64(n)))
	if v < 0 {
		return 0
	}
	if v > n {
		return n
	}
	return v
}
