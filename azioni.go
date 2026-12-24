//go:build !js

package main

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"runtime"
)

var azioni = []Azione{
	{"copy to clipboard", copiaNegliAppunti, "copied"},
	{"open the file", apriFile, "opened"},
	{"open the folder", apriCartella, "revealed"},
}

// copiaNegliAppunti mette nel clipboard l'immagine, non il suo percorso.
func copiaNegliAppunti(percorso string) error {
	switch runtime.GOOS {
	case "darwin":
		return exec.Command("osascript", "-e", fmt.Sprintf(
			`set the clipboard to (read (POSIX file %q) as «class PNGf»)`, percorso)).Run()
	case "linux":
		return exec.Command("xclip", "-selection", "clipboard",
			"-t", "image/png", "-i", percorso).Run()
	default:
		return fmt.Errorf("no clipboard support on %s", runtime.GOOS)
	}
}

func apriFile(percorso string) error {
	switch runtime.GOOS {
	case "darwin":
		return exec.Command("open", percorso).Run()
	case "windows":
		return exec.Command("cmd", "/c", "start", "", percorso).Run()
	default:
		return exec.Command("xdg-open", percorso).Run()
	}
}

// apriCartella mostra il file dentro la cartella, gia' selezionato dove si
// puo'; altrove apre e basta la cartella che lo contiene.
func apriCartella(percorso string) error {
	switch runtime.GOOS {
	case "darwin":
		return exec.Command("open", "-R", percorso).Run()
	case "windows":
		return exec.Command("explorer", "/select,"+percorso).Run()
	default:
		return exec.Command("xdg-open", filepath.Dir(percorso)).Run()
	}
}
