package main

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type stato int

const (
	statoLista stato = iota
	statoFrasi
	statoGenero
	statoFatto
)

const (
	minCols  = 76
	minRows  = 22
	colLista = 36

	// Il rientro del corpo rispetto alla cornice in cima, per lato.
	margine = 1

	// Righe vuote lasciate in fondo, fra la TUI e il prompt che ricompare.
	coda = 2

	// La TUI non prende lo schermo intero: disegna sempre questo numero di
	// righe in fondo al terminale, sotto il prompt.
	righeInline = 30
)

type immaginePronta struct {
	slug string
	err  error
}

type fineGenerazione struct {
	percorso string
	err      error
}

type model struct {
	w, h   int
	st     stato
	fil    textinput.Model
	vis    []int // indici in templates che passano il filtro
	cur    int   // posizione dentro vis
	off    int   // primo elemento mostrato
	sel    int   // indice in templates del meme scelto
	campi  []textinput.Model
	focus  int
	passo  int             // fotogramma del respiro del riquadro attivo
	rec    []string        // slug usati di recente, dal piu' fresco
	nRec   int             // quanti dei primi in vis vengono dai recenti
	giu    map[string]bool // immagini in scaricamento, per non chiederle due volte
	spin   spinner.Model
	esito  string
	err    error
	az     int    // azione scelta nella schermata finale
	nota   string // esito dell'ultima azione ("copied", "opened"…)
	avviso string // perche' le didascalie non sono in Impact: sparisce al primo tasto
}

func nuovoModel() model {
	f := textinput.New()
	// Niente lente davanti: il campo si incolonna col resto della lista, e che
	// sia una ricerca lo dice il placeholder.
	f.Prompt = ""
	// Il campo dice da solo cosa ci si puo' cercare: e' l'unico posto dove
	// serve, e vale piu' di una voce fra i tasti.
	f.Placeholder = "Search by name, object, mood"
	f.PlaceholderStyle = sFioco
	f.CharLimit = 30
	f.Width = colLista - 2
	f.Focus()

	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(cAccento)

	m := model{st: statoLista, fil: f, spin: s, rec: recenti(), giu: map[string]bool{}, avviso: avvisoFont()}
	m.aggiornaVis()
	return m
}

func (m model) Init() tea.Cmd { return tea.Batch(textinput.Blink, m.prendiImmagine()) }

// prendiImmagine scarica, se manca, l'immagine del template sotto il cursore.
// L'anteprima non puo' farlo da sola: disegnare e' sincrono, la rete no.
func (m model) prendiImmagine() tea.Cmd {
	t, ok := m.evidenziato()
	if !ok || disponibile(t.Slug) || m.giu[t.Slug] {
		return nil
	}
	m.giu[t.Slug] = true
	return func() tea.Msg {
		return immaginePronta{t.Slug, scaricaImg(t)}
	}
}

// evidenziato e' il template di cui si sta guardando l'anteprima.
func (m model) evidenziato() (Template, bool) {
	if m.st != statoLista {
		return templates[m.sel], true
	}
	if len(m.vis) == 0 {
		return Template{}, false
	}
	return templates[m.vis[m.cur]], true
}

// ---------------------------------------------------------------- filtro

// punteggio decide se e quanto bene una voce corrisponde a quanto digitato.
// Piu' basso e' meglio: prefisso, poi sottostringa, poi lettere in ordine.
func punteggio(nome, q string) (int, bool) {
	if q == "" {
		return 0, true
	}
	n, q := strings.ToLower(nome), strings.ToLower(q)
	if strings.HasPrefix(n, q) {
		return 0, true
	}
	if i := strings.Index(n, q); i >= 0 {
		return 10 + i, true
	}
	i, gap := 0, 0
	for j := 0; j < len(n) && i < len(q); j++ {
		if n[j] == q[i] {
			i++
		} else if i > 0 {
			gap++
		}
	}
	if i == len(q) {
		return 100 + gap, true
	}
	return 0, false
}

