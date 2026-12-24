package main

import (
	_ "embed"

	"github.com/golang/freetype/truetype"
)

// Impact e' il carattere dei meme, ma la sua licenza non permette di metterlo
// dentro il programma: meme usa quello del sistema, che macOS e Windows hanno
// gia', e altrimenti Anton, libero (SIL Open Font License) e molto simile.
//
//go:embed font/anton.ttf
var fontAnton []byte

var (
	fontCaricato *truetype.Font
	conAnton     bool
)

// caricaFont analizza il carattere una volta sola: Impact se c'e', se no Anton.
func caricaFont() *truetype.Font {
	if fontCaricato != nil {
		return fontCaricato
	}
	if b := impactDiSistema(); b != nil {
		if f, err := truetype.Parse(b); err == nil {
			fontCaricato = f
			return f
		}
	}
	f, err := truetype.Parse(fontAnton)
	if err != nil {
		panic("font/anton.ttf: " + err.Error())
	}
	fontCaricato, conAnton = f, true
	return f
}

// avvisoFont e' la riga che spiega, all'avvio, perche' le didascalie non sono
// in Impact. Vuota quando Impact c'e'.
func avvisoFont() string {
	caricaFont()
	if !conAnton {
		return ""
	}
	return perchéAnton
}
