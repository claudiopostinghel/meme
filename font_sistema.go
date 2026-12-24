//go:build !js

package main

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

const perchéAnton = "Captions use Anton, a free font that looks like Impact. Impact isn't installed here, and its license doesn't let meme ship it."

// impactDiSistema cerca Impact fra i caratteri installati: macOS lo tiene in
// Supplemental, Windows in Fonts, su Linux arriva con i core fonts di Microsoft.
func impactDiSistema() []byte {
	casa, _ := os.UserHomeDir()
	var cartelle []string
	aggiungi := func(base string, resto ...string) {
		if base != "" {
			cartelle = append(cartelle, filepath.Join(append([]string{base}, resto...)...))
		}
	}
	aggiungi("/System/Library/Fonts/Supplemental")
	aggiungi("/Library/Fonts")
	aggiungi(casa, "Library", "Fonts")
	aggiungi(os.Getenv("WINDIR"), "Fonts")
	aggiungi(os.Getenv("LOCALAPPDATA"), "Microsoft", "Windows", "Fonts")
	aggiungi("/usr/share/fonts")
	aggiungi("/usr/local/share/fonts")
	aggiungi(casa, ".local", "share", "fonts")
	aggiungi(casa, ".fonts")

	for _, c := range cartelle {
		if b := cercaIn(c); b != nil {
			return b
		}
	}
	return nil
}

// cercaIn scende al massimo tre cartelle sotto radice: su Linux i caratteri
// stanno in sottocartelle come truetype/msttcorefonts.
func cercaIn(radice string) []byte {
	var trovato []byte
	filepath.WalkDir(radice, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return fs.SkipDir
		}
		if d.IsDir() {
			if p != radice && strings.Count(strings.TrimPrefix(p, radice), string(filepath.Separator)) > 3 {
				return fs.SkipDir
			}
			return nil
		}
		if strings.EqualFold(d.Name(), "impact.ttf") {
			if b, err := os.ReadFile(p); err == nil {
				trovato = b
				return fs.SkipAll
			}
		}
		return nil
	})
	return trovato
}
