// Le etichette di ricerca dei template: cosa si vede nell'immagine, a cosa
// serve il meme, che umore porta. Servono perche' cercare per nome non basta
// quasi mai: il nome uno se lo ricorda solo se il meme lo conosce gia', mentre
// viene naturale cercare "car", "despair", "choosing the wrong option".
//
// Non si generano qui: stanno scritte in etichette.json, che e' versionato, e
// questo comando si limita a incorporarle nel catalogo. Cosi' rifare
// templates.json non costa niente e non richiede nessuna chiave.
package main

import (
	"encoding/json"
	"fmt"
	"os"
)

const fileEtichette = "etichette.json"

type etichette struct {
	Oggetti     []string           `json:"oggetti,omitempty"`
	Scena       []string           `json:"scena,omitempty"`
	Significato []string           `json:"significato,omitempty"`
	Situazioni  []string           `json:"situazioni,omitempty"`
	Mood        map[string]float64 `json:"mood,omitempty"`
	Sinonimi    []string           `json:"sinonimi,omitempty"`
}

func (e etichette) vuota() bool {
	return len(e.Oggetti) == 0 && len(e.Scena) == 0 && len(e.Significato) == 0 && len(e.Situazioni) == 0 && len(e.Mood) == 0 && len(e.Sinonimi) == 0
}

// etichetta versa in ogni template le sue parole di ricerca. Un template senza
// etichette non e' un errore: resta cercabile per nome, come prima.
func etichetta(elenco []template) {
	tag := map[string]etichette{}
	b, err := os.ReadFile(fileEtichette)
	if err != nil {
		fmt.Printf("  etichette: %s non c'e', catalogo cercabile solo per nome\n", fileEtichette)
		return
	}
	if err := json.Unmarshal(b, &tag); err != nil {
		esci(fmt.Errorf("%s: %w", fileEtichette, err))
	}

	var messe int
	for i := range elenco {
		e, ok := tag[elenco[i].Slug]
		if !ok || e.vuota() {
			continue
		}
		elenco[i].Oggetti = e.Oggetti
		elenco[i].Scena = e.Scena
		elenco[i].Significato = e.Significato
		elenco[i].Situazioni = e.Situazioni
		elenco[i].Mood = e.Mood
		elenco[i].Sinonimi = e.Sinonimi
		messe++
	}
	fmt.Printf("  etichette: %d template su %d\n", messe, len(elenco))
}