// I campi valgono diversamente: un meme trovato per nome deve stare sopra a
// uno trovato per un oggetto che gli sta sullo sfondo. Il costo del campo si
// somma al punteggio della corrispondenza.
const (
	costoSinonimo   = 200
	costoChiave     = 260
	costoSituazione = 320
	costoOggetto    = 420
	costoEsempio    = 520

	// Le lettere in ordine sparso nel nome sono l'ultima spiaggia, dopo che
	// ogni etichetta ha detto la sua: prese sul serio, "cat" tirava su "Sad
	// Bill Clinton" e lo metteva davanti ai gatti veri.
	costoFuzzy = 600

	// Una parola che ne comincia un'altra vale meno di una che la esaurisce, e
	// una che casca in mezzo vale meno ancora: fra i tre "car" di "Car",
	// "Cares" e "Scaring" il primo e' l'unico che si stava cercando.
	costoParziale = 30
	costoDentro   = 90

	// Sotto le quattro lettere il fuzzy non discrimina piu' niente: "cat" sta
	// in ordine sparso dentro mezzo catalogo.
	minFuzzy = 4
)

func confine(b byte) bool { return b == ' ' || b == '-' || b == '\'' }

// posizione dice quanto costa una parola trovata dentro una stringa: niente
// se ne occupa una intera, poco se ne comincia una, molto se ci casca dentro.
func posizione(s, q string) (int, bool) {
	i := strings.Index(s, q)
	if i < 0 {
		return 0, false
	}
	inizio := i == 0 || confine(s[i-1])
	fine := i+len(q) == len(s) || confine(s[i+len(q)])
	switch {
	case inizio && fine:
		return i, true
	case inizio:
		return costoParziale + i, true
	default:
		return costoDentro + i, true
	}
}

// perNome cerca fra nome e slug, l'unico campo dove ha senso essere generosi.
func perNome(t Template, q string) (int, bool) {
	n := strings.ToLower(t.cercabile())
	if p, ok := posizione(n, q); ok {
		return p, true
	}
	if len(q) >= minFuzzy {
		if p, ok := punteggio(n, q); ok && p >= 100 {
			return costoFuzzy + p - 100, true
		}
	}
	return 0, false
}

// secco cerca una parola in un elenco di etichette senza fuzzy: sulle
// etichette le lettere in ordine sparso fanno solo danni.
func secco(elenco []string, q string) (int, string, bool) {
	best, quale, ok := 0, "", false
	for _, s := range elenco {
		s = strings.ToLower(s)
		p, si := posizione(s, q)
		if !si {
			continue
		}
		if !ok || p < best {
			best, quale, ok = p, s, true
		}
	}
	return best, quale, ok
}

// presa dice come una parola ha trovato un template: quanto costa, in quale
// campo e con quale etichetta.
type presa struct {
	Costo  int     `json:"cost"`
	Campo  string  `json:"field"`
	Valore string  `json:"value"`
	Peso   float64 `json:"weight,omitempty"`
}

// combacia da' il costo migliore con cui il template risponde a una parola.
func combacia(t Template, q string) (int, bool) {
	p, ok := combaciaDove(t, q)
	return p.Costo, ok
}

// combaciaDove e' combacia che dice anche dove ha trovato la parola.
// Sui mood il punteggio dipende dalla forza dichiarata: cercando "despair"
// vengono prima i meme che sono disperazione pura, non quelli che la sfiorano.
func combaciaDove(t Template, q string) (presa, bool) {
	var best presa
	ok := false
	prendi := func(p presa) {
		if !ok || p.Costo < best.Costo {
			best, ok = p, true
		}
	}

	if p, si := perNome(t, q); si {
		prendi(presa{Costo: p, Campo: "name", Valore: t.Nome})
	}
	for nome, peso := range t.Mood {
		if strings.HasPrefix(nome, q) {
			prendi(presa{Costo: 100 + int((1-peso)*220), Campo: "mood", Valore: nome, Peso: peso})
		}
	}
	if p, v, si := secco(t.Sinonimi, q); si {
		prendi(presa{Costo: costoSinonimo + p, Campo: "synonym", Valore: v})
	}
	if p, v, si := secco(t.Chiavi, q); si {
		prendi(presa{Costo: costoChiave + p, Campo: "keyword", Valore: v})
	}
	if p, v, si := secco(t.Situazioni, q); si {
		prendi(presa{Costo: costoSituazione + p, Campo: "situation", Valore: v})
	}
	if p, v, si := secco(t.Oggetti, q); si {
		prendi(presa{Costo: costoOggetto + p, Campo: "object", Valore: v})
	}
	if p, v, si := secco(t.esempi(), q); si {
		prendi(presa{Costo: costoEsempio + p, Campo: "example", Valore: v})
	}
	return best, ok
}

