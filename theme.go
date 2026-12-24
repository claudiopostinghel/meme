package main

import "github.com/charmbracelet/lipgloss"

var (
	cAccento = lipgloss.Color("#B48CF2")
	cRosa    = lipgloss.Color("#F27CC5")
	cFioco   = lipgloss.AdaptiveColor{Light: "#8A8A99", Dark: "#6E6E80"}
	cLinea   = lipgloss.AdaptiveColor{Light: "#D0D0DA", Dark: "#3A3A48"}
	cOk      = lipgloss.Color("#5FD68A")
	cErr     = lipgloss.Color("#F2666E")

	sTitolo = lipgloss.NewStyle().Bold(true).Foreground(cAccento)
	sFioco  = lipgloss.NewStyle().Foreground(cFioco)
	sLinea  = lipgloss.NewStyle().Foreground(cLinea)
	sSel    = lipgloss.NewStyle().Bold(true).Foreground(cRosa)
	sVoce   = lipgloss.NewStyle()
	sTasto  = lipgloss.NewStyle().Foreground(cAccento)
	sOk     = lipgloss.NewStyle().Bold(true).Foreground(cOk)
	sErr    = lipgloss.NewStyle().Bold(true).Foreground(cErr)

	// La didascalia imita il testo dei meme: maiuscolo, bianco, centrato.
	sDidascalia = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FFFFFF"))
	sEtichetta  = lipgloss.NewStyle().Foreground(cAccento)
)
