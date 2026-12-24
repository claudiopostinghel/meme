//go:build !js

package main

import (
	"os"
	"path/filepath"

	"github.com/fogleman/gg"
)

// salva scrive il PNG e restituisce il percorso del file.
func salva(ctx *gg.Context, nome string) (string, error) {
	percorso := filepath.Join(cartellaUscita(), nome)
	if err := ctx.SavePNG(percorso); err != nil {
		return "", err
	}
	return percorso, nil
}

// cartellaUscita e' Downloads se esiste, cosi' il file si ritrova; altrimenti
// la cartella temporanea.
func cartellaUscita() string {
	if home, err := os.UserHomeDir(); err == nil {
		d := filepath.Join(home, "Downloads")
		if st, err := os.Stat(d); err == nil && st.IsDir() {
			return d
		}
	}
	return os.TempDir()
}
