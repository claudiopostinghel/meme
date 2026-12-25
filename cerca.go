package main

import (
	_ "embed"
	"encoding/json"
	"math"
	"slices"
	"sort"
	"strings"
	"unicode"
)

// Chi cerca un meme quasi mai ne sa il nome: scrive un oggetto ("car"), un
// umore ("despair") o racconta la scena ("that meme where the guy looks at
// another girl"). Tre regole tengono insieme i tre casi:
//
//   - si confrontano parole intere, ridotte alla radice. Un pezzo di parola
//     vale solo se di intere non ce n'e', o se la parola la si sta ancora
//     scrivendo: "car" sta dentro "cartoon" e "scarf", e non c'entra;
//   - una parola vale quanto e' rara nel catalogo, cosi' in una frase lunga
//     decidono "butterfly" e "pool", non "guy";
//   - con piu' parole resta in lista solo chi ci si avvicina davvero.

// Quanto vale una parola secondo il campo in cui la si trova.
const (
	pesoNome        = 1.0
	pesoSinonimo    = 0.85
	pesoChiave      = 0.75
	pesoSignificato = 0.7
	pesoSituazione  = 0.7
	pesoOggetto     = 0.65
	pesoScena       = 0.65
	pesoEsempio     = 0.45

	// Il mood va da qui in su con la forza dichiarata: cercando "despair"
	// vengono prima i meme che sono disperazione pura.
	pesoMoodMin = 0.45
	pesoMoodMax = 0.9

	// Trovarla anche in altri campi conferma, ma non deve battere un nome.
	pesoConferma = 0.3

	// Le corrispondenze che non sono la parola scritta: un sinonimo della
	// tabella, un pezzo di parola, le lettere in ordine sparso, e il nome che
	// comincia cosi' quando la parola esiste gia' intera ("cap", "captain").
	fattoreAffine  = 0.7
	fattorePezzo   = 0.5
	fattoreRefuso  = 0.45
	fattoreSparso  = 0.4
	fattoreInCorso = 0.3

	// Con piu' parole, sotto questa frazione del primo si esce dalla lista.
	taglio = 0.4

	// Sotto le quattro lettere un pezzo in mezzo a una parola o le lettere
	// sparse non discriminano niente: "cat" sta dentro mezzo catalogo.
	minPezzo = 4

	// Le parole piu' corte di cosi' hanno troppe vicine per indovinare quale
	// si voleva scrivere.
	minRefuso = 5
)

type campo int

const (
	cNome campo = iota
	cMood
	cSinonimo
	cChiave
	cSignificato
	cSituazione
	cOggetto
	cScena
	cEsempio
	nCampi
)

// Che tipo di corrispondenza ha trovato una parola: lo mostra la demo nel
// browser, accanto a ogni risultato.
type tipo int

const (
	tParola tipo = iota // la stessa parola, o la stessa radice
	tAffine             // una parola della tabella dei sinonimi
	tInizio             // l'inizio di una parola, mentre la si scrive
	tPezzo              // un pezzo in mezzo a una parola
	tRefuso             // una parola a un refuso di distanza
	tSparse             // le lettere in ordine dentro il nome
	tUnite              // due parole scritte che nel catalogo sono una
)

// motivo dice dove una parola ha trovato un template.
type motivo struct {
	campo  campo
	parola string // la parola dell'etichetta
	tipo   tipo
	peso   float64
}

type lemma struct {
	parola, radice string
	campo          campo
	peso           float64
}

// Le parole che valgono l'una per l'altra, scritte a mano. La direzione conta:
// "animal" trova i cani, "dog" non trova gli altri animali.
//
//go:embed sinonimi.json
var tabellaSinonimi []byte

var (
	indice   [][]lemma           // una lista per template, nello stesso ordine
	note     = map[string]bool{} // le parole che il catalogo contiene tali e quali
	affini   = map[string][]string{}
	nomiPuri []string // i nomi ridotti a parole, per riconoscerli scritti interi
)

