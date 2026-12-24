package main

import tea "github.com/charmbracelet/bubbletea"

// Azione e' una delle cose che si possono fare con il PNG appena scritto.
// Quali siano dipende da dove gira il programma: azioni.go nel terminale,
// web_js.go nel browser.
type Azione struct {
	Nome string
	Fai  func(percorso string) error
	Nota string // il messaggio da mostrare quando e' andata bene
}

type esitoAzione struct {
	nota string
	err  error
}

func eseguiAzione(a Azione, percorso string) tea.Cmd {
	return func() tea.Msg {
		if err := a.Fai(percorso); err != nil {
			return esitoAzione{err: err}
		}
		return esitoAzione{nota: a.Nota}
	}
}
