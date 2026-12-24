//go:build js

// Gli appunti di testo di atotto/clipboard (li usa textinput per incollare)
// non esistono nel browser: la pagina incolla da se'.

package clipboard

import "errors"

func readAll() (string, error) { return "", errors.New("clipboard: not available") }

func writeAll(string) error { return errors.New("clipboard: not available") }