// Quanto costa non aver trovato una delle parole scritte. E' abbastanza da
// mettere sempre dietro chi ne ha trovata una in meno, qualunque sia il resto.
const costoMancante = 100000

// valuta somma il costo di ogni parola scritta. Le parole non devono cadere
// tutte nello stesso campo (una puo' pescare l'umore e l'altra un oggetto
// nell'immagine), e chi le prende tutte vince su chi ne prende meno; ma un
// template che ne soddisfa almeno una resta in lista, perche' una ricerca che
// non trova niente e' peggio di una che trova qualcosa di approssimato.
func valuta(t Template, parole []string) (int, bool) {
	tot, prese := 0, 0
	for _, w := range parole {
		p, ok := combacia(t, w)
		if !ok {
			tot += costoMancante
			continue
		}
		tot += p
		prese++
	}
	return tot, prese > 0 || len(parole) == 0
}

func (m *model) aggiornaVis() {
	q := m.fil.Value()
	parole := strings.Fields(strings.ToLower(q))
	type voce struct{ idx, p int }
	var trovate []voce
	for i, t := range templates {
		if p, ok := valuta(t, parole); ok {
			trovate = append(trovate, voce{i, p})
		}
	}
	sort.SliceStable(trovate, func(a, b int) bool { return trovate[a].p < trovate[b].p })

	m.vis = m.vis[:0]
	if q == "" {
		// Senza ricerca comandano i recenti: vanno in cima nel loro ordine, e
		// il resto del catalogo li segue senza ripeterli.
		m.nRec = 0
		for _, slug := range m.rec {
			if i := indiceDi(slug); i >= 0 {
				m.vis = append(m.vis, i)
				m.nRec++
			}
		}
		for _, v := range trovate {
			if !contiene(m.vis[:m.nRec], v.idx) {
				m.vis = append(m.vis, v.idx)
			}
		}
	} else {
		m.nRec = 0
		for _, v := range trovate {
			m.vis = append(m.vis, v.idx)
		}
	}
	if m.cur >= len(m.vis) {
		m.cur = len(m.vis) - 1
	}
	if m.cur < 0 {
		m.cur = 0
	}
	if dopoRicerca != nil {
		dopoRicerca(parole, m.vis)
	}
}

// dopoRicerca, se c'e', viene chiamata a ogni ricerca con le parole scritte e
// i risultati in ordine. Nel terminale non serve; nel browser la demo la usa
// per mostrare accanto perche' ogni meme e' in lista.
var dopoRicerca func(parole []string, vis []int)

// Il riquadro dove sta andando il testo respira: un battito ogni tanto,
// abbastanza lento da restare in fondo all'occhio mentre si scrive.
type battito struct{}

const ritmo = 90 * time.Millisecond

func batti() tea.Cmd {
	return tea.Tick(ritmo, func(time.Time) tea.Msg { return battito{} })
}

// ---------------------------------------------------------------- update

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.w, m.h = msg.Width, msg.Height
		return m, nil

	case immaginePronta:
		// Se il download e' fallito si ritenta quando il cursore ripassa di
		// qui: intanto l'anteprima resta un segnaposto.
		delete(m.giu, msg.slug)
		return m, nil

	case spinner.TickMsg:
		if m.st == statoGenero {
			var cmd tea.Cmd
			m.spin, cmd = m.spin.Update(msg)
			return m, cmd
		}
		return m, nil

	case battito:
		// Il battito muove i riquadri del testo: fuori dalla scrittura non c'e'
		// niente da animare e la catena si ferma da sola.
		if m.st != statoFrasi {
			return m, nil
		}
		m.passo++
		return m, batti()

	case fineGenerazione:
		m.st = statoFatto
		m.esito, m.err = msg.percorso, msg.err
		return m, nil

	case esitoAzione:
		m.nota, m.err = msg.nota, msg.err
		return m, nil

	case tea.KeyMsg:
		if msg.Type == tea.KeyCtrlC {
			return m, tea.Quit
		}
		m.avviso = ""
		switch m.st {
		case statoLista:
			return m.aggiornaLista(msg)
		case statoFrasi:
			return m.aggiornaFrasi(msg)
		case statoFatto:
			return m.aggiornaFatto(msg)
		}
	}
	return m, nil
}

