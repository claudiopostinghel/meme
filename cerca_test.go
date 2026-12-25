package main

import (
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"
)

func slugTrovati(q string) []string {
	var out []string
	vis, _ := cerca(q)
	for _, i := range vis {
		out = append(out, templates[i].Slug)
	}
	return out
}

func TestRadice(t *testing.T) {
	// Ogni riga e' una famiglia: dentro si devono trovare, fra l'una e
	// l'altra no.
	famiglie := []string{
		"car cars", "care cares caring cared", "scare scared scaring",
		"cry cries crying cried", "choose choosing", "celebrate celebrating",
		"box boxes", "glass", "glasses", "news", "new", "ski", "sky", "one",
		"on", "tire tires", "tired", "man men", "bus", "weed", "we", "kiss kisses",
	}
	di := map[string]string{}
	for _, f := range famiglie {
		ws := strings.Fields(f)
		for _, w := range ws {
			if radice(w) != radice(ws[0]) {
				t.Errorf("radice(%q) = %q, attesa %q", w, radice(w), radice(ws[0]))
			}
		}
		if altra, c := di[radice(ws[0])]; c {
			t.Errorf("%q e %q finiscono nella stessa radice", ws[0], altra)
		}
		di[radice(ws[0])] = ws[0]
	}
}

// TestCar e' il difetto da cui e' nata la ricerca a parole: "car" tirava su
// "cartoon", "scarf" e "Picard", 56 meme per cinque automobili.
func TestCar(t *testing.T) {
	r := slugTrovati("car")
	for _, s := range []string{"oprah", "exit", "because", "imsorry", "prop3"} {
		if !slices.Contains(r, s) {
			t.Errorf("car non trova %s: %v", s, r)
		}
	}
	for _, s := range []string{"spongebob", "gru", "facepalm", "hipster", "michael-scott"} {
		if slices.Contains(r, s) {
			t.Errorf("car trova %s, che non c'entra", s)
		}
	}
	if len(r) > 10 {
		t.Errorf("car trova %d meme: %v", len(r), r)
	}
}

// TestNome: il nome scritto per intero mette il suo meme davanti a tutti, e
// scrivendolo una lettera alla volta il meme non sparisce mai dalla lista.
func TestNome(t *testing.T) {
	for _, tt := range templates {
		if r := slugTrovati(tt.Nome); len(r) == 0 || r[0] != tt.Slug {
			t.Errorf("%q non mette per primo %s", tt.Nome, tt.Slug)
		}
		for _, w := range parole(tt.Nome) {
			for n := 1; n <= len(w); n++ {
				if vuote[w[:n]] {
					continue
				}
				if !slices.Contains(slugTrovati(w[:n]), tt.Slug) {
					t.Errorf("scrivendo %q, a %q sparisce %s", w, w[:n], tt.Slug)
				}
			}
		}
	}
}

// TestRefusi: una parola scritta male trova la sua, anche mentre la si scrive,
// ma una parola giusta che il catalogo non ha non ne diventa un'altra.
func TestRefusi(t *testing.T) {
	for q, slug := range map[string]string{
		"buterfly": "pigeon", "butterlfy": "pigeon", "buterf": "pigeon",
		"astronuat": "astronaut", "girlfreind": "db", "spognebob": "spongebob",
		"spongeebob": "spongebob",
	} {
		if r := slugTrovati(q); !slices.Contains(r[:min(5, len(r))], slug) {
			t.Errorf("%q non porta a %s: %v", q, slug, r)
		}
	}
	for _, q := range []string{"monkey", "hello", "crown", "mouse", "horse", "praying", "greek"} {
		if note[q] {
			continue // nel frattempo e' entrata nel catalogo
		}
		if s := simili(q, false); len(s) > 0 {
			t.Errorf("%q e' una parola giusta, e diventa %v", q, s)
		}
	}
}

func TestSenzaParole(t *testing.T) {
	for _, q := range []string{"", "  ", "?!"} {
		if _, ok := cerca(q); ok {
			t.Errorf("%q non dovrebbe contare come ricerca", q)
		}
	}
}

// TestSinonimi: una voce della tabella che non porta a nessuna etichetta non
// serve a niente, e di solito e' un errore di battitura.
func TestSinonimi(t *testing.T) {
	c := map[string]bool{}
	for _, vs := range indice {
		for _, v := range vs {
			c[v.radice] = true
		}
	}
	for k, vs := range affini {
		for _, v := range vs {
			if !c[v] {
				t.Errorf("%s: %q non c'e' in nessuna etichetta", k, v)
			}
		}
	}
}

// TestRicerche misura quante volte chi non ricorda il nome trova il suo meme
// fra i primi cinque. In testdata/ricerche.json ci sono frasi digitate davvero
// su Google e richieste lette in un forum, e altre ipotizzate: di fretta, una
// frase intera, una battuta ricordata a meta', un significato, un'immagine.
// Le soglie stanno poco sotto il misurato: se una scende, l'ultima modifica
// alle etichette o ai pesi ha peggiorato la ricerca.
func TestRicerche(t *testing.T) {
	soglie := map[string]int{
		"google": 80, "forum": 90, "fretta": 90, "frase": 92, "battuta": 84,
		"significato": 78, "immagine": 92,
	}
	b, err := os.ReadFile("testdata/ricerche.json")
	if err != nil {
		t.Fatal(err)
	}
	var casi []struct{ Tipo, Slug, Testo string }
	if err := json.Unmarshal(b, &casi); err != nil {
		t.Fatal(err)
	}
	tot, bene := map[string]int{}, map[string]int{}
	for _, c := range casi {
		tot[c.Tipo]++
		r := slugTrovati(c.Testo)
		if slices.Contains(r[:min(5, len(r))], c.Slug) {
			bene[c.Tipo]++
		} else if testing.Verbose() {
			t.Logf("%s: %q non porta a %s", c.Tipo, c.Testo, c.Slug)
		}
	}
	for tipo, s := range soglie {
		if tot[tipo] == 0 {
			t.Errorf("nessuna ricerca di tipo %s", tipo)
			continue
		}
		p := 100 * bene[tipo] / tot[tipo]
		t.Logf("%-12s %d%% nei primi cinque, su %d", tipo, p, tot[tipo])
		if p < s {
			t.Errorf("%s: %d%% nei primi cinque, soglia %d%%", tipo, p, s)
		}
	}
}
