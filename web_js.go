//go:build js && wasm

// La build per il browser: lo stesso programma, con xterm.js al posto del
// terminale. La pagina (web/demo.js) prepara un oggetto globale memeWeb con le
// funzioni che il programma chiama, e riceve memeGo con quelle che puo'
// chiamare lei. Tutto il resto, cioe' ricerca, anteprima, riquadri e PNG, e'
// il codice di sempre.

package main

import (
	"bytes"
	"embed"
	"encoding/json"
	"errors"
	"io"
	"sync"
	"syscall/js"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/fogleman/gg"
	"github.com/muesli/termenv"
)

// Nel browser il binario non porta immagini: quelle che nel terminale sono
// incluse stanno accanto alla pagina, in img/, e arrivano quando servono.
var incluse embed.FS

var ponte = js.Global().Get("memeWeb")

// Il browser non lascia aprire i caratteri installati sul computer: qui le
// didascalie sono sempre in Anton.
const perchéAnton = "Captions use Anton, a free font that looks like Impact. The browser can't open the fonts on your computer, and Impact's license doesn't let meme ship it."

func impactDiSistema() []byte { return nil }

// ---------------------------------------------------------------- immagini

var (
	memoria   = map[string][]byte{}
	memoriaMu sync.Mutex
)

func apriCache(slug string) (io.ReadCloser, error) {
	memoriaMu.Lock()
	b, ok := memoria[slug]
	memoriaMu.Unlock()
	if !ok {
		return nil, errors.New("not downloaded yet")
	}
	return io.NopCloser(bytes.NewReader(b)), nil
}

func inCache(slug string) bool {
	memoriaMu.Lock()
	defer memoriaMu.Unlock()
	return len(memoria[slug]) > 0
}

// scaricaInCache prende l'immagine con fetch. Le cento del binario vengono
// dal sito, le altre da memegen come nel terminale.
func scaricaInCache(t Template) error {
	url := t.URL
	if t.Incluso {
		url = "img/" + t.Slug + ".jpg"
	}
	r, err := aspetta(js.Global().Call("fetch", url))
	if err != nil {
		return err
	}
	if !r.Get("ok").Bool() {
		return errors.New(t.Nome + ": " + r.Get("status").String())
	}
	buf, err := aspetta(r.Call("arrayBuffer"))
	if err != nil {
		return err
	}
	u8 := js.Global().Get("Uint8Array").New(buf)
	b := make([]byte, u8.Get("length").Int())
	js.CopyBytesToGo(b, u8)

	memoriaMu.Lock()
	memoria[t.Slug] = b
	memoriaMu.Unlock()
	return nil
}

// aspetta blocca la goroutine finche' la promessa non si risolve. Va chiamata
// solo fuori dalle callback di JavaScript, che non possono bloccare.
func aspetta(p js.Value) (js.Value, error) {
	ok := make(chan js.Value, 1)
	ko := make(chan error, 1)
	si := js.FuncOf(func(_ js.Value, a []js.Value) any {
		ok <- primo(a)
		return nil
	})
	no := js.FuncOf(func(_ js.Value, a []js.Value) any {
		ko <- errors.New(primo(a).Call("toString").String())
		return nil
	})
	defer si.Release()
	defer no.Release()
	p.Call("then", si, no)
	select {
	case v := <-ok:
		return v, nil
	case err := <-ko:
		return js.Undefined(), err
	}
}

func primo(a []js.Value) js.Value {
	if len(a) == 0 {
		return js.Undefined()
	}
	return a[0]
}

// chiama esegue una funzione di memeWeb, trasformando un'eccezione in errore.
func chiama(nome string, arg ...any) (v js.Value, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = errors.New("the page refused: " + nome)
		}
	}()
	return ponte.Call(nome, arg...), nil
}

// ---------------------------------------------------------------- recenti

func leggiRecenti() ([]byte, error) {
	v, err := chiama("leggiRecenti")
	if err != nil || v.Type() != js.TypeString {
		return nil, errors.New("no recents")
	}
	return []byte(v.String()), nil
}

func scriviRecenti(b []byte) { chiama("scriviRecenti", string(b)) }

// ---------------------------------------------------------------- il PNG

// salva passa il PNG alla pagina, che lo mostra accanto al terminale.
func salva(ctx *gg.Context, nome string) (string, error) {
	var buf bytes.Buffer
	if err := ctx.EncodePNG(&buf); err != nil {
		return "", err
	}
	u8 := js.Global().Get("Uint8Array").New(buf.Len())
	js.CopyBytesToJS(u8, buf.Bytes())
	if _, err := chiama("mostra", u8, nome); err != nil {
		return "", err
	}
	return nome + ", next to this terminal", nil
}

// Le azioni del browser: quelle del terminale aprono il Finder e scrivono
// negli appunti di sistema, qui le fa la pagina.
var azioni = []Azione{
	{"copy to clipboard", func(string) error { return azionePagina("copia") }, "copied"},
	{"download the file", func(string) error { return azionePagina("scarica") }, "downloaded"},
	{"open in a new tab", func(string) error { return azionePagina("apri") }, "opened"},
}

// azionePagina chiama la pagina e, se torna una promessa, aspetta l'esito: gli
// appunti del browser rispondono cosi'.
func azionePagina(nome string) error {
	v, err := chiama(nome)
	if err != nil {
		return err
	}
	if v.Type() == js.TypeObject && v.Get("then").Type() == js.TypeFunction {
		_, err = aspetta(v)
	}
	return err
}

// ---------------------------------------------------------------- ricerca

