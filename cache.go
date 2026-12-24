//go:build !js

package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

// Nel terminale immagini e storico stanno nella cartella cache dell'utente.

func cartellaCache() string {
	base, err := os.UserCacheDir()
	if err != nil {
		base = os.TempDir()
	}
	return filepath.Join(base, "meme")
}

func percorsoImg(slug string) string {
	return filepath.Join(cartellaCache(), "immagini", slug+".jpg")
}

func apriCache(slug string) (io.ReadCloser, error) {
	return os.Open(percorsoImg(slug))
}

func inCache(slug string) bool {
	st, err := os.Stat(percorsoImg(slug))
	return err == nil && st.Size() > 0
}

// scaricaInCache scrive prima un file .part e poi lo rinomina, cosi' un
// download interrotto non lascia mezza immagine che le volte dopo sembrerebbe
// buona.
func scaricaInCache(t Template) error {
	dest := percorsoImg(t.Slug)
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return err
	}

	c := &http.Client{Timeout: 30 * time.Second}
	r, err := c.Get(t.URL)
	if err != nil {
		return err
	}
	defer r.Body.Close()
	if r.StatusCode != http.StatusOK {
		return fmt.Errorf("%s: %s", t.Nome, r.Status)
	}

	tmp := dest + ".part"
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	if _, err := io.Copy(f, r.Body); err != nil {
		f.Close()
		os.Remove(tmp)
		return err
	}
	if err := f.Close(); err != nil {
		os.Remove(tmp)
		return err
	}
	return os.Rename(tmp, dest)
}

func percorsoRecenti() string {
	return filepath.Join(cartellaCache(), "recenti.json")
}

func leggiRecenti() ([]byte, error) {
	return os.ReadFile(percorsoRecenti())
}

func scriviRecenti(b []byte) {
	if os.MkdirAll(cartellaCache(), 0o755) == nil {
		os.WriteFile(percorsoRecenti(), b, 0o644)
	}
}
