# Performance and large files

Back to the [README](../README.md).

## Large files

- **One editing surface for every file size**: a 64 KB page store with a
  block-indexed line table, lines drawn on screen by Gaze itself, so cost tracks
  the screen, not the file. Wrap, selection, undo, find/replace, recovery and
  saving behave the same at any size: 256 MB / 5.5M lines opens in ~2 s using
  ~340 MB, ~0.1 ms per keystroke. Over 16 MiB Gaze asks first; over 2 GiB it
  refuses.
- **Memory-mapped from 8 MiB up**: a plain LF file is mapped, not copied, so its
  bytes stay in the page cache and cost almost no heap. 1 GB / 21.9M lines opens
  in ~2.4 s using ~260 MB (mostly the line index); 2 GB in ~3.9 s using
  ~370 MB. Typing costs the same ~0.4 ms, and untouched pages are never read.
- **Background open**: a slow file reads on its own goroutine while a thin
  progress bar fills at the bottom left and the status line names it; you can
  keep reading or typing in the buffer you had, and Gaze asks before replacing
  it if you changed it.
- **Syntax highlighting** for 15 languages (Go, Rust, C/C++, Python, JavaScript,
  TypeScript, shell, JSON, TOML, YAML, Markdown, INI, Dockerfile, Makefile),
  more from *View → Languages…*; see [Syntax highlighting](#syntax-highlighting).

## Size and memory notes

- No duplicate buffer: dirty state is a flag, not a second copy of the file.
- Only ~35 `canvas.Text` objects exist no matter how big the file is; scrolling
  moves them, so cost tracks the screen. Re-drawing a page costs ~0.3 ms.
- A file of 8 MiB or more with plain LF endings is memory-mapped, its pages
  being string views of the mapping (`unsafe.String`, no copy): the text costs
  address space, not heap, and the kernel decides what stays resident. Anything
  else (CRLF, a BOM, UTF-16, a binary blob) streams into pages instead, because
  it needs normalising or naming as it is read. A 256 MB LF file is the same
  document either way. A mapping is never released (undo history, snapshots and
  in-flight saves hold substrings of it), which is free address space on 64-bit.
- Saves stream the document's pages straight to disk. Line starts sit in blocks
  of 4096, so typing shifts one base per block, not one offset per line: ~0.1 ms
  per keystroke in a 5.5M-line file, while a line break rebuilds that index for
  ~35 ms.
- Word and character counts of a big document run off the UI goroutine
  (debounced), and crash-recovery snapshots stream page by page.
- `runtime/debug.FreeOSMemory` runs after open/save so the resident set does not
  creep up as files are cycled; `debug.SetGCPercent(50)` keeps the idle heap
  small.
- Highlighting adds up to 8 text objects per visible line (a screenful is ~250
  instead of ~35) and ~130 KB to the binary for the embedded definitions and the
  lexer. No new dependencies: `net/http`, needed to fetch a definition, was
  already linked in by Fyne.
- The UI is deliberately slim: a five-button toolbar, a two-row find bar and a
  compact status line, with no extra chrome and no placeholder text.
