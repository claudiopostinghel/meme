//go:build !js

package main

import "embed"

// Le immagini dei template piu' usati viaggiano dentro il binario, cosi' la
// lista funziona anche senza rete; le altre si scaricano quando servono. Quali
// siano le decide `go run ./cmd/aggiorna -embed N`.
//
//go:embed immagini/*.jpg
var incluse embed.FS