func (m model) aggiornaFatto(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q":
		return m, tea.Quit
	case "esc", "shift+tab":
		// Indietro a correggere: i campi sono ancora quelli, si cambia una
		// parola e si rigenera senza ripartire dalla lista.
		if m.err != nil {
			return m.ricomincia(), textinput.Blink
		}
		m.st = statoFrasi
		m.esito, m.nota, m.az = "", "", 0
		return m, textinput.Blink
	case "n":
		return m.ricomincia(), textinput.Blink
	case "up":
		m.az = (m.az - 1 + len(azioni)) % len(azioni)
		m.nota = ""
		return m, nil
	case "down", "tab":
		m.az = (m.az + 1) % len(azioni)
		m.nota = ""
		return m, nil
	case "enter":
		if m.err != nil {
			return m, tea.Quit
		}
		return m, eseguiAzione(azioni[m.az], m.esito)
	}
	return m, nil
}

func (m model) ricomincia() model {
	m.st = statoLista
	m.campi = nil
	m.focus = 0
	m.esito = ""
	m.err = nil
	m.az = 0
	m.nota = ""
	m.fil.SetValue("")
	m.fil.Focus()
	m.rec = recenti()
	m.aggiornaVis()
	return m
}

func (m model) aggiornaLista(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "up", "ctrl+p":
		if m.cur > 0 {
			m.cur--
		}
		return m, m.prendiImmagine()
	case "down", "ctrl+n":
		if m.cur < len(m.vis)-1 {
			m.cur++
		}
		return m, m.prendiImmagine()
	case "esc":
		if m.fil.Value() != "" {
			m.fil.SetValue("")
			m.cur = 0
			m.aggiornaVis()
			return m, m.prendiImmagine()
		}
		return m, tea.Quit
	case "enter":
		if len(m.vis) == 0 {
			return m, nil
		}
		m.sel = m.vis[m.cur]
		m.campi = nil
		for _, fr := range templates[m.sel].Frasi {
			c := textinput.New()
			c.Prompt = "› "
			c.PromptStyle = sFioco
			c.Placeholder = fr.Placeholder
			c.PlaceholderStyle = sFioco
			c.CharLimit = 60
			c.Width = colLista - 6
			m.campi = append(m.campi, c)
		}
		m.focus = 0
		m.campi[0].Focus()
		m.campi[0].PromptStyle = sEtichetta
		m.st = statoFrasi
		m.passo = 0
		return m, tea.Batch(textinput.Blink, batti())
	}

	// Una ricerca nuova riparte dal primo risultato: il cursore rimasto
	// dov'era finirebbe su un meme a caso della lista nuova.
	prima := m.fil.Value()
	var cmd tea.Cmd
	m.fil, cmd = m.fil.Update(msg)
	if m.fil.Value() != prima {
		m.cur = 0
	}
	m.aggiornaVis()
	return m, tea.Batch(cmd, m.prendiImmagine())
}

func (m model) aggiornaFrasi(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.st = statoLista
		return m, nil
	case "tab", "down":
		return m.muoviFocus(1), textinput.Blink
	case "shift+tab", "up":
		return m.muoviFocus(-1), textinput.Blink
	case "enter":
		if m.focus < len(m.campi)-1 {
			return m.muoviFocus(1), textinput.Blink
		}
		m.st = statoGenero
		valori := make([]string, len(m.campi))
		for i, c := range m.campi {
			valori[i] = c.Value()
		}
		t := templates[m.sel]
		return m, tea.Batch(m.spin.Tick, func() tea.Msg {
			p, err := genera(t, valori)
			if err == nil {
				segnaUsato(t.Slug)
			}
			return fineGenerazione{p, err}
		})
	}

	var cmd tea.Cmd
	m.campi[m.focus], cmd = m.campi[m.focus].Update(msg)
	return m, cmd
}

