// Comando aggiorna: rifa' templates.json interrogando memegen e imgflip.
//
//	go run ./cmd/aggiorna
//
// memegen (MIT) da' l'elenco dei template, quante righe vuole ognuno e i testi
// d'esempio; imgflip da' l'ordine di popolarita' degli ultimi trenta giorni,
// che serve solo a decidere chi finisce in cima alla lista.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"image"
	"image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	xdraw "golang.org/x/image/draw"
	"gopkg.in/yaml.v3"
)

const (
	urlMemegen  = "https://api.memegen.link/templates"
	urlImgflip  = "https://api.imgflip.com/get_memes"
	uscita      = "templates.json"
	cartellaImg = "immagini"
	urlConfig   = "https://raw.githubusercontent.com/jacebrowning/memegen/main/templates/%s/config.yml"

	// Le immagini che finiscono nel binario vengono rimpicciolite: a piena
	// risoluzione pesano dieci volte tanto e un meme non ci guadagna niente.
	latoMax = 700
	qualita = 82
)

type vocememegen struct {
	ID      string   `json:"id"`
	Nome    string   `json:"name"`
	Righe   int      `json:"lines"`
	Blank   string   `json:"blank"`
	Fonte   string   `json:"source"`
	Chiavi  []string `json:"keywords"`
	Esempio struct {
		Testo []string `json:"text"`
	} `json:"example"`
}

// Il config.yml del repo memegen dice dove va scritta ogni riga. L'API non lo
// espone, ma senza queste coordinate i template a riquadri (Distracted
// Boyfriend, Running Away Balloon, Left Exit 12) sono inutilizzabili: il testo
// finirebbe centrato sull'immagine invece che nel riquadro giusto.
type configYML struct {
	Text []struct {
		Style   string  `yaml:"style"`
		Color   string  `yaml:"color"`
		AnchorX float64 `yaml:"anchor_x"`
		AnchorY float64 `yaml:"anchor_y"`
		Angle   float64 `yaml:"angle"`
		ScaleX  float64 `yaml:"scale_x"`
		ScaleY  float64 `yaml:"scale_y"`
		Align   string  `yaml:"align"`
	} `yaml:"text"`
}

// Le stesse strutture del programma principale, ripetute qui perche' i due
// comandi non condividono un pacchetto.
type frase struct {
	Etichetta   string `json:"etichetta"`
	Placeholder string `json:"placeholder"`

	// Il riquadro in cui va la scritta, in frazioni del lato dell'immagine:
	// X e Y sono l'angolo in alto a sinistra, L e A larghezza e altezza.
	X       float64 `json:"x"`
	Y       float64 `json:"y"`
	L       float64 `json:"l"`
	A       float64 `json:"a"`
	Angolo  float64 `json:"angolo,omitempty"`
	Colore  string  `json:"colore,omitempty"`
	Allinea string  `json:"allinea,omitempty"`
	Stile   string  `json:"stile,omitempty"`
}

type template struct {
	Slug     string   `json:"slug"`
	Nome     string   `json:"nome"`
	URL      string   `json:"url"`
	Fonte    string   `json:"fonte,omitempty"`
	Chiavi   []string `json:"chiavi,omitempty"`
	Popolare bool     `json:"popolare,omitempty"`
	Incluso  bool     `json:"incluso,omitempty"`
	Frasi    []frase  `json:"frasi"`

	// Le parole con cui si cerca il meme senza saperne il nome, da
	// etichette.json.
	Oggetti     []string           `json:"oggetti,omitempty"`
	Scena       []string           `json:"scena,omitempty"`
	Significato []string           `json:"significato,omitempty"`
	Situazioni  []string           `json:"situazioni,omitempty"`
	Mood        map[string]float64 `json:"mood,omitempty"`
	Sinonimi    []string           `json:"sinonimi,omitempty"`
}

