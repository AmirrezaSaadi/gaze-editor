# Development

Back to the [README](../README.md).

## Layout

```
Gaze/
  cmd/gaze/main.go        # CLI parsing (file:line:col, or a folder) + entry point
  internal/editor/
    editor.go             # window wiring, slim toolbar, menus, status, theme
    codeview.go           # the editing surface: drawing, caret, selection, undo
    document.go           # 64 KB page store, line index, windowed reads
    open.go               # background open, progress, large-file detection
    map.go, mmap_*.go     # memory-mapped large files
    tabs.go, tabstrip.go  # per-buffer state and the tab strip
    picker.go             # one field over a list, behind Quick Open and the palette
    quickopen.go          # Quick Open rows and ranking
    palette.go            # command palette built from the menu bar
    find.go               # find & replace (literal + regex), history, go-to-line
    filesearch.go         # Find in Files: folder walk and matching
    searchdialog.go       # the Find in Files dialog
    filespanel.go         # the folder tree, its rows, its resizable edge
    filesicons.go, filesname.go, icons/ # per-language and per-kind tree icons
    syntax.go             # grammar model and line lexer
    langstore.go, langsdialog.go # language definitions: load, download, dialog
    typing.go, brackets.go # smart typing, indent/outdent, bracket pairing
    autosave.go           # crash-recovery snapshots (streamed from the document)
    encoding.go, format.go # encoding/BOM/EOL detection and conversion
    fileops.go            # file I/O (atomic), recent files, session, geometry
    text.go               # rune/offset/text helpers, line ops, EOL + indent
    tooltip.go            # hover tooltips for toolbar/find-bar buttons
  internal/theme/theme.go # Light/Dark selection, font zoom, persistence
  Icon.png                # app icon, rendered from packaging/icon.svg
  packaging/gaze.desktop  # freedesktop launcher for `make install`
  packaging/icon.svg      # icon artwork; `make icon` re-renders Icon.png
```

## Requirements

Go 1.23 or newer (see `go.mod`) and a C compiler. On Linux, Fyne also needs the
X11 and OpenGL development headers (`xorg-dev` and `libgl1-mesa-dev` on Debian
and Ubuntu). The [Fyne getting started guide](https://docs.fyne.io/started/)
lists the packages for each platform.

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
