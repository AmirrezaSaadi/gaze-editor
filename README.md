# Gaze

[![CI](https://github.com/AmirrezaSaadi/gaze-editor/actions/workflows/ci.yml/badge.svg)](https://github.com/AmirrezaSaadi/gaze-editor/actions/workflows/ci.yml)

A tiny, fast, keyboard-first text editor for the desktop, written in Go with
[Fyne](https://fyne.io). Light and Dark themes, no plugins, no bloat.

| Light | Dark |
| :---: | :---: |
| [![Gaze editing a Go file in the light theme](screenshots/light.png)](screenshots/light.png) | [![Gaze editing a Go file in the dark theme](screenshots/dark.png)](screenshots/dark.png) |

## What you get

- **Huge files, no wait.** A 256 MB file opens in about 2 s, a 1 GB file in
  ~2.4 s using ~260 MB of memory.
- **Tabs that remember everything**: undo history, caret, scroll, and your
  session back on the next launch.
- **Quick Open and a command palette** (`Ctrl+P`, `Ctrl+Shift+P`) for every file
  and every menu action.
- **Find & replace with regex** and `$1` groups, plus **Find in Files** across a
  whole folder.
- **15 languages highlighted** out of the box, with JSON definitions you can add
  without rebuilding.
- **Files sidebar** (`Ctrl+B`), line numbers, smart indentation, bracket
  pairing, word wrap and font zoom.
- **Safe saves**: atomic write, a warning when the file changed on disk, crash
  recovery, optional trailing-whitespace trim.
- **One binary, about 20 MB.** Copy it anywhere and run; nothing else to
  install.

The full list is in [docs/FEATURES.md](docs/FEATURES.md).

## Quick start

```sh
make run                        # go run ./cmd/gaze
make build                      # stripped binary -> ./gaze
make install                    # -> ~/.local/bin + desktop launcher
```

```sh
gaze notes.txt
gaze main.go:120:8              # open at line 120, column 8
git diff | gaze                 # read from stdin
gaze src/                       # show a folder in the sidebar
```

Needs Go and Fyne's build dependencies; details in
[docs/DEVELOPMENT.md](docs/DEVELOPMENT.md).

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

## Deep dives

- [docs/SYNTAX.md](docs/SYNTAX.md): languages, JSON definitions, downloads
- [docs/PERFORMANCE.md](docs/PERFORMANCE.md): large files, memory, highlighting
  cost
- [docs/LIMITATIONS.md](docs/LIMITATIONS.md): what Gaze does not do yet
- [CHANGELOG.md](CHANGELOG.md): what changed in each release

## License

MIT, see [LICENSE](LICENSE). The file-kind icons come from Google Material
Icons (Apache-2.0), Simple Icons (CC0-1.0) and Material Design Icons
(Pictogrammers Free License); see `internal/editor/icons/NOTICE.md`.