func (m model) muoviFocus(d int) model {
	m.campi[m.focus].Blur()
	m.campi[m.focus].PromptStyle = sFioco
	m.focus = (m.focus + d + len(m.campi)) % len(m.campi)
	m.campi[m.focus].Focus()
	m.campi[m.focus].PromptStyle = sEtichetta
	return m
}

// ---------------------------------------------------------------- view

func (m model) View() string {
	if m.w == 0 {
		return "\n  starting…\n"
	}
	if m.w < minCols || m.h < minRows {
		return fmt.Sprintf("\n  This window is a little tight: %d×%d needed, %d×%d now.\n\n  %s\n",
			minCols, minRows, m.w, m.h, sFioco.Render("ctrl+c to quit"))
	}

	h := m.altezza()

	// Il corpo sta un carattere piu' dentro della cornice, di qua e di la':
	// senza, lista e anteprima toccano il bordo e sembrano incastrate.
	larghDx := m.w - 2 - colLista - 3 - 2*margine

	// Il titolo dice a che punto si e' e il filetto sotto stacca la TUI da
	// quello che c'era prima nel terminale: e' inline, senza schermo
	// alternativo, e senza uno stacco si confonde col prompt di sopra.
	testa := indenta(intestazione(m.fase(), m.tastiIndietro(), m.tastiAvanti(),
		colLista+3+larghDx+2*margine)) + "\n"

	corpoH := h - 3 - coda - strings.Count(testa, "\n")
	if n := len(m.righeAvviso()); n > 1 {
		// L'avviso sta staccato dal corpo da una riga vuota: se va a capo, il
		// corpo cede le righe che mancano finche' resta a video.
		corpoH -= n - (coda - 1)
	}

	switch m.st {
	case statoGenero, statoFatto:
		card := lipgloss.Place(m.w, corpoH, lipgloss.Center, lipgloss.Center, m.vistaEsito())
		return "\n" + testa + "\n" + card + strings.Repeat("\n", coda+1)
	}

	sx := m.pannelloSinistro(corpoH)
	dx := m.pannelloDestro(larghDx, corpoH)
	sep := sLinea.Render(strings.TrimRight(strings.Repeat("│\n", corpoH), "\n"))

	corpo := lipgloss.JoinHorizontal(lipgloss.Top,
		blocco(sx, colLista, corpoH), " ", sep, " ", blocco(dx, larghDx, corpoH))

	return "\n" + testa + "\n" + rientra(corpo, 1+margine) + m.piede()
}

// piede sono le righe vuote sotto il corpo. All'avvio, se le didascalie non
// saranno in Impact, dopo una riga vuota ci sta l'avviso che lo spiega.
func (m model) piede() string {
	righe := m.righeAvviso()
	if len(righe) == 0 {
		return strings.Repeat("\n", coda+1)
	}
	for i, r := range righe {
		righe[i] = rientra(sFioco.Render(r), 1+margine)
	}
	return "\n\n" + strings.Join(righe, "\n") + "\n"
}

// righeAvviso e' l'avviso del carattere, a capo sulla larghezza della TUI: al
// massimo due righe.
func (m model) righeAvviso() []string {
	if m.avviso == "" {
		return nil
	}
	righe := aCapo(m.avviso, m.w-2-2*(1+margine))
	if len(righe) > 2 {
		righe = righe[:2]
	}
	return righe
}

// tastiIndietro sono i tasti che tornano indietro o escono: stanno a sinistra
// nella cornice, dalla parte da cui si e' venuti. Solo quelli che servono
// nello stato in cui si e': l'elenco completo sarebbe di nuovo un manuale.
func (m model) tastiIndietro() string {
	switch m.st {
	case statoFrasi:
		return tasti([][2]string{{"esc", "meme list"}})
	case statoGenero, statoFatto:
		return tasti([][2]string{{"esc", "back"}, {"q", "quit"}})
	}
	return tasti([][2]string{{"esc", "quit"}})
}

// tastiAvanti e' il tasto che porta al passo dopo, a destra: la freccia dice
// il verso, e cosa fa di preciso si vede da dove si e'.
func (m model) tastiAvanti() string {
	return tasti([][2]string{{"enter", "→"}})
}

func tasti(voci [][2]string) string {
	var out []string
	for _, v := range voci {
		out = append(out, sTasto.Render(v[0])+sFioco.Render(" "+v[1]))
	}
	return strings.Join(out, sFioco.Render("  ·  "))
}