var nomiCampi = [nCampi]string{
	cNome: "name", cMood: "mood", cSinonimo: "synonym", cChiave: "keyword",
	cSignificato: "meaning", cSituazione: "situation", cOggetto: "object",
	cScena: "scene", cEsempio: "example",
}

var nomiTipi = map[tipo]string{
	tParola: "word", tAffine: "related", tInizio: "start", tPezzo: "piece",
	tRefuso: "typo", tSparse: "letters", tUnite: "joined",
}

type parolaPresa struct {
	Parola  string  `json:"word"`
	Trovata bool    `json:"found"`
	Campo   string  `json:"field,omitempty"`
	Valore  string  `json:"value,omitempty"`
	Tipo    string  `json:"kind,omitempty"`
	Forza   float64 `json:"strength,omitempty"`
	Punti   float64 `json:"points"`
}

type spiegato struct {
	Nome    string        `json:"name"`
	Slug    string        `json:"slug"`
	Punti   float64       `json:"score"`
	PerNome float64       `json:"nameBonus,omitempty"`
	Parole  []parolaPresa `json:"words"`
}

type pesata struct {
	Parola string  `json:"word"`
	Peso   float64 `json:"weight"`
	Quanti int     `json:"matches"`
}

// spiega manda alla pagina i primi risultati, parola per parola: e' quello che
// la demo mostra accanto al terminale, preso dagli stessi conti che ordinano
// la lista.
func spiega(a *analisi, vis []int) {
	out, ws := []spiegato{}, []pesata{}
	if a != nil {
		for k, w := range a.parole {
			ws = append(ws, pesata{w, a.rare[k], len(a.per[k])})
		}
		for _, i := range vis {
			if len(out) == 5 {
				break
			}
			t := templates[i]
			s := spiegato{Nome: t.Nome, Slug: t.Slug, Punti: a.punti[i], PerNome: a.nome[i]}
			for k, w := range a.parole {
				p := parolaPresa{Parola: w}
				if x, ok := a.per[k][i]; ok && x > 0 {
					m := a.perche[k][i]
					p.Trovata, p.Campo, p.Valore, p.Tipo = true, nomiCampi[m.campo], m.parola, nomiTipi[m.tipo]
					p.Punti = x * a.rare[k]
					if m.campo == cMood {
						p.Forza = (m.peso - pesoMoodMin) / (pesoMoodMax - pesoMoodMin)
					}
				}
				s.Parole = append(s.Parole, p)
			}
			out = append(out, s)
		}
	}
	b, err := json.Marshal(map[string]any{"words": ws, "results": out, "matches": len(vis), "total": len(templates)})
	if err == nil {
		chiama("ricerca", string(b))
	}
}

// ---------------------------------------------------------------- terminale

// I tasti arrivano dalla pagina in una coda: la callback di JavaScript non puo'
// aspettare che Bubble Tea li legga.
var codaTasti = make(chan []byte, 512)

type ingresso struct {
	fine  chan struct{}
	resto []byte
}

func (in *ingresso) Read(p []byte) (int, error) {
	if len(in.resto) == 0 {
		select {
		case b := <-codaTasti:
			in.resto = b
		case <-in.fine:
			return 0, io.EOF
		}
	}
	n := copy(p, in.resto)
	in.resto = in.resto[n:]
	return n, nil
}

type schermo struct{}

func (schermo) Write(p []byte) (int, error) {
	u8 := js.Global().Get("Uint8Array").New(len(p))
	js.CopyBytesToJS(u8, p)
	chiama("scrivi", u8)
	return len(p), nil
}

var (
	corrente *tea.Program
	parti    = make(chan struct{}, 1)
)

func dimensioni() tea.WindowSizeMsg {
	v, err := chiama("dimensioni")
	if err != nil {
		return tea.WindowSizeMsg{Width: 100, Height: 33}
	}
	return tea.WindowSizeMsg{Width: v.Index(0).Int(), Height: v.Index(1).Int()}
}

func esporta() {
	js.Global().Set("memeGo", js.ValueOf(map[string]any{
		"tasti": js.FuncOf(func(_ js.Value, a []js.Value) any {
			select {
			case codaTasti <- []byte(primo(a).String()):
			default:
			}
			return nil
		}),
		"dimensioni": js.FuncOf(func(_ js.Value, a []js.Value) any {
			if p := corrente; p != nil && len(a) == 2 {
				go p.Send(tea.WindowSizeMsg{Width: a[0].Int(), Height: a[1].Int()})
			}
			return nil
		}),
		"avvia": js.FuncOf(func(js.Value, []js.Value) any {
			select {
			case parti <- struct{}{}:
			default:
			}
			return nil
		}),
		"ferma": js.FuncOf(func(js.Value, []js.Value) any {
			if p := corrente; p != nil {
				go p.Quit()
			}
			return nil
		}),
	}))
}

func main() {
	// Il terminale della pagina ha i colori veri e lo sfondo scuro: lipgloss
	// non lo puo' chiedere a nessuno, glielo si dice.
	lipgloss.SetColorProfile(termenv.TrueColor)
	lipgloss.SetHasDarkBackground(true)
	dopoRicerca = spiega

	esporta()
	chiama("pronto")

	for range parti {
		// Un tasto rimasto in coda dalla volta prima non deve finire nella nuova.
		for len(codaTasti) > 0 {
			<-codaTasti
		}
		fine := make(chan struct{})
		p := tea.NewProgram(nuovoModel(),
			tea.WithInput(&ingresso{fine: fine}),
			tea.WithOutput(schermo{}),
			tea.WithoutSignalHandler())
		corrente = p
		go p.Send(dimensioni())
		p.Run()
		close(fine)
		corrente = nil
		chiama("uscito")
	}
}
