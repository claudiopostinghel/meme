package main

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// Le tre fasi nell'ordine in cui si attraversano, che e' anche l'ordine in cui
// stanno scritte in cima. Passando avanti la fila non si rimescola: cambia
// solo quale delle tre e' in grassetto.
var fasi = []string{"Select", "Write It", "Done"}

// Quanto la cornice si mangia in larghezza: una colonna di bordo e una di
// riempimento per lato.
const bordiCornice = 4

// intestazione e' la fila delle fasi al centro, con i tasti che portano
// indietro a sinistra e quello che porta avanti a destra: la posizione dice
// gia' da sola in che verso si va. Dove i tre pezzi non ci stanno sulla stessa
// riga i tasti vanno sotto, ai due lati: sono l'unico posto dove
// l'interfaccia si spiega, tagliarli sarebbe peggio che spendere una riga.
func intestazione(fase, sx, dx string, largh int) string {
	dentro := largh - bordiCornice
	c := fila(fase)
	wS, wC, wD := lipgloss.Width(sx), lipgloss.Width(c), lipgloss.Width(dx)
	var corpo string
	// Il centro e' centrato sulla cornice, non su quel che avanza fra i
	// tasti: passando da uno stato all'altro i tasti cambiano larghezza e le
	// fasi si sposterebbero sotto gli occhi.
	if a := (dentro-wC)/2 - wS; a >= 2 && dentro-wS-a-wC-wD >= 2 {
		corpo = sx + strings.Repeat(" ", a) + c +
			strings.Repeat(" ", dentro-wS-a-wC-wD) + dx
	} else if d := dentro - wS - wD; d >= 2 {
		corpo = lipgloss.PlaceHorizontal(dentro, lipgloss.Center, c) +
			"\n" + sx + strings.Repeat(" ", d) + dx
	} else {
		corpo = lipgloss.PlaceHorizontal(dentro, lipgloss.Center, c) +
			"\n" + sx + "\n" + strings.Repeat(" ", max(0, dentro-wD)) + dx
	}
	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).BorderForeground(cLinea).
		Padding(0, 1).Width(largh - 2).
		Render(corpo)
}

func fila(fase string) string {
	var out []string
	for _, f := range fasi {
		st := sFioco
		if f == fase {
			st = sTitolo
		}
		out = append(out, st.Render(strings.ToLower(f)))
	}
	return strings.Join(out, sFioco.Render(" › "))
}
