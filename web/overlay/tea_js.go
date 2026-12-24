//go:build js

// Bubble Tea v1 ha le sue funzioni di terminale solo per Unix e Windows: nel
// browser il terminale e' xterm.js, l'ingresso e l'uscita li passa la pagina e
// le dimensioni arrivano come messaggi. Questo file entra nel pacchetto tea
// solo nella build per il browser, con `go build -overlay` (vedi build.sh).

package tea

import (
	"errors"
	"os"
)

func (p *Program) initInput() error { return nil }

func openInputTTY() (*os.File, error) {
	return nil, errors.New("there is no tty in the browser")
}

const suspendSupported = false

func suspendProcess() {}

func (p *Program) listenForResize(done chan struct{}) { close(done) }
