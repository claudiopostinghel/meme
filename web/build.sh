#!/bin/sh
# Compila meme in WebAssembly per la demo nel browser: web/meme.wasm, piu' il
# wasm_exec.js della stessa versione di Go e le immagini che nel terminale
# stanno dentro il binario e che nel browser arrivano accanto alla pagina.
#
# Bubble Tea v1 e atotto/clipboard non hanno i file per GOOS=js: se ne fa una
# copia temporanea con dentro web/overlay/, e la build la usa al posto
# dell'originale. Il go.mod del progetto non cambia.
set -eu
cd "$(dirname "$0")/.."

go mod download github.com/charmbracelet/bubbletea github.com/atotto/clipboard

tmp=$(mktemp -d)
trap 'chmod -R u+w "$tmp"; rm -rf "$tmp"' EXIT

copia() { # modulo, cartella, file da aggiungere
	cp -R "$(go list -m -f '{{.Dir}}' "$1")" "$tmp/$2"
	chmod -R u+w "$tmp/$2"
	cp "$3" "$tmp/$2/"
	echo "replace $1 => $tmp/$2" >> "$tmp/go.mod"
}

cp go.mod "$tmp/go.mod"
cp go.sum "$tmp/go.sum"
copia github.com/charmbracelet/bubbletea bubbletea web/overlay/tea_js.go
copia github.com/atotto/clipboard clipboard web/overlay/clipboard_js.go

GOOS=js GOARCH=wasm go build -modfile "$tmp/go.mod" -trimpath -ldflags='-s -w' -o web/meme.wasm .

cp "$(go env GOROOT)/lib/wasm/wasm_exec.js" web/
rm -rf web/img && cp -R immagini web/img
sh web/stamp.sh
ls -l web/meme.wasm