func init() {
	var tab map[string][]string
	if err := json.Unmarshal(tabellaSinonimi, &tab); err != nil {
		panic("sinonimi.json illeggibile: " + err.Error())
	}
	for k, vs := range tab {
		for _, v := range vs {
			affini[radice(k)] = append(affini[radice(k)], radice(v))
		}
	}
}

// indicizza spezza una volta sola tutte le etichette in parole. La chiama
// l'init di archivio.go, quando il catalogo c'e'.
func indicizza() {
	indice, nomiPuri = nil, nil
	for _, t := range templates {
		var vs []lemma
		metti := func(elenco []string, c campo, peso float64) {
			for _, s := range elenco {
				prima := ""
				for _, w := range parole(s) {
					vs = append(vs, lemma{w, radice(w), c, peso})
					note[w] = true
					// "Spider-Man" si cerca anche "spiderman".
					if prima != "" && (c == cNome || c == cSinonimo) {
						vs = append(vs, lemma{prima + w, radice(prima + w), c, peso})
					}
					prima = w
				}
			}
		}
		metti([]string{t.Nome, t.Slug}, cNome, pesoNome)
		for m, forza := range t.Mood {
			metti([]string{m}, cMood, pesoMoodMin+(pesoMoodMax-pesoMoodMin)*forza)
		}
		metti(t.Sinonimi, cSinonimo, pesoSinonimo)
		metti(t.Chiavi, cChiave, pesoChiave)
		metti(t.Significato, cSignificato, pesoSignificato)
		metti(t.Situazioni, cSituazione, pesoSituazione)
		metti(t.Oggetti, cOggetto, pesoOggetto)
		metti(t.Scena, cScena, pesoScena)
		metti(t.esempi(), cEsempio, pesoEsempio)
		indice = append(indice, vs)
		nomiPuri = append(nomiPuri, " "+strings.Join(parole(t.Nome), " ")+" ")
	}
}

// ---------------------------------------------------------------- parole

