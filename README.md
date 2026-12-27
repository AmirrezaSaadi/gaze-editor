# Gaze: a tiny, fast text editor

[![CI](https://github.com/AmirrezaSaadi/gaze-editor/actions/workflows/ci.yml/badge.svg)](https://github.com/AmirrezaSaadi/gaze-editor/actions/workflows/ci.yml)

A small, keyboard-first text editor for the desktop, written in Go with
[Fyne](https://fyne.io). Monospaced editing surface, stock **Light** and **Dark**
themes, and only the day-to-day features you actually reach for: no plugin
system, no bloat.

## Screenshots

| Light theme | Dark theme |
| :---: | :---: |
| [![Gaze editing a Go file in the light theme: tabs, folder tree, line numbers and highlighting](screenshots/light.png)](screenshots/light.png) | [![Gaze editing a Go file in the dark theme: tabs, folder tree, line numbers and highlighting](screenshots/dark.png)](screenshots/dark.png) |

## Features

**Files**

- New, Open, Save, Save As with native dialogs and an unsaved-changes guard.
- **Atomic save**: a synced temp file renamed over the target, keeping
  permissions and symlinks, so a crash cannot truncate your file.
- **Autosave recovery**: dirty buffers (untitled included) snapshot to the cache
  dir and are offered back after a crash.
- **Save guard**: warns when the file changed on disk since it was opened.
- **Line endings and encoding**: LF/CRLF/CR (*File → Line Endings*) and UTF-8,
  UTF-8 BOM, UTF-16 LE/BE (*File → Encoding*) are detected, shown in the status
  bar, normalised for editing and written back in their original form. The
  buffer stays dirty until a save writes the new form. Binary files and UTF-32
  are refused, not corrupted.
- Optional trim of trailing whitespace on save (persisted).
- Drag a file onto the window to open it; recent files (max 10) under
  *File → Open Recent*.
- **Session restore**: a bare launch reopens the open files in their tabs, caret
  included. Window size, theme and preferences persist between runs.

**Tabs and navigation**

- One tab per file. The strip shows the name, a dot for unsaved changes and a
  cross to close; undo history, scroll, caret, language, indentation and
  scrollbar marks belong to the buffer, so switching back is instant.
  `Ctrl+Tab`/`Ctrl+Shift+Tab` cycle, `Ctrl+W` closes (asking on unsaved work),
  `Ctrl+Shift+T` reopens the tab just closed, and an already-open file shows its
  tab instead of being read again.
- **Quick Open** (`Ctrl+P`): open buffers, then recent files not among them.
  Typing narrows by name prefix, folder prefix, name substring, then letters in
  order (`gz` finds `gaze.go`); `Up`/`Down` move, `Enter` opens, `Esc` or *Close*
  returns to the text. Untyped, the list keeps tab order then recent order.
- **Command palette** (`Ctrl+Shift+P`): every menu action by name with its
  shortcut, running the one `Enter` lands on. Rows come from the menu bar
  itself, so a new menu command needs no second list; the language submenu is
  flattened (`Language: Go`).
- **Files sidebar** (`Ctrl+B` or the toolbar button): a tree of one folder.
  The header names it, with buttons to open another folder (remembered) or
  re-read this one. Subdirectories come first, hidden names and folder symlinks
  are skipped; rows carry icons (folders in the accent colour, files by kind:
  code, text, config, shell, image, table, build file, document). Drag its edge
  to resize (140 to 480 px, remembered). Hidden at first, it says so when no
  folder is chosen rather than guessing one.
- **Go to line**, or `file:line:col` on the CLI; `gaze src/` shows `src` in the
  sidebar and opens no buffer.

**Finding**

- **Find & replace** (`Ctrl+F`): wrap-around, match case, regex with `$1`
  groups, persisted history (`Alt+Up`/`Alt+Down`). Works across the whole file;
  while the bar is open the scrollbar ticks once per matching line.
- **Find in Files** (`Ctrl+Shift+F`): searches the sidebar folder (or the edited
  file's folder) and lists `file:line   text`, filling in as the walk goes.
  Match case and regex as in the find bar, with `^`/`$` anchored to a line;
  choosing a line opens the file there. Skips hidden entries, binary files and
  files over 8 MiB, stops at 2000 lines, and abandons an in-flight search on a
  new one or when the dialog closes.

**Editing**

- **Line numbers**: a gutter as wide as the longest number, the caret's line
  brighter; click a number to pick its line, drag to pick several, a wrapped
  line numbered once where it starts. *View → Line Numbers* turns them off
  (remembered) and the layout follows.
- **Smart typing**: a break keeps indentation, opens a level after `{`, `(`, `[`
  or a block colon, and pushes a bracket at the caret to its own line; backspace
  in the margin drops a level. `Tab`/`Shift+Tab` indent or outdent selected
  lines (persisted, on by default).
- **Brackets**: an opener inserts its pair or wraps the selection, a closer
  steps over an existing partner, backspace inside an empty pair removes both,
  `Enter` inside a fresh pair splits it into a block. The caret's bracket and
  partner are boxed; partner search stops after 100,000 characters. Pairing has
  its own persisted preference.
- **Toggle comment** (`Ctrl+/`) from the language definition, with block-comment
  fallback. **Line operations**: indent/outdent, move up/down, duplicate, sort a
  block either way, remove duplicate lines, change case.
- **Undo/redo** covers typing and whole-buffer commands (line operations,
  replace all); cut/copy/paste, select all.
- **Any script**: the cell grid counts display width (CJK two cells, combining
  marks none), so caret, selection, clicks and wrapping land on the glyph.
  Committed input-method text is typed like any other and undoes as one edit.
- **Word wrap** (persisted, word-aware, any file size), **font zoom**
  (persisted), **tooltips** on toolbar and find-bar buttons, and a **live status
  bar** (`line:col · words · chars · EOL · indent · zoom`), counted in the
  background for big files so typing never waits on it.

**Large files**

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

## Command line

```
gaze [options] [file[:line[:col]]]

  -h, --help        show help
  -v, --version     print version
  -                 read a buffer from standard input
```

```sh
gaze notes.txt
gaze main.go:120          # open at line 120
gaze main.go:120:8        # and column 8
gaze draft.md             # a path that does not exist yet is created on save
git diff | gaze           # piped stdin is loaded automatically
```

## Shortcuts

| Action                     | Shortcut                                |
| -------------------------- | --------------------------------------- |
| New / Open / Save          | `Ctrl+N` / `Ctrl+O` / `Ctrl+S`          |
| Save As                    | `Ctrl+Shift+S`                          |
| Find & replace             | `Ctrl+F`                                |
| Find in Files              | `Ctrl+Shift+F`                          |
| Quick Open                 | `Ctrl+P`                                |
| Command palette            | `Ctrl+Shift+P`                          |
| Cycle tabs                 | `Ctrl+Tab` / `Ctrl+Shift+Tab`           |
| Close tab                  | `Ctrl+W`                                |
| Reopen closed tab          | `Ctrl+Shift+T`                          |
| Files sidebar              | `Ctrl+B`                                |
| Toggle comment             | `Ctrl+/`                                |
| Find history               | `Alt+Up` / `Alt+Down`                   |
| Go to line                 | `Ctrl+G`                                |
| Close find bar             | `Esc`                                   |
| Undo / Redo                | `Ctrl+Z` / `Ctrl+Y`                     |
| Cut / Copy / Paste         | `Ctrl+X` / `Ctrl+C` / `Ctrl+V`          |
| Select all                 | `Ctrl+A`                                |
| Indent / Outdent           | `Ctrl+]` / `Ctrl+[`                     |
| Move line up / down        | `Ctrl+Shift+Up` / `Ctrl+Shift+Down`     |
| Duplicate line             | `Ctrl+Shift+D`                          |
| Zoom in / out / reset      | `Ctrl+=` / `Ctrl+-` / `Ctrl+0`          |
| Quit                       | `Ctrl+Q`                                |

## Layout

```
Gaze/
  cmd/gaze/main.go        # CLI parsing (file:line:col, or a folder) + entry point
  internal/editor/
    editor.go             # window wiring, slim toolbar, menus, status, theme
    fileops.go            # file I/O (atomic), recent files, session, geometry
    find.go               # find & replace (literal + regex), history, go-to-line
    autosave.go           # crash-recovery snapshots (streamed from the document)
    document.go           # 64 KB page store, line index, windowed reads
    codeview.go           # the editing surface: drawing, caret, selection, undo
    encoding.go           # UTF-8/UTF-16 detection and byte-order marks
    text.go               # rune/offset/text helpers, line ops, EOL + indent
    filespanel.go         # the folder tree, its rows, its resizable edge
    filesicons.go         # per-language and per-kind icons for the tree (icons/*.svg)
    tooltip.go            # hover tooltips for toolbar/find-bar buttons
  internal/theme/theme.go # Light/Dark selection, font zoom, persistence
  Icon.png                # app icon, rendered from packaging/icon.svg
  packaging/gaze.desktop  # freedesktop launcher for `make install`
  packaging/icon.svg      # icon artwork; `make icon` re-renders Icon.png
```

## Run, build, install

```sh
make run                        # go run ./cmd/gaze
make run ARGS="notes.txt"       # with a file argument
make build                      # stripped, size-optimised binary -> ./gaze
make release                    # build, then UPX-compress if upx is installed
make install                    # -> ~/.local/bin + ~/.local/share/applications
make test                       # go test ./...
make vet                        # go vet ./...
```

`make build` uses `-trimpath`, `-ldflags "-s -w -buildid="` and the
`no_emoji,no_animations` tags: `no_emoji` drops Fyne's bundled 4 MB emoji font
(the system one is used instead) and `no_animations` skips cursor-blink and tap
animations. The binary lands around **20 MB** instead of the ~33 MB a default
`go build` produces, which is the Go runtime plus Fyne's GL driver and bundled
text fonts.

## Syntax highlighting

The language is matched by extension, then by whole file name (`Dockerfile`,
`Makefile`), and shown in the status readout. *View → Syntax Highlighting* turns
it off, *View → Language* overrides the pick for the current file, and
*View → Languages…* lists what is installed and what can be fetched. Colours are
GitHub's token colours per theme variant, so they read on both backgrounds.

**Definitions are data, not code.** A language is a JSON file:

```json
{
  "schema": 1,
  "id": "go",
  "name": "Go",
  "extensions": ["go"],
  "filenames": [],
  "line_comment": ["//"],
  "block_comment": [{"start": "/*", "end": "*/"}],
  "strings": [{"start": "\"", "end": "\"", "escape": "\\"},
              {"start": "`", "end": "`", "multiline": true}],
  "keywords": ["func", "return", "if", "for"],
  "types": ["int", "string"],
  "builtins": ["len", "append"],
  "numbers": true,
  "line_rules": [{"pattern": "^#", "class": "keyword"}]
}
```

`class` is one of `keyword`, `type`, `builtin`, `string`, `number`, `comment`.
A `line_rules` pattern colours the prefix it matches (Markdown headings, YAML
keys, Makefile targets, C preprocessor lines). Patterns go through Go's
`regexp`, which is linear-time, so a definition cannot hang the editor.

The 15 bundled definitions are embedded from `langs/`, and that same directory
is served from GitHub, so a definition can be corrected without a release:

- *Languages… → Check for Downloads* lists what the repository has that you do
  not (checksums in `langs/index.json`); **Install** writes it to
  `~/.config/gaze/languages/`. *Install from File…* takes your own definition
  with no network.
- An installed definition with the same `id` as a built-in replaces it; Remove
  appears only for ones you added.
- Nothing downloads until you ask. The base URL is compiled in, a definition's
  file name must be plain (no paths), the body is capped at 256 KB, and the index
  checksum is verified before writing. Nothing in a definition is executed.

**Cost.** Highlighting is a pure function of a line and the state it starts in,
so CPU cost is the lines on screen: lexing 35 lines is about 20 µs. A coloured
line is up to 8 text runs instead of one, so a full repaint goes from ~0.4 ms to
~0.9 ms, typing stays around ~0.5 ms, and a screenful holds ~84 KB of objects.

Exact up to 100,000 lines. Above that, a language with no multi-line constructs
(JSON, INI, logs) is still exact, since each line is self-contained; one with
them (C, Go, Python) is left plain rather than guessed, because knowing the
state at line 4,000,000 would mean lexing four million lines first.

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

## Known limitations

Most of these are our choices rather than limits of the toolkit; the two under
*The toolkit's* are Fyne's.

### Ours

- A CJK character on a machine with no font for it draws as a one-cell
  replacement box while the grid counts two cells, so the caret drifts on that
  text. A system font with those glyphs fixes both. (Runes the font has are
  counted from its own advance.)
- Tabs expand to the editor's indent width for display, so a file mixing tabs
  and spaces lines up by column, not by tab stop.
- Markdown is approximated: headings, lists, quotes, rules and fences get a
  colour, but inline emphasis (`**bold**`, `*italic*`) and link targets are not
  styled, and nothing is reflowed.
- A language with block comments is not highlighted past 100,000 lines (see
  above); its name is then left out of the readout rather than shown over plain
  text.
- **Find/replace materialises the document once per command**, because `^`, `$`
  and `$1` need the whole text. It is released when the command finishes.
- Move line up/down and duplicate act on the caret's line; indent and outdent
  (`Tab`/`Shift+Tab`) work over a whole multi-line selection.
- Large-file mode (over 16 MiB) keeps trailing whitespace: trimming on save
  would have to rewrite the whole document to mirror it back into the buffer.
- Files over 2 GiB are refused rather than loaded. The limit is the line index
  (4 bytes a line, plus 8 more when wrapping), not the text: a 2 GiB file with
  44M lines needs ~370 MB for it.
- Word wrap is not offered above 8M lines, where the visual-row index would cost
  more than reflowing a file that size is worth; the menu reports it off.
- A memory-mapped file is read through the kernel, so if another program
  truncates it while Gaze has it open, reading past the new end can fault.
- Opening a very large file still stops the window for a moment while the parsed
  document is installed (~0.4 s for 256 MB, ~1.2 s for 1 GB); the reading itself
  happens in the background with a progress readout.
- A second open while one is loading wins: the first read is abandoned rather
  than finishing and installing itself.
- BOM-less UTF-16 is detected and refused with an explanatory message rather
  than decoded, because guessing the byte order of an unmarked file is not safe.

### The toolkit's

- **No IME composition, anywhere in Fyne.** A composing input method (CJK, some
  keyboard layouts) cannot attach to any surface Fyne draws, `widget.Entry`
  included: Fyne has no composition (preedit) API, and its drivers forward
  committed runes only. Fyne's desktop driver sits on GLFW, which has had no IME
  support since 3.1, so this cannot be fixed inside Fyne; an upstream pull
  request that added it (#4614) was closed for that reason, since it needed a
  fork of GLFW as well. Gaze makes the committed runes land on the right cells
  (see the CJK note above).
- **Repeated theme switches used to cost memory**, about 1.5 MB a switch up to a
  45 MB plateau: Fyne drops its own faces, shapes and parsed fonts on a theme
  change, but the text shaper keeps a font for every parse it was handed, and
  go-text gives no way to clear that cache. Reported with a six-line
  reproduction as [fyne-io/fyne#6736](https://github.com/fyne-io/fyne/issues/6736);
  fixed upstream by [#6620](https://github.com/fyne-io/fyne/pull/6620) (a fresh
  shaper when the font cache is cleared) and by emptying the glyph atlas with
  it. Gaze links against that fix: the requirement is a pseudo-version of
  `release/v2.8.x` that carries it ahead of `v2.8.5`, and `go.mod` says so.
  Measured here: 20 theme switches now grow the heap by under 0.2 MB.

## Changes

See [CHANGELOG.md](CHANGELOG.md) for what changed in each release.

## License

MIT, see [LICENSE](LICENSE).

The file-kind icons in `internal/editor/icons/` are Google Material Icons
(Apache-2.0), Simple Icons (CC0-1.0) and Material Design Icons (Pictogrammers
Free License); see `internal/editor/icons/NOTICE.md`. All are recoloured from
the active theme into one monochrome colour.
