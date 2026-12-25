# meme

Pick a meme template by looking at it, find it by what you mean, and write the captions where they go. Right in your terminal.

<a href="https://claudiopostinghel.com/resources/meme/demo/"><img src=".github/demo.gif" width="760" alt="meme in a terminal: searching for despair, then describing the scene of Distracted Boyfriend, writing three captions on it and generating the PNG"></a>

**[Try it in your browser →](https://claudiopostinghel.com/resources/meme/demo/)** The demo is this program, compiled to WebAssembly and running in xterm.js.

## Install

You need a terminal with true color, at least 76×22.

With Homebrew, on macOS:

```sh
brew install claudiopostinghel/tap/meme
```

With Go 1.25 or newer:

```sh
go install github.com/claudiopostinghel/meme@latest
```

Or download the archive for macOS, Linux or Windows from [Releases](https://github.com/claudiopostinghel/meme/releases) and put `meme` somewhere in your `PATH`. Then run `meme`.

Captions are drawn in Impact, taken from the fonts installed on your computer: macOS and Windows have it, and on Linux it comes with the Microsoft core fonts package. Where Impact is missing, meme uses [Anton](https://github.com/googlefonts/AntonFont), a free font that looks like it, and says so when it starts. Impact itself can't ship with meme: its license doesn't allow it.

The PNG lands in `~/Downloads` (or the temp folder) as `meme-<template>-<time>.png`. From the last screen you can copy the image itself to the clipboard (macOS, or Linux with `xclip`), open it, or reveal it in its folder.

## Keys

The frame at the top only shows the keys that matter where you are.

| Where | Keys |
|---|---|
| List | type to search · `↑` `↓` move · `enter` pick · `esc` clear the search, then quit |
| Captions | `tab` `shift+tab` or `↑` `↓` move between lines · `enter` next line, then generate · `esc` back to the list |
| Done | `↑` `↓` choose an action · `enter` run it · `esc` back to the captions, as you left them · `n` new meme · `q` quit |

## How it works

**Search by meaning, not by name.** You remember the name of a meme only if you already know it, so every one of the 255 templates carries six kinds of tags besides its name: what is in the picture, who does what in it, when people post it, what it means, its mood with a strength from 0 to 1, and its other names. That is 10,530 tags in all. Type a name, a feeling, or the scene as you remember it: "guy stares at girl in red dress" puts Distracted Boyfriend first.

- **Whole words, by their root.** "crying", "cries" and "cried" find each other, while "car" no longer finds "cartoon", "scarf" and "Picard" (it went from 56 templates to 8). A piece of a word counts only while you are still typing it, or when no whole word matches.
- **Rare words decide.** A word weighs log(1 + N/n), where n is how many of the N templates it matches: in that sentence "dress" (12 templates) counts more than three times "guy" (173). Words like "the", "that" or "meme" are skipped.
- **Each field has its weight**, and the best one wins. Finding the word in other fields too adds 30% of their weight: it confirms, but never beats a name.

| Where the word matches | Weight |
|---|---|
| name | 1 |
| synonym | 0.85 |
| keyword | 0.75 |
| meaning, situation | 0.7 |
| object in the picture, scene | 0.65 |
| mood | 0.45 to 0.9, higher for a stronger mood |
| example caption | 0.45 |

- **More words, fewer results.** With two words or more, whatever scores under 40% of the first drops out. The full name, written out, triples the score.
- **Synonyms and typos.** A table written by hand, `sinonimi.json`, lets a word find others at 70%: "automobile" finds "car". The direction matters, "animal" finds the dogs but "dog" doesn't find the other animals. Words of five letters or more forgive a missing, doubled or swapped letter ("buterfly", "girlfreind"), even while you type. Letters in order inside the name are the last resort.

`go test -run TestRicerche -v .` measures 1,151 searches from `testdata/ricerche.json` and fails if fewer find their meme in the first five. Of 107 queries people actually typed on Google, 85% do, and so do all 10 requests read on a forum. The other searches were written to cover hurried typing, whole sentences, half-remembered captions, meanings and pictures, and land between 79% and 95%.

**Pictures made of half blocks.** The preview draws two pixels per character with `▀`: the foreground color paints the top pixel, the background the bottom one. Each pixel is the average of the source pixels it covers, which holds up much better than sampling at strong reductions. Decoded images, reduced pixels and rendered rows each have their own cache.

**Captions where they go.** The text boxes come from the `config.yml` of each [memegen](https://github.com/jacebrowning/memegen) template: anchor, size, rotation, color, alignment and style, as fractions of the image. While you write, the boxes are tinted on the preview before the pixels become characters, and the active one breathes on a cosine (14 frames at 90 ms). The PNG uses Impact (or Anton, see above) with an outline whose radius follows the font size, and the size steps down from 85 pt until the wrapped text fits its box. Two details that bit: memegen counts angles counterclockwise and [gg](https://github.com/fogleman/gg) clockwise, and the vertical fit has to use the font height, not the height of the drawn glyphs.

**One binary.** The catalog, the 100 most used images (4.8 MB, resized to 700 px) and the fallback font are embedded with `go:embed`. The other templates download on first use into the user cache folder, together with the list of recent memes.

**The same code in the browser.** Disk, clipboard and the system's "open" are behind build tags: `cache.go`, `uscita.go` and `azioni.go` for the terminal, `web_js.go` for the browser, where the PNG goes to the page and the images come over `fetch`. Bubble Tea v1 has no terminal code for `GOOS=js`, so `web/build.sh` compiles against a temporary copy with the few missing functions added, from `web/overlay/`. The project's own `go.mod` stays as it is.

```sh
web/build.sh                      # web/meme.wasm, wasm_exec.js and the images
cd web && python3 -m http.server  # then open http://localhost:8000
```

## Updating the catalog

```sh
go run ./cmd/aggiorna             # rebuilds templates.json and immagini/
go run ./cmd/aggiorna -embed 40   # fewer embedded images, smaller binary
```

It reads the templates and their text boxes from memegen, ranks them with the 100 memes most used on [imgflip](https://imgflip.com) in the last 30 days, and merges the search tags from `etichette.json`. No API key needed. A new template needs its tags there to be found by meaning; when a word doesn't reach the meme it should, add it to the template's tags, or to `sinonimi.json` if it holds for the whole catalog, and run `TestRicerche` again.

```sh
go test ./...
FRAMEDIR=/tmp/frames go test -run 'TestFrame|TestAnteprimaPPM' ./...   # screens as ANSI files
```

Releases: push a tag like `v1.2.0` and `.github/workflows/release.yml` runs [GoReleaser](https://goreleaser.com), which builds the archives and updates the cask in [claudiopostinghel/homebrew-tap](https://github.com/claudiopostinghel/homebrew-tap).

The code and its comments are in Italian; everything on screen is in English.

## Credits

- Templates, example captions and text boxes: [memegen](https://github.com/jacebrowning/memegen) by Jace Browning (MIT).
- Popularity: the [imgflip](https://imgflip.com) API.
- TUI: [Bubble Tea](https://github.com/charmbracelet/bubbletea), [Bubbles](https://github.com/charmbracelet/bubbles) and [Lip Gloss](https://github.com/charmbracelet/lipgloss) by Charm. Drawing: [gg](https://github.com/fogleman/gg) and [freetype](https://github.com/golang/freetype).
- Fallback font: [Anton](https://github.com/googlefonts/AntonFont) by The Anton Project Authors (SIL Open Font License 1.1, in `font/OFL.txt`).
- Browser terminal: [xterm.js](https://github.com/xtermjs/xterm.js) (MIT, license in `web/vendor/`).
- The idea started from the `meme` command of [nomad-software](https://github.com/nomad-software/meme), whose text drawing this program follows.

## License

MIT, see [LICENSE](LICENSE). The meme images belong to their owners, and the Anton font in `font/` keeps its own license (SIL Open Font License 1.1).
