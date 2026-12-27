# Features

Everything Gaze does, in detail. Back to the [README](../README.md).

The usual editor keys work as you expect: `Ctrl+N`/`Ctrl+O`/`Ctrl+S` (new,
open, save), `Ctrl+Z`/`Ctrl+Y` (undo, redo), `Ctrl+X`/`Ctrl+C`/`Ctrl+V` (cut,
copy, paste), `Ctrl+A` (select all), `Ctrl+Q` (quit).

**Files**

- New, Open, Save, Save As with native dialogs and an unsaved-changes guard.
- **Atomic save**: a synced temp file renamed over the target, keeping
  permissions and symlinks, so a crash cannot truncate your file.
- **Autosave recovery**: dirty buffers (untitled included) snapshot to the cache
  dir and are offered back after a crash.
- **Save guard**: warns when the file changed on disk since it was opened;
  *File → Reload from Disk* (`Ctrl+R`) reads it again.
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
  are skipped. Every row carries a monochrome icon: a folder for directories, a
  language or tool glyph where one applies (Go, Python, JavaScript, TypeScript,
  Rust, C, C++, C#, Java, Ruby, PHP, Swift, Kotlin, Lua, Dart, HTML, CSS,
  Sass/Less, Vue, Svelte, Haskell, Zig, Scala, Markdown, Docker, shell), and a
  kind icon for the rest (code, text, data, shell, image, table, build file,
  document). Icons share the row's middle line with the tree's own arrow. Drag
  its edge to resize (140 to 480 px, remembered). Hidden at first, it says so
  when no folder is chosen rather than guessing one.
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
  drawn as a faint band with its number bright and the others dimmed; click a
  number to pick its line, drag to pick several, a wrapped line numbered once
  where it starts. *View → Line Numbers* turns them off (remembered) and the
  layout follows.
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

Large-file handling has its own page: [PERFORMANCE.md](PERFORMANCE.md).
