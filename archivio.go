package main

import (
	_ "embed"
	"encoding/json"
	"io"
	"strings"
)

// Il catalogo viene da memegen (MIT) ed e' rigenerato da `go run ./cmd/aggiorna`.
// Qui dentro ci sono solo i dati: le immagini si scaricano alla prima volta che
// servono e restano nella cartella cache dell'utente.
//
//go:embed templates.json
var catalogo []byte

// Frase e' una delle righe di testo che un template si aspetta, con il
// riquadro in cui va scritta. Le coordinate sono frazioni del lato
// dell'immagine (X e Y l'angolo in alto a sinistra, L e A larghezza e altezza)
// e vengono dai config.yml di memegen: senza, i template a riquadri come
// Distracted Boyfriend avrebbero il testo nel posto sbagliato.
type Frase struct {
	Etichetta   string `json:"etichetta"`
	Placeholder string `json:"placeholder"`

	X       float64 `json:"x"`
	Y       float64 `json:"y"`
	L       float64 `json:"l"`
	A       float64 `json:"a"`
	Angolo  float64 `json:"angolo"`
	Colore  string  `json:"colore"`
	Allinea string  `json:"allinea"`
	Stile   string  `json:"stile"`
}

type Template struct {
	Slug     string   `json:"slug"`
	Nome     string   `json:"nome"`
	URL      string   `json:"url"`
	Fonte    string   `json:"fonte"`
	Chiavi   []string `json:"chiavi"`
	Popolare bool     `json:"popolare"`
	Incluso  bool     `json:"incluso"`
	Frasi    []Frase  `json:"frasi"`

	// Le parole con cui si trova il meme senza ricordarne il nome: cosa si
	// vede dentro, chi fa cosa, a cosa serve, che umore porta (con quanta
	// forza), e i modi alternativi di chiamarlo. Vengono da etichette.json.
	Oggetti     []string           `json:"oggetti"`
	Scena       []string           `json:"scena"`
	Significato []string           `json:"significato"`
	Situazioni  []string           `json:"situazioni"`
	Mood        map[string]float64 `json:"mood"`
	Sinonimi    []string           `json:"sinonimi"`
}

var templates []Template

func init() {
	if err := json.Unmarshal(catalogo, &templates); err != nil {
		panic("templates.json illeggibile: " + err.Error())
	}
	indicizza()
}

// ---------------------------------------------------------------- cache

// Dove stanno le immagini e lo storico dipende da dove gira il programma: nel
// terminale la cartella cache dell'utente (cache.go), nel browser la memoria
// della pagina (web_js.go). Qui c'e' solo l'ordine in cui si cercano.

// apriImg da' l'immagine da dove si trova: prima il binario, poi la cache.
func apriImg(slug string) (io.ReadCloser, error) {
	if f, err := incluse.Open("immagini/" + slug + ".jpg"); err == nil {
		return f, nil
	}
	return apriCache(slug)
}

// disponibile dice se l'immagine si puo' disegnare adesso, senza rete.
func disponibile(slug string) bool {
	if _, err := incluse.Open("immagini/" + slug + ".jpg"); err == nil {
		return true
	}
	return inCache(slug)
}

// scaricaImg porta l'immagine nella cache, se non c'e' gia'.
func scaricaImg(t Template) error {
	if disponibile(t.Slug) {
		return nil
	}
	return scaricaInCache(t)
}

// ---------------------------------------------------------------- recenti

const maxRecenti = 3

// recenti sono gli slug degli ultimi template usati, dal piu' fresco in giu'.
func recenti() []string {
	b, err := leggiRecenti()
	if err != nil {
		return nil
	}
	var slug []string
	if err := json.Unmarshal(b, &slug); err != nil {
		return nil
	}
	return slug
}

// segnaUsato mette lo slug in cima allo storico. Un errore qui non merita di
// fermare niente: si perde l'ordine dei recenti, non il meme.
func segnaUsato(slug string) {
	nuovi := []string{slug}
	for _, s := range recenti() {
		if s != slug && len(nuovi) < maxRecenti {
			nuovi = append(nuovi, s)
		}
	}
	b, err := json.Marshal(nuovi)
	if err != nil {
		return
	}
	scriviRecenti(b)
}

// cercabile e' il nome sotto cui il meme e' conosciuto: e' il campo che il
// filtro tratta meglio, l'unico su cui si applica il fuzzy.
func (t Template) cercabile() string {
	return t.Nome + " " + t.Slug
}

// esempi sono i testi che memegen da' come didascalia tipica. Non descrivono
// il meme, ma spesso sono la battuta stessa ("i don't always..."), e chi
// cerca a volte si ricorda quella e non il nome.
func (t Template) esempi() []string {
	out := make([]string, 0, len(t.Frasi))
	for _, f := range t.Frasi {
		if f.Placeholder != "" {
			out = append(out, f.Placeholder)
		}
	}
	return out
}

// didascalia e' la riga sotto l'anteprima. Le situazioni dicono molto piu'
// delle parole chiave di memegen su cosa ci si fa, col meme; quelle restano
// per i template che le etichette non hanno ancora raggiunto.
func (t Template) didascalia() string {
	if len(t.Situazioni) > 0 {
		return strings.Join(t.Situazioni, ", ")
	}
	return strings.Join(t.Chiavi, ", ")
}

func indiceDi(slug string) int {
	for i, t := range templates {
		if t.Slug == slug {
			return i
		}
	}
	return -1
}

func contiene(v []int, x int) bool {
	for _, y := range v {
		if y == x {
			return true
		}
	}
	return false
}