func main() {
	quante := flag.Int("embed", 100, "quante immagini, dalla piu' usata in giu', finiscono nel binario")
	flag.Parse()

	var elenco []vocememegen
	if err := scarica(urlMemegen, &elenco); err != nil {
		esci(err)
	}

	var risposta struct {
		Data struct {
			Memes []struct {
				Nome string `json:"name"`
			} `json:"memes"`
		} `json:"data"`
	}
	if err := scarica(urlImgflip, &risposta); err != nil {
		esci(err)
	}

	classifica := make([]string, 0, len(risposta.Data.Memes))
	for _, m := range risposta.Data.Memes {
		classifica = append(classifica, m.Nome)
	}
	rango := accoppia(elenco, classifica)

	elenco = deduplica(elenco)
	cfg := riquadri(elenco)

	var out []template
	for _, v := range elenco {
		if v.Righe < 1 || v.Blank == "" {
			continue
		}
		_, popolare := rango[v.ID]
		out = append(out, template{
			Slug: v.ID, Nome: v.Nome, URL: v.Blank, Fonte: v.Fonte,
			Chiavi: v.Chiavi, Popolare: popolare, Frasi: frasi(v, cfg[v.ID]),
		})
	}

	// Prima i template che imgflip vede girare, nel suo stesso ordine; poi
	// tutti gli altri in ordine alfabetico.
	sort.SliceStable(out, func(a, b int) bool {
		ra, oka := rango[out[a].Slug]
		rb, okb := rango[out[b].Slug]
		if oka != okb {
			return oka
		}
		if oka && okb {
			return ra < rb
		}
		return out[a].Nome < out[b].Nome
	})

	if *quante > len(out) {
		*quante = len(out)
	}
	for i := range out[:*quante] {
		out[i].Incluso = true
	}
	if err := scaricaImmagini(out[:*quante]); err != nil {
		esci(err)
	}
	etichetta(out)

	f, err := os.Create(uscita)
	if err != nil {
		esci(err)
	}
	defer f.Close()
	enc := json.NewEncoder(f)
	enc.SetIndent("", "  ")
	if err := enc.Encode(out); err != nil {
		esci(err)
	}

	fmt.Printf("%s: %d template, %d riconosciuti da imgflip, %d immagini nel binario\n",
		uscita, len(out), len(rango), *quante)
}

// scaricaImmagini rifa' da zero la cartella che finisce dentro il binario: se
// un template esce dalla classifica la sua immagine non deve restare li' a
// gonfiare l'eseguibile.
func scaricaImmagini(elenco []template) error {
	if err := os.RemoveAll(cartellaImg); err != nil {
		return err
	}
	if err := os.MkdirAll(cartellaImg, 0o755); err != nil {
		return err
	}
	c := &http.Client{Timeout: 60 * time.Second}
	var byte64 int64
	for i, t := range elenco {
		n, err := scaricaUna(c, t.URL, filepath.Join(cartellaImg, t.Slug+".jpg"))
		if err != nil {
			return fmt.Errorf("%s: %w", t.Slug, err)
		}
		byte64 += n
		fmt.Printf("\r  %d/%d  %.1f MB", i+1, len(elenco), float64(byte64)/1024/1024)
	}
	fmt.Println()
	return nil
}

func scaricaUna(c *http.Client, url, dest string) (int64, error) {
	r, err := c.Get(url)
	if err != nil {
		return 0, err
	}
	defer r.Body.Close()
	if r.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("%s", r.Status)
	}
	img, _, err := image.Decode(r.Body)
	if err != nil {
		return 0, err
	}

	f, err := os.Create(dest)
	if err != nil {
		return 0, err
	}
	defer f.Close()
	if err := jpeg.Encode(f, rimpicciolisci(img), &jpeg.Options{Quality: qualita}); err != nil {
		return 0, err
	}
	st, err := f.Stat()
	if err != nil {
		return 0, err
	}
	return st.Size(), nil
}

// rimpicciolisci riporta il lato lungo a latoMax, lasciando stare le immagini
// gia' piccole.
func rimpicciolisci(img image.Image) image.Image {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	if w <= latoMax && h <= latoMax {
		return img
	}
	if w > h {
		h, w = h*latoMax/w, latoMax
	} else {
		w, h = w*latoMax/h, latoMax
	}
	out := image.NewRGBA(image.Rect(0, 0, w, h))
	xdraw.CatmullRom.Scale(out, out.Bounds(), img, b, xdraw.Over, nil)
	return out
}

// deduplica toglie gli id ripetuti: memegen ne ha qualcuno (db, rollsafe,
// stonks) e sono la stessa immagine dichiarata due volte. Si tiene la voce con
// piu' informazioni, cioe' quella che dichiara la fonte.
func deduplica(elenco []vocememegen) []vocememegen {
	visto := map[string]int{}
	var out []vocememegen
	for _, v := range elenco {
		i, gia := visto[v.ID]
		if !gia {
			visto[v.ID] = len(out)
			out = append(out, v)
			continue
		}
		if out[i].Fonte == "" && v.Fonte != "" {
			out[i] = v
		}
	}
	return out
}

