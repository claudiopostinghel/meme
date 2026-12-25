package main

import (
	"fmt"
	"image"
	_ "image/png"
	"os"
	"path/filepath"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func tasto(m model, k tea.KeyMsg) model {
	mm, _ := m.Update(k)
	return mm.(model)
}

func runes(s string) tea.KeyMsg {
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)}
}

// TestFrame rende alcune schermate su una finestra finta e le salva, cosi' si
// possono guardare senza un terminale vero.
func TestFrame(t *testing.T) {
	dir := os.Getenv("FRAMEDIR")
	if dir == "" {
		t.Skip("FRAMEDIR non impostata")
	}
	m := nuovoModel()
	m.w, m.h = 110, 32

	salva := func(nome string, m model) {
		if err := os.WriteFile(filepath.Join(dir, nome), []byte(m.View()), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	salva("1-lista.ansi", m)

	// Con qualche meme gia' usato la lista si apre sulla sezione dei recenti.
	mr := m
	mr.rec = []string{"spongebob", "fry", "mordor"}
	mr.aggiornaVis()
	salva("1b-recenti.ansi", mr)

	m2 := tasto(m, runes("spongebob"))
	salva("2-filtro.ansi", m2)

	m3 := tasto(m2, tea.KeyMsg{Type: tea.KeyEnter})
	m3 = tasto(m3, runes("it works on my machine"))
	salva("3-frasi.ansi", m3)

	// Un invio per campo: quante righe vuole il template lo dice il template.
	m4 := m3
	for i := 0; i < len(m4.campi); i++ {
		m4 = tasto(m4, tea.KeyMsg{Type: tea.KeyEnter})
	}
	if m4.st != statoGenero {
		t.Fatalf("stato atteso genero, ho %v", m4.st)
	}
	salva("4-genero.ansi", m4)

	mm, _ := m4.Update(fineGenerazione{percorso: "/tmp/meme-spongebob-421337.png"})
	m5 := mm.(model)
	salva("5-fatto.ansi", m5)

	// Con una freccia si scorrono le azioni, e la seconda e' selezionata.
	m6 := tasto(m5, tea.KeyMsg{Type: tea.KeyDown})
	if m6.az != 1 {
		t.Errorf("azione scelta %d, attesa 1", m6.az)
	}
	salva("6-azioni.ansi", m6)
}

// TestGenera scrive un PNG vero e controlla che sia un PNG con le stesse
// dimensioni del template di partenza.
func TestGenera(t *testing.T) {
	t.Setenv("HOME", t.TempDir()) // niente Downloads: si finisce nel temporaneo
	tpl := templates[indiceDi("mordor")]
	p, err := genera(tpl, []string{"one does not simply", "write a test"})
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(p)

	f, err := os.Open(p)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	cfg, formato, err := image.DecodeConfig(f)
	if err != nil {
		t.Fatal(err)
	}
	if formato != "png" {
		t.Errorf("formato %s, atteso png", formato)
	}
	orig, _ := carica(tpl.Slug)
	if cfg.Width != orig.Bounds().Dx() || cfg.Height != orig.Bounds().Dy() {
		t.Errorf("dimensioni %dx%d, attese %dx%d",
			cfg.Width, cfg.Height, orig.Bounds().Dx(), orig.Bounds().Dy())
	}
}

// TestAnteprimaPPM tira fuori l'immagine ridotta cosi' com'e' data al
// terminale, per controllare a occhio che si riconosca.
func TestAnteprimaPPM(t *testing.T) {
	dir := os.Getenv("FRAMEDIR")
	if dir == "" {
		t.Skip("FRAMEDIR non impostata")
	}
	for _, slug := range []string{"mordor", "grumpycat", "db"} {
		img, err := carica(slug)
		if err != nil {
			t.Fatal(err)
		}
		w, h := 60, 52
		px := riduci(img, w, h)
		f, err := os.Create(filepath.Join(dir, slug+".ppm"))
		if err != nil {
			t.Fatal(err)
		}
		fmt.Fprintf(f, "P6\n%d %d\n255\n", w, h)
		buf := make([]byte, 0, w*h*3)
		for _, c := range px {
			buf = append(buf, byte(c[0]), byte(c[1]), byte(c[2]))
		}
		f.Write(buf)
		f.Close()
	}
}

// TestRiquadriPPM mostra dove finira' il testo: la stessa immagine con i
// riquadri marcati, il primo acceso al minimo e al massimo del respiro.
func TestRiquadriPPM(t *testing.T) {
	dir := os.Getenv("FRAMEDIR")
	if dir == "" {
		t.Skip("FRAMEDIR non impostata")
	}
	scrivi := func(nome string, px []rgb, w, h int) {
		f, err := os.Create(filepath.Join(dir, nome))
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		fmt.Fprintf(f, "P6\n%d %d\n255\n", w, h)
		buf := make([]byte, 0, w*h*3)
		for _, c := range px {
			buf = append(buf, byte(c[0]), byte(c[1]), byte(c[2]))
		}
		f.Write(buf)
	}
	for _, slug := range []string{"db", "mordor", "exit"} {
		tpl := templates[indiceDi(slug)]
		img, err := carica(slug)
		if err != nil {
			t.Fatal(err)
		}
		w, h := 80, 70
		var rq []riquadro
		for i, fr := range tpl.Frasi {
			rq = append(rq, riquadro{X: fr.X, Y: fr.Y, L: fr.L, A: fr.A, acceso: i == 0})
		}
		for nome, passo := range map[string]int{"-giu": 0, "-su": passiRespiro / 2} {
			px := riduci(img, w, h)
			marca(px, w, h, rq, passo)
			scrivi(slug+nome+".ppm", px, w, h)
		}
	}
}

// TestAvantiIndietro controlla che dalla schermata finale si torni a
// correggere le frasi senza perderle: e' tutto il senso dell'andare indietro.
func TestAvantiIndietro(t *testing.T) {
	m := nuovoModel()
	m.w, m.h = 110, 32
	// Un template a tre righe, cercato per nome intero: il primo risultato non
	// cambia quando il catalogo cresce.
	m = tasto(m, runes("distracted boyfriend"))
	m = tasto(m, tea.KeyMsg{Type: tea.KeyEnter})
	m = tasto(m, runes("prima riga"))

	// Tab e shift+tab girano fra i campi senza cambiare stato.
	m = tasto(m, tea.KeyMsg{Type: tea.KeyTab})
	if m.focus != 1 {
		t.Fatalf("tab non ha spostato il fuoco: %d", m.focus)
	}
	m = tasto(m, tea.KeyMsg{Type: tea.KeyShiftTab})
	if m.focus != 0 || m.st != statoFrasi {
		t.Fatalf("shift+tab: fuoco %d, stato %v", m.focus, m.st)
	}

	for i := 0; i < len(m.campi); i++ {
		m = tasto(m, tea.KeyMsg{Type: tea.KeyEnter})
	}
	mm, _ := m.Update(fineGenerazione{percorso: "/tmp/meme.png"})
	m = mm.(model)
	if m.st != statoFatto {
		t.Fatalf("stato atteso fatto, ho %v", m.st)
	}

	m = tasto(m, tea.KeyMsg{Type: tea.KeyShiftTab})
	if m.st != statoFrasi {
		t.Fatalf("shift+tab dalla schermata finale: stato %v", m.st)
	}
	if got := m.campi[0].Value(); got != "prima riga" {
		t.Errorf("la frase e' andata persa: %q", got)
	}
}

// TestCursoreInCima: cambiando la ricerca la selezione torna sul primo.
func TestCursoreInCima(t *testing.T) {
	m := nuovoModel()
	m.w, m.h = 110, 32
	for range 4 {
		m = tasto(m, tea.KeyMsg{Type: tea.KeyDown})
	}
	m = tasto(m, runes("cat"))
	if m.cur != 0 {
		t.Errorf("dopo aver scritto il cursore sta a %d, atteso 0", m.cur)
	}
	m = tasto(m, tea.KeyMsg{Type: tea.KeyDown})
	if m = tasto(m, tea.KeyMsg{Type: tea.KeyLeft}); m.cur != 1 {
		t.Errorf("muovendosi nel testo la scelta si perde: %d, atteso 1", m.cur)
	}
}