// fase e' il titolo in cima: dice cosa si sta facendo adesso.
func (m model) fase() string {
	switch m.st {
	case statoFrasi:
		return fasi[1]
	case statoGenero, statoFatto:
		return fasi[2]
	}
	return fasi[0]
}

// altezza e' quanto la TUI si prende in verticale: le righe inline, o meno se
// il terminale e' piu' basso.
func (m model) altezza() int {
	if m.h < righeInline {
		return m.h
	}
	return righeInline
}

func (m model) pannelloSinistro(h int) []string {
	if m.st == statoFrasi {
		return m.vistaFrasi()
	}
	return m.vistaLista(h)
}

func (m model) vistaLista(h int) []string {
	out := []string{m.fil.View(), sLinea.Render(strings.Repeat("─", colLista))}

	if len(m.vis) == 0 {
		return append(out, sFioco.Render("no meme found"))
	}

	righe, posCur := m.vociLista()

	// Finestra scorrevole: si muove solo quando il cursore uscirebbe in fondo.
	visibili := h - len(out)
	if visibili < 1 {
		visibili = 1
	}
	off := 0
	if posCur >= visibili {
		off = posCur - visibili + 1
	}
	for i := off; i < len(righe) && i < off+visibili; i++ {
		out = append(out, righe[i])
	}
	return out
}

// vociLista impagina la colonna e dice su quale riga e' finito il cursore.
// Senza filtro le voci stanno sotto due titoli, recenti e famosi; appena si
// cerca i titoli spariscono e resta una lista sola, in ordine di pertinenza.
func (m model) vociLista() ([]string, int) {
	var righe []string
	posCur := 0
	titolo := func(t string) {
		if len(righe) > 0 {
			righe = append(righe, "")
		}
		righe = append(righe, sFioco.Render(t))
	}

	primoPop, primoResto := m.nRec, -1
	for i, idx := range m.vis {
		if i >= m.nRec && !templates[idx].Popolare && primoResto < 0 {
			primoResto = i
		}
	}

	for i, idx := range m.vis {
		if m.fil.Value() == "" {
			switch i {
			case 0:
				if m.nRec > 0 {
					titolo("recent")
					break
				}
				fallthrough
			case primoPop:
				titolo("popular")
			case primoResto:
				titolo("all templates")
			}
		}
		if i == m.cur {
			posCur = len(righe)
		}
		righe = append(righe, voce(templates[idx], i == m.cur))
	}
	return righe, posCur
}

func voce(t Template, scelta bool) string {
	badge := sFioco.Render(fmt.Sprintf("%d lines", len(t.Frasi)))
	if len(t.Frasi) == 1 {
		badge = sFioco.Render("1 line")
	}
	// Niente freccia davanti al meme scelto: si vede dal colore, e senza il
	// rientro i nomi si incolonnano con "recent" e "popular".
	nome := t.Nome
	if max := colLista - lipgloss.Width(badge) - 2; len(nome) > max {
		nome = nome[:max-1] + "…"
	}

	riga := sVoce.Render(nome)
	if scelta {
		riga = sSel.Render(nome)
	}
	riempi := colLista - lipgloss.Width(riga) - lipgloss.Width(badge)
	if riempi < 1 {
		riempi = 1
	}
	return riga + strings.Repeat(" ", riempi) + badge
}

func (m model) vistaFrasi() []string {
	t := templates[m.sel]
	out := []string{sSel.Render(t.Nome), ""}
	for _, c := range m.campi {
		out = append(out, c.View(), "")
	}
	return out
}

func (m model) pannelloDestro(w, h int) []string {
	t := templates[m.sel]
	if m.st == statoLista {
		if len(m.vis) == 0 {
			return []string{sFioco.Render("…")}
		}
		t = templates[m.vis[m.cur]]
	}

	descr := aCapo(t.didascalia(), w)
	altezzaArte := h - len(descr) - 1

	var out []string
	if !disponibile(t.Slug) {
		// Finche' l'immagine non c'e' si dice solo che sta arrivando: provare a
		// disegnarla darebbe un errore, che poi sparisce da solo.
		for i := 0; i < altezzaArte/2; i++ {
			out = append(out, "")
		}
		out = append(out, centra(sFioco.Render("downloading…"), w))
		for len(out) < altezzaArte {
			out = append(out, "")
		}
	} else {
		for _, r := range anteprimaMarcata(t.Slug, w, altezzaArte, m.riquadri(), m.passo) {
			out = append(out, centra(r, w))
		}
	}
	out = append(out, "")
	for _, r := range descr {
		out = append(out, sFioco.Render(r))
	}
	return out
}

