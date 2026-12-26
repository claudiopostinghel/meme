#!/bin/sh
# Mette in index.html una versione per gli script e i fogli di stile. Il CDN
# del sito fa tenere al browser JS e CSS per ore, l'HTML no: una pagina nuova
# con lo script vecchio non parte. La versione e' l'impronta dei file stessi,
# quindi cambia solo quando cambiano loro. build.sh la chiama da se'; dopo aver
# toccato solo demo.js o demo.css basta lanciare questa.
set -eu
cd "$(dirname "$0")"
v=$(cat demo.js demo.css wasm_exec.js vendor/xterm.js vendor/xterm.css | shasum | cut -c1-10)
sed -E "s/\?v=[0-9a-f]+\"/?v=$v\"/g" index.html > index.html.tmp && mv index.html.tmp index.html
echo "index.html: ?v=$v"
