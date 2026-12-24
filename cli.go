//go:build !js

package main

import (
	"fmt"
	"os"
	"runtime/debug"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

// version la scrive GoReleaser al momento della release; con go install la
// si legge dalle informazioni di build.
var version = ""

func versione() string {
	if version != "" {
		return version
	}
	if bi, ok := debug.ReadBuildInfo(); ok && bi.Main.Version != "" && bi.Main.Version != "(devel)" {
		return strings.TrimPrefix(bi.Main.Version, "v")
	}
	return "dev"
}

const aiuto = `meme: pick a meme by looking at it, right in your terminal.

Run meme with no arguments to open it: the keys you need are on screen.

  -h, --help      show this help
  -v, --version   print the version

https://claudiopostinghel.com/resources/meme/`

func main() {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "-h", "--help", "help":
			fmt.Println(aiuto)
			return
		case "-v", "--version", "version":
			fmt.Println("meme", versione())
			return
		default:
			fmt.Fprintf(os.Stderr, "meme: unknown argument %q\n\n%s\n", os.Args[1], aiuto)
			os.Exit(2)
		}
	}
	p := tea.NewProgram(nuovoModel())
	if _, err := p.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
