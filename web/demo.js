// The page around meme.wasm: an xterm.js terminal, a tiny shell that runs
// `meme`, a guided tour that types for you until you press a key, and the two
// side panels. The program itself is the Go code of the repository, compiled
// with web/build.sh; it calls the functions of window.memeWeb below and gives
// the page window.memeGo.
(() => {
  "use strict";

  const ROWS = 33;            // the TUI draws 30 lines inline, plus the prompt
  const MIN_COLS = 84;        // under this the layout gets cramped
  const MAX_COLS = 120;
  const FONT = 'Menlo, Monaco, Consolas, "DejaVu Sans Mono", "Liberation Mono", "Courier New", monospace';
  const RECENT_KEY = "meme-demo-recent";

  const $ = (id) => document.getElementById(id);
  const wrap = $("term-wrap");
  const scaler = $("term-scale");
  const caption = $("caption");
  const why = $("why");
  const png = $("png");
  const replay = $("replay");

  // ------------------------------------------------------------ layout

  // The width of a cell as the DOM renderer of xterm.js lays it out: the
  // advance of the font. (The WebGL renderer would be faster, but on high
  // density screens it can draw the terminal at the wrong scale.)
  function cellWidth(size) {
    const c = document.createElement("canvas").getContext("2d");
    c.font = `${size}px ${FONT}`;
    return c.measureText("W").width;
  }

  // Pick a font size so the terminal fills its column with a sensible number
  // of columns. On a phone that is impossible: the terminal keeps a desktop
  // width and the whole thing is scaled down to fit.
  function layout() {
    const avail = wrap.clientWidth - 28;
    let size = 15;
    while (size > 11 && Math.floor(avail / cellWidth(size)) < 90) size--;
    let cols = Math.floor(avail / cellWidth(size));
    let scale = 1;
    if (cols < MIN_COLS) {
      size = 12;
      cols = 92;
      scale = avail / (cols * cellWidth(size));
    }
    return { size, cols: Math.min(cols, MAX_COLS), scale };
  }

  let dims = layout();
  const term = new Terminal({
    cols: dims.cols,
    rows: ROWS,
    fontFamily: FONT,
    fontSize: dims.size,
    lineHeight: 1,
    letterSpacing: 0,
    scrollback: 0,
    cursorBlink: false,
    cursorStyle: "bar",
    cursorInactiveStyle: "none",
    customGlyphs: true,
    macOptionIsMeta: true,
    theme: {
      background: "#0d0b14",
      foreground: "#ece8f4",
      cursor: "#b48cf2",
      selectionBackground: "#b48cf244",
    },
  });
  term.open($("terminal"));

  function applyScale() {
    scaler.style.transform = dims.scale < 1 ? `scale(${dims.scale})` : "";
    scaler.style.height = dims.scale < 1 ? `${$("terminal").offsetHeight * dims.scale}px` : "";
  }
  applyScale();

  let resizeTimer = 0;
  window.addEventListener("resize", () => {
    clearTimeout(resizeTimer);
    resizeTimer = setTimeout(() => {
      const next = layout();
      if (next.size !== term.options.fontSize) term.options.fontSize = next.size;
      if (next.cols !== term.cols) {
        term.resize(next.cols, ROWS);
        if (window.memeGo) memeGo.dimensioni(next.cols, ROWS);
      }
      dims = next;
      applyScale();
    }, 120);
  });

  // ------------------------------------------------------------ captions

  function say(html) {
    caption.classList.add("is-fading");
    setTimeout(() => {
      caption.innerHTML = html;
      caption.classList.remove("is-fading");
    }, 220);
  }

  // ------------------------------------------------------------ the shell

  const PROMPT = "\x1b[38;2;110;110;128m~/memes\x1b[0m \x1b[38;2;180;140;242m$\x1b[0m ";
  let mode = "loading"; // loading, shell, meme
  let line = "";

  function prompt() {
    mode = "shell";
    line = "";
    term.write(PROMPT);
  }

  function shellKey(data) {
    if (data === "\r") {
      const cmd = line.trim();
      term.write("\r\n");
      if (cmd === "meme") return runMeme();
      if (cmd !== "") term.write(`zsh: command not found: ${cmd}\r\n\x1b[2mtry: meme\x1b[0m\r\n`);
      return prompt();
    }
    if (data === "\x7f") {
      if (line.length > 0) {
        line = line.slice(0, -1);
        term.write("\b \b");
      }
      return;
    }
    if (data === "\x03") {
      term.write("^C\r\n");
      return prompt();
    }
    if (/^[\x20-\x7e]+$/.test(data)) {
      line += data;
      term.write(data);
    }
  }

  function runMeme() {
    mode = "meme";
    memeGo.avvia();
  }

  function send(data) {
    if (mode === "shell") shellKey(data);
    else if (mode === "meme") memeGo.tasti(data);
  }

  term.onData((data) => {
    if (tour.running) tour.stop(true);
    send(data);
  });

  // ------------------------------------------------------------ the tour

  const DOWN = "\x1b[B", ESC = "\x1b", ENTER = "\r", TAB = "\t";

  const STEPS = [
    { wait: 500 },
    { say: "<b>meme</b> is a terminal app. It opens inline, under your prompt." },
    { type: "meme" },
    { wait: 350 },
    { key: ENTER },
    { wait: 1600 },
    { say: "Search by feeling: <b>despair</b> hits a mood tag, the strongest moods first." },
    { type: "despair" },
    { wait: 2300 },
    { say: "Templates outside the binary download on first use, then stay cached." },
    { key: DOWN },
    { wait: 1900 },
    { say: "Every preview is drawn with ▀ half blocks: two pixels per character." },
    { key: DOWN },
    { wait: 1900 },
    { key: ESC },
    { wait: 400 },
    { say: "No need to remember names: describe what you see, in your own words." },
    { type: "guy stares at girl in red dress" },
    { wait: 2300 },
    { key: ENTER },
    { say: "Each caption gets its box from the template's config. The one you are writing breathes." },
    { wait: 1700 },
    { type: "a new framework" },
    { wait: 500 },
    { key: TAB },
    { type: "me" },
    { wait: 500 },
    { key: TAB },
    { type: "the one that works" },
    { wait: 900 },
    { key: ENTER },
    { say: "The PNG comes from the same Go code: outline, and a font that shrinks until the text fits." },
    { wait: 3200 },
    { say: "Your turn. Click the terminal: <b>esc</b> goes back to the captions, <b>n</b> starts over." },
    { end: true },
  ];

  const tour = {
    running: false,
    timer: 0,
    i: 0,
    start() {
      this.running = true;
      this.i = 0;
      replay.hidden = false;
      this.next();
    },
    stop(byUser) {
      this.running = false;
      clearTimeout(this.timer);
      if (byUser) say("You have the keyboard. <b>↑ ↓</b> move, type to search, <b>enter</b> picks.");
    },
    next() {
      if (!this.running) return;
      const s = STEPS[this.i++];
      if (!s || s.end) {
        this.running = false;
        return;
      }
      if (s.say) {
        say(s.say);
        return this.next();
      }
      if (s.wait) {
        this.timer = setTimeout(() => this.next(), s.wait);
        return;
      }
      if (s.key) {
        send(s.key);
        this.timer = setTimeout(() => this.next(), 120);
        return;
      }
      if (s.type) {
        const chars = [...s.type];
        const tick = () => {
          if (!this.running) return;
          if (chars.length === 0) return this.next();
          send(chars.shift());
          this.timer = setTimeout(tick, 55 + Math.random() * 70);
        };
        tick();
      }
    },
  };

  replay.addEventListener("click", () => {
    tour.stop(false);
    const restart = () => {
      term.reset();
      clearPanels();
      prompt();
      tour.start();
    };
    if (mode === "meme") {
      afterExit = restart;
      memeGo.ferma();
    } else {
      restart();
    }
  });

  // Start the tour when the terminal is on screen, once.
  let ready = false, seen = false;
  function maybeStart() {
    if (ready && seen && !tour.running && tour.i === 0) tour.start();
  }
  new IntersectionObserver((entries) => {
    if (entries.some((e) => e.isIntersecting)) {
      seen = true;
      maybeStart();
    }
  }, { threshold: 0.35 }).observe(wrap);

  // ------------------------------------------------------------ panels

  const FIELD = {
    name: "name", mood: "mood", synonym: "synonym", keyword: "keyword", meaning: "meaning",
    situation: "situation", object: "object", scene: "scene", example: "example caption",
  };
  const KIND = {
    related: "related word", start: "start of a word", piece: "part of a word",
    typo: "typo", letters: "letters in order", joined: "two words as one",
  };

  const esc = (s) => String(s).replace(/[&<>"]/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;" })[c]);

  function renderWhy(data) {
    if (!data.words.length) {
      why.innerHTML = '<p class="mute">Type in the search field: a name, a feeling, or what happens in the picture. Every template carries six kinds of tags: what is in the picture, who does what, when people post it, what it means, its mood with a strength, and its other names.</p>';
      return;
    }
    const words = data.words.map((w) =>
      `<li><b>${esc(w.word)}</b> · in ${w.matches} ${w.matches === 1 ? "template" : "templates"} · weight ${w.weight.toFixed(2)}</li>`).join("");
    const head = `<ul class="words">${words}</ul>`;
    if (!data.results.length) {
      why.innerHTML = head + '<p class="mute">No template matches these words.</p>';
      return;
    }
    const items = data.results.map((r) => {
      const hits = r.words.map((w) => {
        if (!w.found) return `<li>${esc(w.word)} <span class="miss">no match</span></li>`;
        const what = w.value && w.value !== w.word ? ` <q>${esc(w.value)}</q>` : "";
        const kind = KIND[w.kind] ? ` · ${KIND[w.kind]}` : "";
        const strength = w.field === "mood" ? ` · strength ${w.strength.toFixed(2)}` : "";
        return `<li>${esc(w.word)} → <span class="field">${FIELD[w.field] || w.field}</span>${what}${kind}${strength} · +${w.points.toFixed(2)}</li>`;
      }).join("");
      const bonus = r.nameBonus ? `<li><span class="field">name</span> written out · ×${r.nameBonus}</li>` : "";
      return `<li class="result"><div class="result-head"><span class="name">${esc(r.name)}</span><span class="cost">${r.score.toFixed(2)}</span></div><ul class="hits">${hits}${bonus}</ul></li>`;
    }).join("");
    why.innerHTML = `${head}<ul class="results">${items}</ul><p class="summary">${data.matches} of ${data.total} templates in the list</p>`;
  }

  let image = null; // { blob, url, name }

  function renderPng() {
    if (!image) {
      png.innerHTML = '<p class="mute">The PNG appears here. In the terminal it lands in <code>~/Downloads</code>, and one key puts the image itself on the clipboard. Here the captions use Anton, a free look-alike of Impact: a browser can\'t open the fonts on your computer.</p>';
      return;
    }
    png.innerHTML = `<img src="${image.url}" alt="The meme you just made"><p class="png-name">${esc(image.name)}</p><div class="png-actions"><button type="button" data-a="copia">Copy</button><button type="button" data-a="scarica">Download</button><span class="done" id="png-done"></span></div>`;
    png.querySelectorAll("button").forEach((b) => {
      b.addEventListener("click", async () => {
        try {
          await memeWeb[b.dataset.a]();
          $("png-done").textContent = b.dataset.a === "copia" ? "copied" : "downloaded";
        } catch (_) {
          $("png-done").textContent = "not allowed here";
        }
      });
    });
  }

  function clearPanels() {
    if (image) URL.revokeObjectURL(image.url);
    image = null;
    renderPng();
    renderWhy({ words: [], results: [] });
  }

  // ------------------------------------------------------------ the bridge

  let afterExit = null;

  window.memeWeb = {
    pronto() {
      ready = true;
      say("Ready. The real Go program, compiled to WebAssembly.");
      prompt();
      maybeStart();
    },
    scrivi(u8) { term.write(u8); },
    dimensioni() { return [term.cols, term.rows]; },
    uscito() {
      if (afterExit) {
        const f = afterExit;
        afterExit = null;
        return f();
      }
      term.write("\r\n");
      prompt();
    },
    ricerca(json) { renderWhy(JSON.parse(json)); },
    mostra(u8, name) {
      if (image) URL.revokeObjectURL(image.url);
      const blob = new Blob([u8.slice()], { type: "image/png" });
      image = { blob, url: URL.createObjectURL(blob), name };
      renderPng();
    },
    copia() {
      if (!image || !navigator.clipboard || !window.ClipboardItem) return Promise.reject(new Error("no clipboard"));
      return navigator.clipboard.write([new ClipboardItem({ "image/png": image.blob })]);
    },
    scarica() {
      if (!image) throw new Error("no image");
      const a = document.createElement("a");
      a.href = image.url;
      a.download = image.name;
      a.click();
    },
    apri() {
      if (!image) throw new Error("no image");
      window.open(image.url, "_blank", "noopener");
    },
    leggiRecenti() {
      try { return localStorage.getItem(RECENT_KEY); } catch (_) { return null; }
    },
    scriviRecenti(s) {
      try { localStorage.setItem(RECENT_KEY, s); } catch (_) { /* private mode */ }
    },
  };

  // ------------------------------------------------------------ boot

  // Warm the cache for the images the tour opens first. The others it shows
  // are not in img/: they come from memegen, as in the terminal.
  ["db", "cryingfloor"].forEach((s) => fetch(`img/${s}.jpg`).catch(() => {}));

  async function boot() {
    const go = new Go();
    const res = await fetch("meme.wasm");
    if (!res.ok) throw new Error(`meme.wasm: ${res.status}`);

    // Count the bytes as they arrive: the binary is a few megabytes.
    const reader = res.body.getReader();
    const parts = [];
    let got = 0, last = 0;
    for (;;) {
      const { done, value } = await reader.read();
      if (done) break;
      parts.push(value);
      got += value.length;
      if (got - last > 400000) {
        last = got;
        caption.textContent = `Loading the Go program… ${(got / 1e6).toFixed(1)} MB`;
      }
    }
    const bytes = new Uint8Array(got);
    let at = 0;
    for (const p of parts) {
      bytes.set(p, at);
      at += p.length;
    }
    const { instance } = await WebAssembly.instantiate(bytes, go.importObject);
    go.run(instance);
  }

  boot().catch((err) => {
    caption.textContent = "The demo could not start in this browser.";
    term.write(`\x1b[38;2;242;102;110m${String(err)}\x1b[0m\r\n`);
  });

  // ------------------------------------------------------------ hot reload

  // Only while developing on a *.localhost address: reload when a file of the
  // demo changes or the server restarts.
  if (/(^|\.)localhost$/.test(location.hostname)) {
    const files = ["demo.js", "demo.css", "meme.wasm", location.pathname];
    let seenStamp = null;
    setInterval(async () => {
      try {
        const stamps = await Promise.all(files.map(async (f) => {
          const r = await fetch(f, { method: "HEAD", cache: "no-store" });
          return `${r.headers.get("last-modified")}|${r.headers.get("etag")}|${r.headers.get("content-length")}`;
        }));
        const stamp = stamps.join(",");
        if (seenStamp === null) seenStamp = stamp;
        else if (stamp !== seenStamp) location.reload();
      } catch (_) { /* server restarting */ }
    }, 1500);
  }
})();