// accoppia dice, per ogni slug di memegen, in che posizione sta nella
// classifica di imgflip. I due archivi chiamano gli stessi meme in modi
// diversi ("Drake Hotline Bling" contro "Drakeposting"), percio' dopo il nome
// identico si prova la sottostringa e le parole chiave, ma solo quando la
// corrispondenza e' una sola: un accostamento sbagliato e' peggio di un meme
// che resta in fondo alla lista.
func accoppia(elenco []vocememegen, classifica []string) map[string]int {
	rango := map[string]int{}
	preso := map[string]bool{}

	for pos, nome := range classifica {
		q := chiave(nome)
		var candidati []string

		for _, v := range elenco {
			if chiave(v.Nome) == q {
				candidati = []string{v.ID}
				break
			}
		}
		if len(candidati) == 0 {
			for _, v := range elenco {
				n := chiave(v.Nome)
				if strings.Contains(n, q) || strings.Contains(q, n) {
					candidati = append(candidati, v.ID)
				}
			}
		}
		if len(candidati) == 0 {
			for _, v := range elenco {
				for _, w := range v.Chiavi {
					if chiave(w) == q {
						candidati = append(candidati, v.ID)
					}
				}
			}
		}

		if len(candidati) != 1 || preso[candidati[0]] {
			continue
		}
		rango[candidati[0]] = pos
		preso[candidati[0]] = true
	}
	return rango
}

// frasi costruisce le righe che il template si aspetta. L'etichetta e' un
// numero, perche' con duecento template non si scrivono a mano; il testo
// d'esempio di memegen fa da placeholder quando c'e'.
func frasi(v vocememegen, cfg configYML) []frase {
	righe := v.Righe
	if n := len(cfg.Text); n > 0 && n < righe {
		righe = n
	}

	out := make([]frase, righe)
	for i := range out {
		out[i] = frase{Etichetta: fmt.Sprintf("line %d", i+1)}
		if i < len(v.Esempio.Testo) {
			out[i].Placeholder = strings.ToLower(strings.TrimSpace(v.Esempio.Testo[i]))
		}

		if i < len(cfg.Text) {
			c := cfg.Text[i]
			out[i].X, out[i].Y = c.AnchorX, c.AnchorY
			out[i].L, out[i].A = c.ScaleX, c.ScaleY
			out[i].Angolo, out[i].Colore = c.Angle, c.Color
			out[i].Allinea, out[i].Stile = c.Align, c.Style
			continue
		}
		// Senza riquadro dichiarato si torna alla vecchia regola: la prima in
		// cima, l'ultima in fondo, le altre spaziate in mezzo.
		q := 0.0
		if righe > 1 {
			q = float64(i) / float64(righe-1)
		}
		out[i].X, out[i].L = 0, 1
		out[i].Y, out[i].A = q*0.8, 0.2
		out[i].Colore, out[i].Allinea, out[i].Stile = "white", "center", "upper"
	}
	return out
}

// riquadri scarica i config.yml, che stanno solo nel repo. Sono duecento file
// piccoli: si prendono in parallelo, ma senza esagerare per non martellare
// GitHub.
func riquadri(elenco []vocememegen) map[string]configYML {
	type esito struct {
		id  string
		cfg configYML
	}
	lavori := make(chan string)
	esiti := make(chan esito)

	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c := &http.Client{Timeout: 30 * time.Second}
			for id := range lavori {
				var cfg configYML
				r, err := c.Get(fmt.Sprintf(urlConfig, id))
				if err == nil {
					if r.StatusCode == http.StatusOK {
						b, _ := io.ReadAll(r.Body)
						yaml.Unmarshal(b, &cfg)
					}
					r.Body.Close()
				}
				esiti <- esito{id, cfg}
			}
		}()
	}
	go func() {
		for _, v := range elenco {
			lavori <- v.ID
		}
		close(lavori)
		wg.Wait()
		close(esiti)
	}()

	out := map[string]configYML{}
	var fatti, conBox int
	for e := range esiti {
		out[e.id] = e.cfg
		fatti++
		if len(e.cfg.Text) > 0 {
			conBox++
		}
		fmt.Printf("\r  riquadri %d/%d (%d trovati)", fatti, len(elenco), conBox)
	}
	fmt.Println()
	return out
}

var nonLettere = regexp.MustCompile(`[^a-z0-9]+`)

func chiave(s string) string {
	return nonLettere.ReplaceAllString(strings.ToLower(s), "")
}

func scarica(url string, in any) error {
	c := &http.Client{Timeout: 30 * time.Second}
	r, err := c.Get(url)
	if err != nil {
		return err
	}
	defer r.Body.Close()
	if r.StatusCode != http.StatusOK {
		return fmt.Errorf("%s: %s", url, r.Status)
	}
	return json.NewDecoder(r.Body).Decode(in)
}

func esci(err error) {
	fmt.Fprintln(os.Stderr, "error:", err)
	os.Exit(1)
}