// parole spezza un testo in parole minuscole. L'apostrofo sparisce invece di
// spezzare ("don't", "dont"), tranne il possessivo, che si butta.
func parole(s string) []string {
	s = strings.ToLower(s) + " "
	s = strings.NewReplacer("'s ", " ", "’s ", " ", "'", "", "’", "").Replace(s)
	return strings.FieldsFunc(s, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
}

// Le parole che in una frase non dicono quale meme sia.
var vuote = insieme(`the a an of to in on with and at is for my it its that this
	those these where when who whos which his her hers their them he she they be
	are was were has have having had get gets got i im you your me we us our but
	so as by from or if then than there some something someone somebody meme memes
	template picture image pic called name what whats how like kind just very
	really do does doing did about while into out up`)

func insieme(s string) map[string]bool {
	m := map[string]bool{}
	for _, w := range strings.Fields(s) {
		m[w] = true
	}
	return m
}

// Dove la regola sbaglia: parole diverse che finirebbero nella stessa radice
// (glasses e glass) e plurali che la regola non conosce.
var irregolari = map[string]string{
	"glasses": "glasses", "news": "news", "tired": "tired",
	"earring": "earring", "earrings": "earring",
	"men": "man", "women": "woman", "children": "child", "wolves": "wolf",
}

// radice toglie plurali, -ing e -ed, perche' "crying", "cries" e "cry" si
// trovino a vicenda. E' Porter ridotto ai primi passi: quelli dopo uniscono
// parole che qui conviene tenere distinte. "care" non deve diventare "car".
func radice(w string) string {
	if r, ok := irregolari[w]; ok {
		return r
	}
	if len(w) < 3 || strings.IndexFunc(w, func(r rune) bool { return r > unicode.MaxASCII }) >= 0 {
		return w
	}
	switch {
	case strings.HasSuffix(w, "ies") && len(w) > 4:
		w = w[:len(w)-3] + "y"
	case strings.HasSuffix(w, "ss"), strings.HasSuffix(w, "us"):
	case strings.HasSuffix(w, "sses"), strings.HasSuffix(w, "xes"),
		strings.HasSuffix(w, "ches"), strings.HasSuffix(w, "shes"):
		w = w[:len(w)-2]
	case strings.HasSuffix(w, "s"):
		w = w[:len(w)-1]
	}
	if strings.HasSuffix(w, "eed") {
		return w
	}
	if strings.HasSuffix(w, "ied") && len(w) > 4 {
		w = w[:len(w)-3] + "y"
	}
	for _, suf := range []string{"ing", "ed"} {
		base := strings.TrimSuffix(w, suf)
		if base == w || len(base) < 2 || !haVocale(base) {
			continue
		}
		w = base
		n := len(w)
		switch {
		case strings.HasSuffix(w, "at"), strings.HasSuffix(w, "bl"), strings.HasSuffix(w, "iz"):
			w += "e"
		case n > 2 && w[n-1] == w[n-2] && !strings.ContainsRune("lsz", rune(w[n-1])):
			w = w[:n-1]
		case gruppi(w) == 1 && breve(w):
			w += "e"
		}
		break
	}
	if n := len(w); n > 3 && w[n-1] == 'y' && !vocale(w, n-2) {
		w = w[:n-1] + "i"
	}
	if n := len(w); n > 3 && w[n-1] == 'e' {
		if g := gruppi(w[:n-1]); g > 1 || (g == 1 && !breve(w[:n-1])) {
			w = w[:n-1]
		}
	}
	return w
}

func vocale(s string, i int) bool {
	switch s[i] {
	case 'a', 'e', 'i', 'o', 'u':
		return true
	case 'y':
		return i > 0 && !vocale(s, i-1)
	}
	return false
}

func haVocale(s string) bool {
	for i := range len(s) {
		if vocale(s, i) {
			return true
		}
	}
	return false
}

// gruppi conta i passaggi da vocale a consonante, cioe' quanto e' lunga la
// parola in sillabe: e' la misura "m" di Porter.
func gruppi(s string) int {
	n, prima := 0, false
	for i := range len(s) {
		v := vocale(s, i)
		if prima && !v {
			n++
		}
		prima = v
	}
	return n
}

// breve riconosce le radici che hanno perso una e muta: "scar" da "scaring".
func breve(s string) bool {
	n := len(s)
	return n >= 3 && !vocale(s, n-1) && vocale(s, n-2) && !vocale(s, n-3) &&
		!strings.ContainsRune("wxy", rune(s[n-1]))
}

// simili trova le parole del catalogo che si volevano scrivere: quelle a un
// refuso di distanza, due se la parola e' lunga. Mentre si scrive bastano le
// prime lettere, cosi' "buterf" porta gia' a "butterfly".
func simili(q string, inCorso bool) map[string]bool {
	if len(q) < minRefuso {
		return nil
	}
	soglia := 1
	if len(q) >= 8 {
		soglia = 2
	}
	intera, inizio := map[int]map[string]bool{}, map[int]map[string]bool{}
	segna := func(m map[int]map[string]bool, d int, w string) {
		if m[d] == nil {
			m[d] = map[string]bool{}
		}
		m[d][w] = true
	}
	for w := range note {
		// La prima lettera non si sbaglia quasi mai, e pretenderla uguale
		// toglie di mezzo le parole che si somigliano per caso.
		if w[0] != q[0] || len(w) < len(q)-soglia {
			continue
		}
		tutta, prefisso := refusi(q, w)
		if tutta <= soglia {
			segna(intera, tutta, w)
		}
		if inCorso && prefisso <= soglia {
			segna(inizio, prefisso, w)
		}
	}
	for _, m := range []map[int]map[string]bool{intera, inizio} {
		for d := 1; d <= soglia; d++ {
			if len(m[d]) > 0 {
				return m[d]
			}
		}
	}
	return nil
}

// refusi conta gli errori che separano q da w (una lettera mancante, doppia o
// scambiata con la vicina) e quelli che la separano dall'inizio di w. Una
// lettera al posto di un'altra, o di troppo, vale due: e' cosi' che due parole
// giuste si somigliano, e "monkey" non deve trovare i soldi.
func refusi(q, w string) (tutta, prefisso int) {
	prec, riga := []int(nil), make([]int, len(w)+1)
	for j := range riga {
		riga[j] = j
	}
	for i := 1; i <= len(q); i++ {
		nuova := make([]int, len(w)+1)
		nuova[0] = 2 * i
		for j := 1; j <= len(w); j++ {
			cambio, troppa := 2, 2
			if q[i-1] == w[j-1] {
				cambio = 0
			}
			if i > 1 && q[i-1] == q[i-2] {
				troppa = 1
			}
			nuova[j] = min(riga[j]+troppa, nuova[j-1]+1, riga[j-1]+cambio)
			if i > 1 && j > 1 && q[i-1] == w[j-2] && q[i-2] == w[j-1] {
				nuova[j] = min(nuova[j], prec[j-2]+1)
			}
		}
		prec, riga = riga, nuova
	}
	return riga[len(w)], slices.Min(riga)
}

// sparse dice se le lettere di q stanno in ordine dentro nome, e quante altre
// ci cadono in mezzo: perdona i refusi, e solo sul nome.
func sparse(nome, q string) (int, bool) {
	i, buchi := 0, 0
	for j := 0; j < len(nome) && i < len(q); j++ {
		if nome[j] == q[i] {
			i++
		} else if i > 0 {
			buchi++
		}
	}
	return buchi, i == len(q)
}

// ---------------------------------------------------------------- ricerca

// trova da' a ogni template che risponde a una parola un valore fra 0 e poco
// piu' di 1. inCorso dice che la parola e' l'ultima e puo' essere a meta'.
func trova(q string, inCorso bool) (map[int]float64, map[int]motivo) {
	buone := map[string]float64{}
	for _, a := range affini[radice(q)] {
		buone[a] = fattoreAffine
	}
	buone[radice(q)] = 1

	esito, perche := map[int]float64{}, map[int]motivo{}
	for i, vs := range indice {
		var per [nCampi]float64
		var chi [nCampi]motivo
		for _, v := range vs {
			f := buone[v.radice]
			t := tParola
			if f > 0 && f < 1 {
				t = tAffine
			}
			if f == 0 && inCorso && v.campo == cNome && strings.HasPrefix(v.parola, q) {
				f, t = fattoreInCorso, tInizio
			}
			if x := v.peso * f; x > per[v.campo] {
				per[v.campo], chi[v.campo] = x, motivo{v.campo, v.parola, t, v.peso}
			}
		}
		meglio, somma, dove := 0.0, 0.0, 0
		for c, x := range per {
			if x > meglio {
				meglio, dove = x, c
			}
			somma += x
		}
		if meglio > 0 {
			esito[i] = meglio + pesoConferma*(somma-meglio)
			perche[i] = chi[dove]
		}
	}

	// I pezzi di parola: sempre se la parola intera non c'e', e mentre la si
	// scrive finche' quello che c'e' non e' una parola del catalogo.
	if len(esito) == 0 || (inCorso && !note[q]) {
		pezzi(esito, perche, tInizio, func(w string) bool { return strings.HasPrefix(w, q) })
	}
	if len(esito) == 0 && len(q) >= minPezzo {
		pezzi(esito, perche, tPezzo, func(w string) bool { return strings.Contains(w, q) })
	}
	if len(esito) == 0 {
		if vicine := simili(q, inCorso); len(vicine) > 0 {
			for i, vs := range indice {
				for _, v := range vs {
					if x := v.peso * fattoreRefuso; vicine[v.parola] && x > esito[i] {
						esito[i], perche[i] = x, motivo{v.campo, v.parola, tRefuso, v.peso}
					}
				}
			}
		}
	}
	if len(esito) == 0 && len(q) >= minPezzo {
		for i, t := range templates {
			if buchi, ok := sparse(strings.ToLower(t.cercabile()), q); ok {
				esito[i] = fattoreSparso / (1 + float64(buchi)/10)
				perche[i] = motivo{cNome, t.Nome, tSparse, pesoNome}
			}
		}
	}
	return esito, perche
}

func pezzi(esito map[int]float64, perche map[int]motivo, t tipo, va func(string) bool) {
	for i, vs := range indice {
		for _, v := range vs {
			if x := v.peso * fattorePezzo; va(v.parola) && x > esito[i] {
				esito[i], perche[i] = x, motivo{v.campo, v.parola, t, v.peso}
			}
		}
	}
}

// analisi e' una ricerca con tutti i suoi conti: l'ordine dei risultati e, per
// ogni parola, quanto pesa e dove ha trovato ogni template.
type analisi struct {
	parole []string          // le parole che contano, senza le vuote
	rare   []float64         // quanto vale ciascuna: piu' e' rara, piu' decide
	per    []map[int]float64 // per parola: quanto risponde ogni template
	perche []map[int]motivo  // per parola: dove l'ha trovato
	nome   map[int]float64   // il moltiplicatore del nome scritto intero
	punti  map[int]float64   // il totale di ogni template in lista
	vis    []int             // i template in lista, dal migliore
}

// cerca restituisce gli indici dei template che rispondono, dal migliore. Se
// non c'e' scritta nessuna parola il secondo valore e' falso.
func cerca(testo string) ([]int, bool) {
	a := analizza(testo)
	if a == nil {
		return nil, false
	}
	return a.vis, true
}

// analizza fa la ricerca e tiene i conti. Senza parole scritte restituisce nil.
func analizza(testo string) *analisi {
	tutte := parole(testo)
	if len(tutte) == 0 {
		return nil
	}
	var ws []string
	for _, w := range tutte {
		if !vuote[w] {
			ws = append(ws, w)
		}
	}
	if len(ws) == 0 {
		// Solo parole vuote: puo' essere l'inizio di un nome ("What in...").
		ws = tutte
	}
	ultima := len(ws) - 1
	aperta := !strings.HasSuffix(testo, " ")

	a := &analisi{
		parole: ws,
		rare:   make([]float64, len(ws)),
		per:    make([]map[int]float64, len(ws)),
		perche: make([]map[int]motivo, len(ws)),
		nome:   map[int]float64{},
		punti:  map[int]float64{},
	}
	for k, w := range ws {
		a.per[k], a.perche[k] = trova(w, k == ultima && aperta)
	}
	// Due parole vicine possono essere un'etichetta sola: "star wars" sta nel
	// catalogo come "starwars".
	for k := 1; k < len(ws); k++ {
		unite := ws[k-1] + ws[k]
		for i, vs := range indice {
			for _, v := range vs {
				if v.parola == unite || (k == ultima && aperta && strings.HasPrefix(v.parola, unite)) {
					for _, j := range []int{k - 1, k} {
						if v.peso > a.per[j][i] {
							a.per[j][i], a.perche[j][i] = v.peso, motivo{v.campo, v.parola, tUnite, v.peso}
						}
					}
				}
			}
		}
	}

	type trovato struct {
		i     int
		punti float64
	}
	var ts []trovato
	primo := 0.0
	frase := " " + strings.Join(tutte, " ")
	for k := range ws {
		// Piu' template rispondono a una parola, meno quella parola decide.
		a.rare[k] = math.Log(1 + float64(len(templates)+1)/float64(len(a.per[k])+1))
	}
	for i := range templates {
		punti := 0.0
		for k := range ws {
			punti += a.per[k][i] * a.rare[k]
		}
		if punti == 0 {
			continue
		}
		// Il nome scritto intero, o un suo pezzo di piu' parole. I due casi vanno
		// distinti: "Insanity Wolf" sta anche dentro "Baby Insanity Wolf".
		if strings.TrimRight(nomiPuri[i], " ") == frase {
			a.nome[i] = 3
		} else if len(tutte) > 1 && strings.Contains(nomiPuri[i], frase) {
			a.nome[i] = 2
		}
		if x := a.nome[i]; x > 0 {
			punti *= x
		}
		ts = append(ts, trovato{i, punti})
		a.punti[i] = punti
		primo = max(primo, punti)
	}
	// Stabile: a pari punti resta l'ordine del catalogo, dal piu' usato.
	sort.SliceStable(ts, func(a, b int) bool { return ts[a].punti > ts[b].punti })

	for _, t := range ts {
		if len(ws) > 1 && t.punti < primo*taglio {
			break
		}
		a.vis = append(a.vis, t.i)
	}
	return a
}