// riquadri dice all'anteprima dove finiranno le righe. Solo mentre si scrive:
// nella lista il meme si guarda pulito.
func (m model) riquadri() []riquadro {
	if m.st != statoFrasi {
		return nil
	}
	var out []riquadro
	for i, fr := range templates[m.sel].Frasi {
		out = append(out, riquadro{X: fr.X, Y: fr.Y, L: fr.L, A: fr.A, acceso: i == m.focus})
	}
	return out
}

func (m model) vistaEsito() string {
	t := templates[m.sel]
	var b strings.Builder

	switch {
	case m.st == statoGenero:
		b.WriteString(m.spin.View() + " " + sTitolo.Render("generating…"))
	case m.err != nil:
		b.WriteString(sErr.Render("× ") + sTitolo.Render("something went wrong"))
	default:
		b.WriteString(sOk.Render("✓ ") + sTitolo.Render("done"))
	}
	b.WriteString("\n\n" + sSel.Render(t.Nome) + "\n")

	for i, c := range m.campi {
		ramo := "├"
		if i == len(m.campi)-1 {
			ramo = "└"
		}
		val := c.Value()
		if val == "" {
			val = sFioco.Render("(empty)")
		} else {
			val = sDidascalia.Render(applicaStile(val, t.Frasi[i].Stile))
		}
		b.WriteString(sFioco.Render(ramo+" "+t.Frasi[i].Etichetta+": ") + val + "\n")
	}

	if m.st != statoFatto {
		return cornice(b.String())
	}
	if m.err != nil {
		return cornice(b.String() + "\n" + sErr.Render(m.err.Error()))
	}

	b.WriteString("\n" + sFioco.Render(m.esito) + "\n\n")
	for i, a := range azioni {
		if i != m.az {
			b.WriteString(sVoce.Render("  "+a.Nome) + "\n")
			continue
		}
		riga := sSel.Render("▸ " + a.Nome)
		if m.nota != "" {
			riga += sOk.Render("  " + m.nota)
		}
		b.WriteString(riga + "\n")
	}

	return cornice(strings.TrimRight(b.String(), "\n"))
}

func cornice(s string) string {
	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).BorderForeground(cLinea).
		Padding(1, 3).Render(s)
}

// ---------------------------------------------------------------- utili

func indenta(s string) string { return rientra(s, 1) }

func rientra(s string, n int) string {
	spazi := strings.Repeat(" ", n)
	righe := strings.Split(s, "\n")
	for i, r := range righe {
		righe[i] = spazi + r
	}
	return strings.Join(righe, "\n")
}

func blocco(righe []string, w, h int) string {
	fuori := make([]string, 0, h)
	for i := 0; i < h; i++ {
		r := ""
		if i < len(righe) {
			r = righe[i]
		}
		fuori = append(fuori, riempiA(r, w))
	}
	return strings.Join(fuori, "\n")
}

func riempiA(s string, w int) string {
	d := w - lipgloss.Width(s)
	if d > 0 {
		return s + strings.Repeat(" ", d)
	}
	return s
}

func centra(s string, w int) string {
	d := w - lipgloss.Width(s)
	if d <= 0 {
		return s
	}
	return strings.Repeat(" ", d/2) + s
}

func tronca(s string, w int) string {
	if len(s) <= w {
		return s
	}
	return s[:w-1] + "…"
}

func aCapo(s string, w int) []string {
	var righe []string
	riga := ""
	for _, p := range strings.Fields(s) {
		if riga == "" {
			riga = p
		} else if len(riga)+1+len(p) <= w {
			riga += " " + p
		} else {
			righe = append(righe, riga)
			riga = p
		}
	}
	if riga != "" {
		righe = append(righe, riga)
	}
	return righe
}
