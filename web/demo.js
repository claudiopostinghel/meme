// The page around meme.wasm: a terminal window with xterm.js inside, a tiny
// shell that runs `meme`, and a guided tour that types for you until you press
// a key. The program itself is the Go code of the repository, compiled with
// web/build.sh; it calls the functions of window.memeWeb below and gives the
// page window.memeGo.
(() => {
  "use strict";

  const ROWS = 33;            // the TUI draws 30 lines inline, plus the prompt
  const MIN_COLS = 84;        // under this the layout gets cramped
  const MAX_COLS = 120;
  const FONT = 'Menlo, Monaco, Consolas, "DejaVu Sans Mono", "Liberation Mono", "Courier New", monospace';
  const RECENT_KEY = "meme-demo-recent";
  const SEARCH = "Describe it: scene, mood, name"; // the placeholder of the search field
  const embedded = document.documentElement.classList.contains("embedded");

  const $ = (id) => document.getElementById(id);
  const desk = $("desk");
  const wrap = $("term-wrap");
  const scaler = $("term-scale");
  const win = $("window");
  const title = $("title");
  const tip = $("tip");
  const play = $("play");

  // ------------------------------------------------------------ layout

  // The cell of the terminal as the DOM renderer of xterm.js lays it out: the
  // advance and the line height of the font. (The WebGL renderer would be
  // faster, but on high density screens it can draw at the wrong scale.)
  function cell(size) {
    const s = document.createElement("span");
    s.style.cssText = "position:absolute;visibility:hidden;white-space:pre;line-height:normal";
    s.style.fontFamily = FONT;
    s.style.fontSize = `${size}px`;
    s.textContent = "W".repeat(40);
    document.body.appendChild(s);
    const r = s.getBoundingClientRect();
    s.remove();
    return { w: r.width / 40, h: Math.ceil(r.height) };
  }

  // Pick a font size so the terminal fills the window with a sensible number
  // of columns and its 33 rows fit the screen. On a phone that is impossible:
  // the terminal keeps a desktop width and the whole thing is scaled down.
  function layout() {
    const availW = desk.clientWidth - (embedded ? 28 : 30);
    const availH = innerHeight - (embedded ? 0 : 48) - (desk.offsetHeight - scaler.offsetHeight) - 4;
    let size = 15;
    let c = cell(size);
    while (size > 11 && (Math.floor(availW / c.w) < 90 || c.h * ROWS > availH)) c = cell(--size);
    let cols = Math.floor(availW / c.w);
    let scale = 1;
    if (cols < MIN_COLS) {
      size = 12;
      cols = 92;
      scale = availW / (cols * cell(size).w);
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
      setTitle();
      tipKey = undefined; // the cells moved: place the tip again
      updateTip();
    }, 120);
  });

  // The keyboard goes to the terminal: on its own page from the start, in the
  // project page whenever that page hands the focus to this frame.
  const focusTerm = () => term.textarea && term.textarea.focus({ preventScroll: true });
  window.addEventListener("focus", focusTerm);

  // ------------------------------------------------------------ the shell

  const PROMPT = "\x1b[38;2;110;110;128m~/memes\x1b[0m \x1b[38;2;180;140;242m$\x1b[0m ";
  let mode = "loading"; // loading, shell, meme
  let line = "";

  function setTitle() {
    title.textContent = `memes · ${mode === "meme" ? "meme" : "zsh"} · ${term.cols}×${term.rows}`;
  }

  function prompt() {
    mode = "shell";
    line = "";
    term.write(PROMPT);
    setTitle();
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
    setTitle();
    memeGo.avvia();
  }

  function send(data) {
    if (mode === "shell") shellKey(data);
    else if (mode === "meme") memeGo.tasti(data);
  }

  term.onData((data) => {
    if (tour.running) tour.stop();
    if (counting) dismissPlay();
    if (mode === "shell" && data === "\r" && line.trim() === "meme") ranMeme = true;
    if (mode === "meme" && /^[\x20-\x7e]+$/.test(data)) searched = true;
    send(data);
  });

  // ------------------------------------------------------------ the tour

  const DOWN = "\x1b[B", ESC = "\x1b", ENTER = "\r", TAB = "\t";

  const STEPS = [
    { wait: 500 },
    { type: "meme" },
    { wait: 350 },
    { key: ENTER },
    { wait: 1800 },
    // A mood: the strongest moods first.
    { type: "despair" },
    { wait: 2300 },
    // Templates outside the binary download on first use, then stay cached.
    { key: DOWN },
    { wait: 1900 },
    { key: DOWN },
    { wait: 1900 },
    { key: ESC },
    { wait: 400 },
    // The scene, as you remember it.
    { type: "guy stares at girl in red dress" },
    { wait: 2300 },
    { key: ENTER },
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
    { end: true },
  ];

  const tour = {
    running: false,
    timer: 0,
    i: 0,
    start() {
      this.running = true;
      this.i = 0;
      this.next();
    },
    stop() {
      this.running = false;
      clearTimeout(this.timer);
      updateTip();
    },
    next() {
      if (!this.running) return;
      const s = STEPS[this.i++];
      if (!s || s.end) return this.stop();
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

  // The tour doesn't start by itself: once the program is ready and the
  // terminal is on screen, a Play button fills up in five seconds and then
  // starts it. A click starts it at once; a key pressed in the terminal
  // takes the button away and leaves the keyboard to you.
  let ready = false, seen = false, offered = false, counting = false;
  function maybeStart() {
    if (!ready || !seen || offered) return;
    offered = true;
    counting = true;
    play.hidden = false;
    play.classList.add("is-counting");
    updateTip();
  }
  // In the project page the keyboard moves to the demo only on a click: the
  // five seconds running out must not take it from the page.
  function startTour(e) {
    if (!counting) return;
    dismissPlay();
    tour.start();
    if (!embedded || e.type === "click") focusTerm();
  }
  function dismissPlay() {
    counting = false;
    play.hidden = true;
    play.classList.remove("is-counting");
    updateTip();
  }
  play.addEventListener("click", startTour);
  $("play-fill").addEventListener("animationend", startTour);
  new IntersectionObserver((entries) => {
    if (entries.some((e) => e.isIntersecting)) {
      seen = true;
      maybeStart();
    }
  }, { threshold: 0.35 }).observe(wrap);

  // ------------------------------------------------------------ where to type

  // A tip points at the place that takes your words: the search field while
  // it is empty, until you have typed in it, and the prompt while it waits
  // for `meme`. It shows after a moment, so it doesn't flicker during the tour.
  const TIP_DELAY = 600;
  let searched = false, ranMeme = false;
  let tipKey = null, tipTimer = 0, tipFrame = 0;

  function find(text) {
    const b = term.buffer.active;
    for (let y = 0; y < term.rows; y++) {
      const l = b.getLine(b.viewportY + y);
      const x = l ? l.translateToString(true).indexOf(text) : -1;
      if (x >= 0) return { x, y };
    }
    return null;
  }

  function tipTarget() {
    if (mode === "meme" && !searched) {
      const at = find(SEARCH);
      if (at) return { side: "below", x: at.x, y: at.y, text: "Type here: a scene, a mood or a name" };
    }
    if (mode === "shell" && line === "" && !tour.running && !counting && !ranMeme) {
      const b = term.buffer.active;
      return { side: "right", x: b.cursorX, y: b.cursorY, text: "Type meme, then press enter" };
    }
    return null;
  }

  // The tip lives outside the window, in page coordinates, so it can sit on
  // the desk: left of the search field, pointing at it, when the desk has
  // room for it; otherwise under the field. In the project page the window
  // fills the frame, so there it is always under. key is what the tip was
  // scheduled for: if the screen changed meanwhile, the tip stays hidden,
  // even when the change lands in the same frame.
  function placeTip(t, key) {
    const screen = wrap.querySelector(".xterm-screen");
    if (!screen || key !== tipKey) return;
    const r = screen.getBoundingClientRect();
    const cw = r.width / term.cols;
    const ch = r.height / term.rows;
    const x0 = r.left + scrollX, y0 = r.top + scrollY;
    tip.textContent = t.text;
    let side = t.side;
    if (side === "below" && !embedded) {
      tip.className = "tip tip-left";
      const room = win.getBoundingClientRect().left - 14;
      if (room >= tip.offsetWidth + 6) side = "left";
    }
    tip.className = `tip tip-${side}`;
    if (side === "left") {
      tip.style.left = `${win.getBoundingClientRect().left + scrollX - 14 - tip.offsetWidth}px`;
      tip.style.top = `${y0 + (t.y + 0.5) * ch}px`;
    } else if (side === "below") {
      tip.style.left = `${x0 + t.x * cw - 8}px`;
      tip.style.top = `${y0 + (t.y + 1) * ch + 8}px`;
    } else {
      tip.style.left = `${x0 + t.x * cw + 12}px`;
      tip.style.top = `${y0 + (t.y + 0.5) * ch}px`;
    }
    requestAnimationFrame(() => {
      if (key === tipKey) tip.classList.add("is-on");
    });
  }

  function updateTip() {
    const t = mode === "loading" ? null : tipTarget();
    const key = t ? `${t.side}:${t.x}:${t.y}` : null;
    if (key === tipKey) return;
    tipKey = key;
    clearTimeout(tipTimer);
    tip.classList.remove("is-on");
    if (t) tipTimer = setTimeout(() => placeTip(t, key), TIP_DELAY);
  }

  term.onRender(() => {
    cancelAnimationFrame(tipFrame);
    tipFrame = requestAnimationFrame(updateTip);
  });

  // ------------------------------------------------------------ the bridge

  let image = null; // { blob, url, name }: the last PNG, for the actions

  window.memeWeb = {
    pronto() {
      ready = true;
      term.write("\r\x1b[2K");
      prompt();
      if (!embedded) focusTerm();
      maybeStart();
    },
    scrivi(u8) { term.write(u8); },
    dimensioni() { return [term.cols, term.rows]; },
    uscito() {
      term.write("\r\n");
      prompt();
    },
    // The search explains its ranking here; this page has no room for it.
    ricerca() {},
    mostra(u8, name) {
      if (image) URL.revokeObjectURL(image.url);
      const blob = new Blob([u8.slice()], { type: "image/png" });
      image = { blob, url: URL.createObjectURL(blob), name };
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

  const DIM = "\x1b[38;2;110;110;128m";

  async function boot() {
    setTitle();
    term.write(`${DIM}Loading meme…\x1b[0m`);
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
        term.write(`\r\x1b[2K${DIM}Loading meme… ${(got / 1e6).toFixed(1)} MB\x1b[0m`);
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
    term.write(`\r\x1b[2K\x1b[38;2;242;102;110mThe demo could not start in this browser: ${String(err)}\x1b[0m\r\n`);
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
