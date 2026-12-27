# Changelog

All notable changes to Gaze are recorded here.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and
the project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).
Releases are published on the
[releases page](https://github.com/AmirrezaSaadi/gaze-editor/releases).

## [Unreleased]

Nothing yet.

## [1.21.1] - 2026-12-28

### Fixed

- **Crash when opening a file whose syntax rule matched after a non-ASCII character.**
  A line rule (e.g. a Markdown heading) reported a byte offset, and the lexer used it
  as a rune index; on a line with a multi-byte character before the match that ran
  past the end of the line and panicked. Line rules are converted from the match's
  rune position now.
- **Icons in the files sidebar did not line up with the tree's arrow.** The row was
  taller than the tree widget's own icon band (a `Label` carries two rows of padding),
  so the arrow sat above the folder icons and names. The name is now a one-line
  `canvas.Text`, so the arrow, icon and name share one middle line.
- **Folder icons were blue and file icons grey.** Every icon in the tree is drawn in
  the same placeholder colour, so the sidebar is monochrome in both themes.

### Changed

- **A dedicated icon per language and tool** in the files sidebar: Go, Python,
  JavaScript, TypeScript, Rust, C, C++, C#, Java, Ruby, PHP, Swift, Kotlin, Lua, Dart,
  HTML, CSS, Sass/Less, Vue, Svelte, Haskell, Zig, Scala, Markdown, Docker and shell
  scripts (Simple Icons, CC0-1.0; Material Design Icons, Pictogrammers Free License,
  for Rust, C++, Markdown and Go; original Material Icons for the categories - see
  `internal/editor/icons/NOTICE.md`).

## [1.21.0] - 2026-12-27

### Added

- **File-kind icons in the files sidebar.** Each row of the tree now has an icon: a
  folder for directories, and for files one that shows what the file is - code, text,
  data/config, shell script, image, table (CSV), build file (Makefile, Dockerfile,
  CMake, .mk) or a plain document. Classification is by name first (Makefile,
  Dockerfile, LICENSE, README) then by extension. The icons are Google Material Icons
  (Apache-2.0, bundled under `internal/editor/icons/`), embedded as SVG and recoloured
  from the active theme: folders take the accent colour, files the muted foreground, so
  they match the light and dark themes and update when the theme is switched.

### Fixed

- **The sidebar's resize handle was invisible.** The 1px hairline at the panel's edge
  was never laid out (the grip's renderer had an empty `Layout`), so the panel looked
  bolted in place even though dragging worked. The line is now drawn along the full
  height, the grab strip is 8 px wide, and the line turns the accent colour while the
  pointer is over it or it is being dragged.

## [1.20.0] - 2026-12-27

### Added

- **Line endings and encoding are a choice**: *File → Line Endings* offers LF,
  CRLF and CR, and *File → Encoding* offers UTF-8, UTF-8 BOM, UTF-16 LE and
  UTF-16 BE. The checked entry is the format the active buffer will be saved in;
  choosing another marks the buffer dirty, since the file on disk still has the old
  one, and the next save writes it the new way. The setting belongs to the buffer,
  so it survives switching tabs, and the palette lists the choices like the
  language list.
- **Reopen a closed tab** (`Ctrl+Shift+T`): the last ten closed buffers are
  remembered with their caret. A clean buffer is read from disk again; a dirty one
  that was small enough (1 MiB) comes back with its text and is still dirty.

## [1.19.0] - 2026-12-22

Two ways to reach a file or a command without hunting through the menus.

### Added

- **Command palette** (`Ctrl+Shift+P`) lists every menu action by name and runs the
  one Enter lands on, with the shortcut the menu shows beside it. The rows are read
  from the window's menu bar, so a command added to a menu is in the palette without a
  second list to keep in step; the language list is flattened from its submenu
  (`Language: Go`) and Open Recent is left out, since Quick Open is where files are
  searched for.
- **Find in Files** (`Ctrl+Shift+F`) searches the folder the sidebar shows - or the
  edited file's folder when it shows none - and lists every matching line as
  `file:line   text`, filling in as the walk finds them. Match case and regex work as
  they do in the find bar; here `^` and `$` mean the start and end of a line, which
  is what they mean to someone searching a tree. Choosing a line opens the file at
  that line and column. Hidden entries, binary files and files over 8 MiB are
  skipped, the list stops at 2000 lines, and a new search or closing the dialog
  abandons the one in flight.

### Changed

- Quick Open and the command palette are the same field over a list, so they cannot
  drift apart: one ranking, one set of keys, one dialog.

### Fixed

- Escape now closes the Find in Files dialog, the same as the other two fields.

## [1.18.1] - 2026-12-22

### Fixed

- **A failed reload could swallow the next open.** Reload points the next install at
  the tab it is replacing; when the read failed (the file had been deleted, say) the
  pointer stayed set, and the next file opened replaced that buffer instead of getting
  a tab. Every failure path clears it now, and an ordinary open clears it too.
- **`go.sum` was not tidy** after pinning the Fyne font-cache fix: two stale lines for
  the previous version remained, which failed the CI tidy check.

## [1.18.0] - 2026-12-15

Reload, and two memory leaks that turned out to be one bug each.

### Added

- **Reload from Disk** (`Ctrl+R`, File menu) reads the buffer's file again, keeping the
  tab and the caret's line, and clears the undo history because it belongs to text that
  is gone. A buffer with unsaved changes asks first. The "changed on disk" prompt shown
  by Save now offers it directly, next to Overwrite and Cancel, so the usual answer to
  that question ("show me what the other program wrote") no longer means cancelling.

### Fixed

- **Switching tabs leaked about 3 KB a switch.** Every switch rebuilt the tab chips;
  each rebuild threw away a widget whose renderer Fyne keeps for as long as the process
  runs. A switch now repaints the chips it has. Measured: 2000 switches grew the heap by
  6.7 MB before, by nothing after.
- **Switching the theme leaked about 4 MB a switch.** Fyne clears its font caches on a
  theme change and re-parses, and the text shaper (go-text) keeps a font of its own for
  every parse it is handed: one leak report and one upstream fix later, `go.mod` links a
  `release/v2.8.x` commit that carries the fix ahead of `v2.8.5`. Measured: 30 switches
  grew the heap by 132 MB before, by under 0.2 MB after.
- **A click beside the line numbers left a range selected.** Anywhere left of the first
  character counted as a click on the numbers. Only the numbers' own box selects a line
  now; the padding and the gap beside them put the caret at the start of the line.
- **The caret's line is drawn as a band** across the editor, and its number is the bright
  one, so the line being edited is the one that stands out. The other numbers are faded
  further than before.

## [1.17.1] - 2026-12-14

The caret and the gutter, after a day of looking at them.

### Fixed

- **The caret no longer changes thickness as it moves.** It is drawn at the whole pixel
  nearest its column; at a fractional offset the two-pixel bar came out three pixels wide
  in some columns and one in others, which read as a caret that flickered in weight.
- **The caret is shorter than its row** rather than the full line height, so it reads as a
  caret instead of a filled block that looks like a selection.
- **Line numbers are centred in the gutter** instead of right-aligned, and the lines other
  than the caret's are faded, so the current line number is the one the eye finds.
- **More room between the numbers and the text** (the gap is 10 px, up from 4).

### Added

- **Every release carries the icon** as `gaze.png` (512×512) and `gaze.ico` (16–256 px), and
  the Windows archive now includes them too, for shortcuts and packaging. The release page
  shows the icon as well.

## [1.17.0] - 2026-12-11

Line numbers.

### Added

- **Line numbers.** A gutter at the left of the text, as wide as the widest line number
  in the file — so a file that grows into another digit shifts the text once, rather than
  the numbers moving on every scroll — with the number of the caret's line drawn brighter
  than the rest. A soft-wrapped line is numbered once, where it starts, and the rows it
  continues onto are blank.
- Clicking a number selects that whole line, and dragging down the numbers selects
  several; the pointer over them is an arrow rather than the text caret, so a click can
  never place the caret a column out.
- `View → Line Numbers` turns the gutter off, and the choice is remembered. Everything
  that is placed relative to the text moved with it: clicks, the caret, the selection,
  the box drawn around matched brackets, and the width a wrapped line has to fit in.

### Tests

- `linenumbers_test.go`: the visible lines are numbered and the caret's line is brighter,
  nothing is drawn with the feature off and the text goes back to the edge; the gutter
  grows by exactly one character per digit; a click and the caret are offset by the
  gutter instead of landing a column out; clicking a number selects its line and dragging
  the numbers selects several; a wrapped line is numbered once; the cursor over the
  column is an arrow; and the choice survives a restart.
- The mouse, wrap, bracket and CJK tests now measure from the text origin rather than the
  widget's inset, which is where the text starts with the gutter on.

## [1.16.1] - 2026-12-10

Upgraded to Fyne v2.8.4, and the limitation list now says which limits are whose.

### Changed

- **Fyne v2.8.2 → v2.8.4**, two releases of fixes that touch this program directly:
  a memory leak with a custom theme in a text-heavy application (#6713 — Gaze installs
  a scaling wrapper around Fyne's themes), text after a missing glyph that was drawn
  too far right and measured too wide, CJK fallback fonts that oscillated between two
  faces every few characters (#6450), a `PopUp` that hid without telling the focused
  widget it had lost focus (#4374 — the dialog-focus workaround from v1.10.1 is still
  in place but now has less to do), and a performance pass over text and scrolling
  (#6602, #6640, #6655). One behaviour does change: a glyph the font does not have is
  now measured at one cell instead of two. Nothing in the editor moved — the whole
  test suite passes unchanged.

### Fixed

- **The "Known limitations" list claimed to be about Fyne and mostly was not.**
  Thirteen of its fourteen entries were choices of ours (tab expansion, the Markdown
  subset, the highlighting line cap, the 2 GiB refusal, wrap above 8M lines, and so on)
  under a heading that blamed the toolkit. It is now split: ours, then the toolkit's.
  The IME entry was also wrong in a way worth correcting: `widget.Entry` has no IME
  either — Fyne exposes no composition API at all, which is why an upstream pull
  request adding one (#4614) was closed: the desktop driver sits on GLFW, which has had
  no IME support since 3.1.
- **A theme switch that costs about 1.5 MB is now written down.** Measured on v2.8.4
  with six lines of plain Fyne and no Gaze code: each `Settings().SetTheme` retains
  ~1.5 MB, whether the themes are rebuilt or reused, and a heap profile puts it in
  `go-text/typesetting` font tables (`ParseGlyf`, `parsePoints`, `font.NewFace`) — the
  fonts are re-parsed and the old parse is kept alive. The list says so instead of
  leaving it unsaid.

## [1.16.0] - 2026-12-01

The sidebar resizes, folder arguments, and a tab bar with nothing extra in it.

### Added

- **The files sidebar is resizable.** The hairline at its edge is a grab strip: drag
  it and the panel follows, between 140 and 480 px, with the resize cursor while the
  pointer is on it. The width is remembered.
- **Hovering a tab names the buffer in full**, and the folder it lives in. A chip
  shortens a long name to keep the bar readable, so the tooltip is where the whole of
  it is.
- **`gaze <folder>`** shows the folder in the files sidebar and opens no buffer, the
  way an editor is handed a project rather than a file. `gaze --help` says so.
- **With no folder chosen the sidebar says so** and offers the button, rather than
  guessing at the working or home directory — the way an editor with no project open
  behaves. A folder is opened from the header, from `gaze <folder>`, or not at all.

### Changed

- **The tab row is the chips and nothing else.** The `+` that sat at its right-hand
  end is gone; the toolbar already has a new-file button and the second one crowded
  the chips.
- **The header names the folder in the middle of its bar**, so a long name ellipsises
  to fit. In a side slot it was cut to `...`: a label that truncates with an ellipsis
  reports the ellipsis as its minimum width, so the slot gave it room for nothing else.

### Tests

- `filespanel_test.go`: the panel with no folder chosen (nothing listed, the notice up,
  the header saying `Files`), `OpenFolder` showing a folder without opening a buffer,
  dragging the edge wider and remembering it, clamping at both ends, and the grip
  offering the resize cursor.
- `tabstrip_test.go`: the bar is the chips alone (the strip gets the whole width), and
  hovering a chip names the whole file and its folder and clears when the pointer
  leaves.

## [1.15.0] - 2026-11-30

The sidebar is a folder tree, and the tab bar is quieter.

### Changed

- **The files sidebar shows one folder instead of two sections.** The Open files and
  Recent lists were a third way to reach the same buffers the tab bar already shows,
  in a strip that ate a quarter of the window. `Ctrl+B` now gives a tree of a single
  folder — the one you open from the header's folder button, remembered for next
  time — and the panel is narrower (200 px). Opening a folder, opening a file and
  reading the folder again are the whole of it.
- **Tab chips are minimal.** The outlines added in 1.14.1 read as dated boxes. An
  inactive chip is now just its name; the chip being edited, and the one under the
  pointer, get a soft fill, and the close cross is drawn only for those two, so the
  bar is a row of names until it is used.

### Fixed

- **A tab bar that appeared while the sidebar was open was laid out at its old
  size**, so the chips were drawn on top of each other until something resized the
  window. Showing or hiding the bar now lays the window out again; the find bar had
  the same problem when it opened.
- **Clicking a row in the tree did nothing; only the little arrow worked.** Fyne only
  toggles a branch from its icon, so a folder row now toggles itself when clicked.
  The row is also unselected after it is acted on, because Fyne does not report a
  second click on the row that is already selected — which made re-opening the same
  file, or closing a folder and opening it again, do nothing.
- **Tab names sat high or low, differently in each chip.** The name and the cross were
  positioned from one guessed line height at two different text sizes; each is now
  centred on its own measured height.

### Tests

- `tabstrip_test.go`: the bar is laid out with a sane size when it appears with the
  sidebar open, no two chips overlap, and a chip's name and cross are centred.
- `filespanel_test.go` now covers the folder tree: what a folder lists, hidden names
  and links to folders being left out, a folder read once until it is reloaded,
  clicking a folder to open and close it, clicking a file to open it twice in a row,
  the chosen folder surviving a restart, and the sidebar's width going to the text
  when it is hidden.

## [1.14.1] - 2026-11-30

### Fixed

- **A light theme on a dark-mode desktop drew nearly white text on a near-white
  page.** The syntax palette was chosen from `Settings().ThemeVariant()`, which reports
  the operating system's preference, while Gaze hands Fyne a whole light or dark theme
  — so the two disagree exactly when the user picks the theme the system did not. The
  palette now comes from the theme manager, and a theme switch repaints it.

### Changed

- **Tab chips are drawn as chips.** An inactive tab was a name and a close cross
  floating on the toolbar, with nothing to show where one chip ended and the next
  began. Every chip now has an outline; the one being edited is filled with the page
  colour and outlined in the accent, so the bar reads as a strip of tabs. Hovering
  still lightens a chip, and the cross is dimmed until the chip is hovered or active.
- **The new-tab button is chip-sized.** It was a full-height button filling the corner
  of the strip; it is a flat, chip-height square now, at the same weight as the chips.
- **The toolbar is a row of icons rather than a wall of boxes**: flat buttons that light
  up on hover, a hairline under the toolbar and another above the status line, and the
  files toggle reads as pressed while the sidebar is open.
- **The find bar is inset and spaced**: padded like the toolbar, with a little air
  between its two rows, and a flat close button that does not compete with *Next*.
- **Quick Open takes the arrow keys.** `Up` and `Down` move the highlight while typing
  still reaches the field — the field is a text entry that takes those four keys before
  the entry sees them, so a click on it does not lose them either. With nothing typed
  the list keeps the buffers in tab order and then the recents, instead of sorting the
  whole list by name.

### Tests

- `TestPaletteFollowsTheTheme`: the light theme gets the light palette and the dark one
  the dark palette, whatever the system reports.
- `TestQuickOpenArrowKeys`, `TestQuickOpenClickKeepsTheArrows`: the arrows move and
  wrap the highlight, Enter opens what they landed on, and a click keeps them working.

## [1.14.0] - 2026-11-30

Quick Open: `Ctrl+P`.

### Added

- **Quick Open** — `Ctrl+P` opens a field that lists the buffers that are open and the
  recent files that are not among them. Typing narrows the list by rank: a file name
  that starts with the query first, then a word of its directory that does, then a
  name containing it, then the letters appearing in order (`gz` finds `gaze.go`), with
  ties broken by name. The first match is highlighted as you type, so `Enter` opens it
  without touching the mouse; an open file is switched to rather than read again.
  `Esc` closes the field, and so does the dialog's button; either way the keyboard goes
  back to the text. A recent file that has gone from the disk still appears, and
  opening it reports the problem the way any open does.
- `File → Quick Open...` names the same command.

### Tests

- `quickopen_test.go`: the ranking order, buffers before recent files with an open file
  listed once, filtering and `Enter`, an empty result leaving the field up, switching to
  an open buffer instead of reopening it, closing and restoring the keyboard, and
  Escape.

## [1.13.0] - 2026-11-29

A file tree beside the text.

### Added

- **Files sidebar** — `Ctrl+B` opens a tree of the buffers that are open and the
  directories the recent files live in. Any folder in it can be expanded to list
  what it holds, so the recent list is a way into a directory rather than ten flat
  entries: subdirectories come first, hidden names are left out, a listing is capped
  at 500 entries and read once (the header's button reads the folders again). Clicking
  a name opens it in a tab; clicking an open buffer jumps to its tab; either way the
  keyboard goes back to the text. A dot marks a buffer with unsaved changes and
  follows typing and saving. The sidebar asks the layout for a fixed width, so the
  text does not shift as names change length, and whether it is shown is persisted —
  it starts hidden, because the window's text is what the window is for. A toolbar
  button and a checkable *View → Files* entry do the same thing.
- A link that points at a directory is left out of a listing, so the tree cannot be
  walked in circles; a file's link is listed and opened.

### Changed

- The README's limitation that line commands only work on the caret's line was out of
  date: `Tab` and `Shift+Tab` have indented a multi-line selection since 1.11.0. It
  is now stated for what it is — move and duplicate are still per line.

### Tests

- `filespanel_test.go`: the tree lists the open buffers live and marks a dirty one,
  groups recent files by directory, sorts subdirectories before files and skips hidden
  names, remembers a listing until it is reloaded, opens a file and switches to a tab
  when chosen from the tree, and shows, hides and restores the sidebar (the text taking
  back the width).

## [1.12.2] - 2026-11-29

### Fixed

- **CJK and combining text line up with the glyphs.** The editor measures a line in
  character cells to place the caret, the selection and the points where a long line
  wraps, and it assumed one cell per character. An input method's Chinese, Japanese
  or Korean characters are twice as wide as a letter: after one, the caret sat in the
  middle of the next glyph and a selection covered the wrong half of the line, a click
  landed on the wrong character, and a wrapped row could run under the scrollbar.
  A combining mark takes no cell at all, and counting it as one pushed everything
  after it a cell to the right. Widths now come from Unicode's East Asian width
  (`golang.org/x/text/width`), so the grid follows what is drawn.
- **An input method's control codes are not written into the file.** A `NUL` or other
  control code arriving as typed text is dropped, and a carriage return is recorded as
  a newline, so a buffer cannot be turned into a file other programs read as binary.
- **`Ctrl+Left`/`Ctrl+Right` stop at CJK punctuation.** `。`, `、` and the ideographic
  space separate Japanese words the way a space separates English ones, instead of
  being swallowed into the word.

### Tests

- `cjk_test.go`: the width table, cell/column round trips over mixed text, caret and
  selection rectangles after wide characters, wrapping a CJK line, the undo of a
  multi-rune commit, and word movement over CJK punctuation.

## [1.12.1] - 2026-11-15

### Fixed

- **Searching a large file no longer costs its size in memory.** Find built the whole
  buffer as one string before looking through it, so a 211 MB file allocated 211 MB on
  the first search, and the regexp engine keeps scratch space of its own proportional
  to the text it is given — ten searches took the process from 429 MB to over 1026 MB
  and it stayed there. A literal search now reads the document's pages, a regex is
  given a window of a large file at a time (only patterns naming the start of the text,
  `^` `\A` `\b` `\B`, still need the whole of it), and a search that did have to copy
  the text gives the memory back when it is done. The same ten searches now allocate
  1.2 MB in total.
- **A search no longer lists every match.** The engine was asked for all of them, which
  in a large file is more memory than the file — 3.4 million matches is over 100 MB.
  One match is requested at a time; Replace All counts through the engine's callback
  and never builds the list either.
- **The tab bar is readable.** A long name set the chip's width from the text before
  shortening, so the close cross drifted away from its name; the dot marking unsaved
  changes was a character that pushed against the cross and could be shortened away; and
  with more chips than fit, the bar scrolled but never followed the buffer being edited,
  so switching to a tab off the right-hand end changed the text under a bar still
  showing the old chips. The chips now have a slot for the cross and one for the dot
  (reserved whether or not it is drawn, so a keystroke does not shift the neighbours),
  the bar reveals the active chip on a switch, on a save and when the window narrows,
  and the scrollbar has its own strip under the chips instead of running through them.
  The bar also follows the zoom.
- Tapping a chip gives the keyboard back to the text, and a save repaints only the chips
  whose state changed rather than rebuilding the bar.

### Tests

- `search_test.go`: literal matches that span a page boundary (both directions of case),
  Find over a buffer whose match straddles pages, regex matches across window edges and
  in the last window, windowed results agreeing with the whole text, stepping and
  wrapping, and the memory a search may allocate (32 KB for a literal, 512 KB for a
  regex, on a 13 MB buffer).
- `map_test.go`: a mapped document hands out its whole text and ranges of it without
  copying, and stops doing so after the first edit.
- `tabs_test.go`: the strip follows the active chip when the chips overflow, scrolling
  back on the way out, and a tap on a chip leaves the keyboard with the text.

## [1.12.0] - 2026-11-15

Tabs: open buffers side by side.

### Added

- **Tabs.** Every file opens into its own tab instead of replacing the buffer you
  were reading, and a strip above the text shows them — the name (shortened rather
  than allowed to run away), a dot when the buffer has unsaved changes, and a cross
  to close it, with the active one filled in and a button that opens another. The
  strip hides itself while only one buffer is open, scrolls sideways when there are
  more than fit, and follows the theme.
- **Everything that belongs to a buffer moves with it**: the document, the caret,
  undo and redo, the scroll position, the highlighting and its cache, the language,
  the indentation style, the line endings, the encoding, what is known about the file
  on disk, the word counts and the search marks. Switching is a copy of those fields,
  not a reload.
- `Ctrl+Tab` and `Ctrl+Shift+Tab` cycle through the open buffers, `Ctrl+W` closes the
  one being edited (asking first when it has unsaved changes), and `File → Close Tab`
  / `Next Tab` / `Previous Tab` do the same from the menu.
- **The session restores the whole set**: the files that were open come back in
  their tabs, in order, with the one that was being edited active and its caret where
  it was. They are opened one after the other as each finishes installing, a file
  that has gone since is skipped, and a session saved by an older version (one file)
  still restores.
- Switching away from a dirty buffer gives it a recovery snapshot, so unsaved work in
  a tab that is not on screen survives a crash.

### Changed

- **Opening a file no longer interrupts the buffer being edited.** The "changes made
  while opening" question is gone: the edited buffer keeps its tab, and New is just
  another tab. Opening a file that is already open shows its tab instead of reading it
  again, which keeps the edits, the caret and the undo history it has.
- Quitting names every buffer that would be thrown away, not just the visible one.
- The window title says which tab of how many is being shown.

### Fixed

- **A save that finished after a tab switch landed on the wrong buffer**: it renamed
  the visible one and cleared its unsaved changes. The request now carries the buffer
  it belongs to, and the dirty flag is counted per buffer rather than for the window.
- Unused build-up of find-mark rectangles could clash with a stale scan from another
  tab: the marks are read once per repaint and a result that arrives for a buffer that
  is no longer on screen is dropped.

### Tests

- `tabs_test.go`: buffers keeping their text, caret, undo and scroll across switches,
  cycling, reopening an open file, New reusing an untouched buffer, closing (active,
  background, last), the per-buffer dirty marks and quit message, the title, the strip
  appearing and hiding, the chips' colours and dots, taps on a chip and its cross,
  saving across a switch, edits during a save, and session restore (all tabs, missing
  files, the old single-file preference, untitled buffers).

## [1.11.1] - 2026-11-10

Marks on the scrollbar, block transforms, and a tab that looks like a tab.

### Added

- **Search marks** — while the find bar is open, the scrollbar carries one tick per
  line that holds a match. The scan runs in the background a moment after the query
  settles, on the same page snapshot the save path uses, so it reads stable text
  while the window keeps being edited and needs no line index of its own: it walks
  the pages a window at a time and counts the newlines it passes. It stops at 400
  marks and 32 MB scanned, a stale result is dropped when a newer query arrives, and
  closing the bar takes the ticks away.
- **Block transforms** (Edit menu) — Sort Lines, Sort Lines Descending, Remove
  Duplicate Lines (keeping the first of each), Uppercase and Lowercase. They work on
  the selected lines, or the caret's line, as one undo step, and say so when there is
  nothing to do instead of rewriting the buffer with the same text.

### Fixed

- **Tab-indented files drew a tab one cell wide.** `detectIndent` reports tabs with a
  width, and that width doubles as the tab stop, so a level of a tab-indented file
  rendered as a single space: such code looked flatter than the same code indented
  with spaces, and a click in the margin landed on the next character instead of
  after the tab. A level is still one tab, but it is now a tab stop of four cells.

### Tests

- `marks_test.go`: the rows that hold a match, the mark cap, windows, the ticks being
  drawn in order inside the bar, following edits, an empty query, a bad regex;
  `typing_test.go`: the tab stop, sorting, deduplication (and undo), case changes on
  a selection and on a line, and the "nothing to do" messages.

## [1.11.0] - 2026-11-10

Typing that knows about code, and comments you can toggle.

### Added

- **Smart typing** (View → Smart Typing, on by default, persisted). Enter keeps
  the indentation of the line it starts on, opens one level deeper after `{`, `(`
  or `[` and after a block colon (`def f():`, `case 1:`, YAML), and pushes a
  closing bracket that sat at the caret onto its own line — so a one-line `{}`
  splits into a block. A caret inside the indentation breaks below it instead of
  repeating the prefix. Backspace in the margin removes a whole indentation level.
  Tab and Shift+Tab over a selection indent or outdent every line of it as one
  undoable edit.
- **Auto-close brackets** (View → Auto-close Brackets, on by default, persisted).
  An opener inserts its pair and leaves the caret between the halves; an opener
  typed over a single-line selection wraps the selection; a closing bracket typed
  where its partner already sits steps over it; backspace inside an empty pair
  removes both; Enter inside a fresh pair splits it. A quote after a word is left
  alone, so an apostrophe stays an apostrophe.
- **Toggle Comment** — `Ctrl+/` (Edit → Toggle Comment) comments out the selected
  lines, or the caret's line, and takes it off again when every line that holds
  anything is already commented. Indentation is kept, blank lines are left blank,
  and it is one undo step. The delimiters come from the language definition — they
  were already there for the highlighter, `parseGrammar` simply dropped them — so
  a language without line comments gets its block comment wrapped around the
  block, and a language with no comment syntax at all says so.
- **Bracket match highlight** — the bracket at the caret (or the one it just moved
  past) and its partner are marked with a soft box drawn behind the glyphs. Other
  kinds of bracket are skipped when searching, so nesting reads correctly, and the
  search stops after 100,000 characters: a pair further apart is not looked for, so
  a keystroke in a huge buffer never waits on it.

### Changed

- Indent and Outdent (`Ctrl+]` / `Ctrl+[`) move the caret with its text instead of
  dropping it at the start of the line.
- Undo restores the selection the edit was made over, not just the caret.

### Performance

Measured on a 200k-line buffer, per keystroke: a plain character 0.18 ms, an opener
with its pair 0.17 ms, a backspace over an indentation level 0.65 ms, a repaint with
a bracket match 0.03–0.15 ms. A break costs what a break without the indentation
costs — the line-index update, not the indentation, is the price. Commands that know
where the caret belongs (`editAt`) apply the change and place the caret in one undo
step and one repaint, which is what made the pair cost a third of what it was.

### Tests

- `typing_test.go` (auto-indent, tabs, braces, colon, plain mode, backspace over a
  level and over a tab, block indent/outdent, undo of a block edit, a break in a
  2000-line buffer), `comment_test.go` (one line, indentation, a block, mixed
  commented/uncommented, the line-start rule, block comments, no syntax, the caret,
  an empty line), `brackets_test.go` (both directions, the caret just past, nesting,
  across lines, no match, the scan bound, selection and focus, box placement on
  plain and wrapped rows, drawing order) and the auto-close cases.

## [1.10.1] - 2026-11-09

Two focus and pointer bugs, the first ones reported from a Windows build.

### Fixed

- **The editor stopped taking keystrokes after a dialog closed.** A dialog takes
  keyboard focus and does not hand it back, which left the window with nothing
  focused at all: typing went nowhere, so a file opened through File → Open (or a
  new buffer confirmed through a prompt) could not be edited. Focus now returns to
  the editing surface when a document is installed, when one of the editor's own
  dialogs closes, and when the text is clicked — and a keystroke that arrives with
  nothing focused is still delivered to the editor instead of being dropped.
- **A modifier could stay stuck down.** A key released while another window had
  focus never reached the widget, so Ctrl or Alt could look held and swallow every
  keystroke. Regaining focus clears them.
- **The pointer over the scrollbar showed the text caret.** The bar is drawn by
  the editor, so the whole widget answered with the editing cursor; over the bar
  (while it is drawn) it is the default arrow now.

### Tests

- `focus_test.go`: the cursor over the bar and over the text, typing with nothing
  focused, a dialog keeping the keyboard while it is up, focus returning when it
  closes, clicking the text, stuck modifiers, and focus after an open.

## [1.10.0] - 2026-11-09

Syntax highlighting, from definitions that are data.

### Added

- **Highlighting for 15 languages**: Go, Rust, C, C++, Python, JavaScript,
  TypeScript, shell, JSON, TOML, YAML, Markdown, INI/conf, Dockerfile and
  Makefile. The language is matched by extension and then by whole file name, and
  named in the status readout.
- **View → Syntax Highlighting** (persisted), **View → Language** to override the
  choice for the open file, and **View → Languages…** to manage definitions.
- **Downloadable definitions.** The `langs/` directory is both embedded in the
  binary and served from GitHub, so *Languages… → Check for Downloads* can install
  a definition that the shipped build predates — no new release needed — and
  *Install from File…* installs one with no network at all. Downloads are checked
  against the checksum in `langs/index.json`, written atomically to
  `~/.config/gaze/languages/`, and an installed definition replaces a built-in
  one with the same id.
- Definitions are **JSON only**: keywords, types, builtins, line and block
  comments, string rules (with escapes and may-span-lines), numbers, and anchored
  regexes for line prefixes. Nothing in one can run, its patterns go through Go's
  linear-time `regexp`, its file name must be a plain name, and its body is capped
  at 256 KB — a definition is a colour, at worst.

### Changed

- The renderer draws a row as **runs of cells** instead of one string: a run is a
  cell offset, a colour and its text, still capped at 8 runs per row and still
  pooled, so scrolling allocates nothing. Tab expansion moved into that pass, so
  `lineDisplay` is gone.
- The editor's status line is now the middle of the bottom bar rather than its
  left edge, so a long message truncates with an ellipsis instead of running into
  the readout on the right; "opened …" names the file by its base name when the
  path is long.
- Highlighting state is an `int32` per line, filled forwards from the last known
  state and dropped from the edited line down, so typing in a 100,000-line file
  re-lexes the lines below the caret, not the file.

### Performance

- Lexing the visible window (35 lines, 9 runs a line) costs ~20 µs; text objects
  go from ~35 to ~250 for a crowded screenful, and a full repaint from ~0.4 ms to
  ~0.9 ms. Typing is unchanged (~0.5 ms).
- The binary is ~130 KB larger (the embedded definitions plus the lexer). No new
  module dependency: `net/http` was already linked in by Fyne.
- A language with block comments is only highlighted up to 100,000 lines;
  definitions without multi-line constructs work at any size, because a line is
  then self-contained.

## [1.9.0] - 2026-11-09

Big files are no longer copied into memory, and a load shows its progress.

### Added

- **Memory-mapped opening.** From 8 MiB up, a file with plain LF line endings is
  mapped read-only instead of read: the document's pages become string views of
  the mapping, so the text costs address space and page cache instead of heap,
  and untouched pages are never touched at all. A 1 GB / 21.9M-line file opens in
  ~2.4 s using ~260 MB (against 9.5 s and 1.3 GB before), and that is mostly the
  line index. A 2 GB file opens in ~3.9 s using ~370 MB. Typing stays at the
  same ~0.4 ms: an edit copies only the 64 KB page it lands in.
- **A progress bar in the status row**, at the bottom left, filling as a large
  file loads. It appears only for a background (large-file) open, keeps its own
  label empty because the status text beside it carries the percentage, and takes
  no room in the layout when nothing is loading.
- `MaxOpenBytes` is now 2 GiB, because the limit is the line index rather than
  the file: 4 bytes a line, and 8 more if wrapping is on.
- Word wrap is not offered above 8M lines (`wrapIndexMaxLines`), where the
  visual-row index would cost more than the wrapping is worth. The View menu
  shows the effective state, and toggling it there says why.

### Changed

- A CRLF, BOM, UTF-16 or binary file still goes to the streaming reader, which
  normalises and names it as it copies; the mapping is only used when the bytes
  can be used exactly as they are.
- The line index is filled as line starts go by (`lineIndexBuilder`) instead of
  being collected in an `[]int` first. The old shape needed 8 bytes a line on top
  of the 4 the index keeps, which for a 2 GB file was half a gigabyte of
  temporary allocation.
- Open and close documentation says what a file now costs: mapping, line index,
  and where the size limit comes from.

### Fixed

- `Document.ReplaceRange` clamps a start offset past the end of the document
  instead of slicing out of bounds. Reachable when edits are applied to offsets
  measured before earlier edits moved the text.

## [1.8.0] - 2026-11-09

Opening a big file no longer freezes the window.

### Added

- **Background opening.** A file big enough for the read to be noticed (16 MiB
  and up) is streamed on its own goroutine: the call returns in under a
  millisecond, the status line reports progress ("opening big.txt — 43%"), and
  the buffer you had stays readable and editable. A 256 MB file reads in ~1.2 s
  with the UI free the whole time.
- **Edits made while a file loads are protected.** The synchronous open made
  that impossible; now, if the buffer changed while the file was being read,
  Gaze asks before replacing it instead of silently dropping the typing.
- **A second open supersedes the first.** Each open request is numbered, and a
  read whose number is no longer current aborts at its next chunk, so a file
  cannot install itself over a newer one. Quitting abandons in-flight reads too.

### Changed

- Small files are still read inline — it takes no time and avoids a frame of
  nothing happening — so only the opens that used to freeze take the new path.
- The visual-row index of a background-loaded document is built in the reader
  goroutine (`buildRowIndex`) instead of on the UI goroutine, which is most of
  what remained of the install pause: ~0.4 s for 256 MB instead of ~0.9 s.
- The post-open step (the `file:line:col` caret jump, and session restore's
  caret) now runs after the document is really installed, including when a
  recovery snapshot is offered first — it used to run against the old buffer.

## [1.7.0] - 2026-11-04

Files of a few hundred megabytes now open in seconds instead of being turned
away, and a keystroke in one costs a fraction of a millisecond.

### Added

- **A 1 GiB open limit** (was 256 MiB), with the size dialog and the refusal
  message saying what an open actually costs in memory.

### Changed

- **Opening streams the file into the page store.** `docBuilder` fills 64 KB
  pages, normalises line endings and records line starts as the bytes arrive,
  so the file is never held as one string and the peak is the file plus its
  index: a 256 MB file opens in ~2 s with ~340 MB of heap, a 1 GB file in ~9 s
  with ~1.3 GB. Runs without a carriage return or NUL are copied in bulk.
- **UTF-16 is decoded while reading** through a streaming `utf16Reader`, so a
  large UTF-16 file no longer needs a full byte slice and a full rune slice
  before it can be shown. `readDocument` (stdin, tests) shares the same sniffer.
- **Line starts are indexed in blocks of 4096** (a block base plus an int32),
  so typing shifts one base per block instead of one offset per line: a
  keystroke in a 5.5M-line file went from 12 ms to ~0.1 ms.
- Text metrics are cached per theme size instead of calling `fyne.MeasureText`
  on every query, the wrap index walks pages directly and skips lines that
  cannot wrap (2.4 s -> 0.4 s for 5.5M lines), and the wrap index is patched
  rather than rebuilt when an edit changes the line count.
- Case-insensitive find compares ASCII bytes against a folded query instead of
  calling `strings.EqualFold` at every position (17 s -> 1.6 s for a full pass
  over 256 MB), and the wrap-around search is skipped when the search already
  started at the top of the file.

### Fixed

- The wrap index was wrong after an edit that joined two lines: the joined
  line's own row count has to be added, not the row count of the line that was
  swallowed.
- `decodeUTF16` (and the whole-buffer read it needed) is gone; unpaired
  surrogates still become U+FFFD and a truncated UTF-16 stream is still
  reported rather than silently dropped.

## [1.6.0] - 2026-11-03

`widget.Entry` is gone: Gaze draws and edits every file itself, so a 40 MB log
and a shopping list now behave identically — same wrap, same undo, same counts,
same crash recovery.

### Added

- **Word wrap in large-file mode.** The code view wraps a line into visual rows
  itself (breaking after the last space that fits, splitting words that are
  wider than the window) and keeps a visual-row index so scrolling, the
  scrollbar, the caret and mouse hits all work in row space. The index is
  patched in place after an edit instead of being rebuilt, so typing stays cheap
  in a 600k-line file.
- **Live word and character counts for large files.** The count streams the
  document's pages off the UI goroutine, debounced after typing pauses, and the
  readout simply omits the numbers until the first count arrives.
- **Crash recovery for large files.** A snapshot is streamed page by page from
  the document, so an unsaved 40 MB buffer survives a crash; snapshots of big
  documents are taken every 2 minutes rather than every 30 seconds.

### Changed

- **One editing surface.** `editor.entry`, the normal/large area switch and the
  snapshot-based undo stack are gone. `setContentAs` always builds a `Document`,
  and large-file mode now only decides which chrome is kept (save-time trim, a
  short undo history) instead of which widget edits the text.
- Undo, redo, select all, clipboard, the line commands and find/replace all run
  through the code view: one history entry per command, typed runs coalesced,
  and each entry remembers the dirty flag so undoing back to the loaded state
  clears the "•" marker again.
- Saves always stream the document snapshot through the same encoding, EOL and
  trim path; the save-time trim is mirrored back into the buffer as one undoable
  edit rather than a `SetText` rewrite.
- The status readout is cached, so a keystroke no longer forces a window relayout.

### Fixed

- Loading a document while a save was in flight could let that save's trim
  rewrite land in the new buffer; the request now carries an edit sequence.
- Zooming or switching theme did not re-measure the editing surface unless the
  file was large.
- Undo after a save-time trim restored the untrimmed text as a separate step
  that could not be redone.

## [1.5.0] - 2026-11-02

Large files now get their own editor surface, and `widget.Entry` is out of the
picture for them entirely.

### Added

- `codeView`, a canvas-rendered editing widget: it draws only the lines on
  screen (~35 `canvas.Text` objects), keeps the caret as a document position and
  edits the `Document` directly. Because it implements `fyne.Scrollable`, Fyne
  clips it, and because it draws its own scrollbar it needs no `Scroll`
  container.
- Full editing in large-file mode: typing, Enter/Backspace/Delete, Tab and
  Shift+Tab, arrows/Home/End/PageUp/PageDown with Shift selection, Ctrl
  word-wise and document-wise movement, click to place the caret, drag to
  select (with scrolling past the edges), double-click to select a word, cut /
  copy / paste / select-all, and horizontal scrolling for long lines.
- A real undo history for large files: edits record the text they replaced, so
  undo and redo work across the whole document and consecutive typing is undone
  as one run. The line operations and replace-all are single steps.
- The line operations, find/replace, go-to-line and session restore are
  re-expressed against the document rather than a string window.

### Changed

- Scrolling redraws a page in ~0.3 ms instead of refilling a 114-line window in
  ~25 ms: no more hiccup at window boundaries, and no boundaries to hit.
- The line index is spliced in place on an edit instead of being rebuilt, so a
  keystroke costs one add per line below the caret rather than a 4.8 MB copy.
  A keystroke in a 600k-line file dropped from 4.3 ms to 1.4 ms.
- A 24 MB / 600k-line file opens in ~80 ms with ~5 MB of heap (was ~150 ms).
- The window title and the status readout are only updated when their text
  actually changes, so keystrokes no longer force a chrome relayout for nothing.

### Removed

- The windowed `Entry` viewport from 1.4.0 (and its 40-line margin, refills and
  window-bounded selection), replaced by `codeView`.

## [1.4.0] - 2026-11-02

Large files are now **editable**, not just openable.

### Added

- Windowed document store (`Document`): the buffer lives in 64 KB pages with a
  byte-offset line index, so an edit touches only the pages it overlaps and line
  lookup is a binary search. A 24 MB, 600k-line file opens in ~150 ms with
  ~5 MB of heap — the same file in `widget.Entry` needs hundreds of MB and
  minutes of layout.
- A viewport widget that shows one window of the document (visible lines plus a
  40-line margin) in a `widget.Entry` and draws its own scrollbar. Scrolling
  inside the window is a `Move`; the window is refilled only when it runs out.
  Because the viewport implements `fyne.Scrollable`, Fyne clips it for free.
- Large-file editing now covers everything: typing, caret movement that follows
  off either end of the window, go-to-line, indent/outdent, move/duplicate line,
  find & replace across the whole file, and saving the whole file.

### Changed

- Saving a large-file document streams page by page through the same encoding,
  line-ending and trim path as a normal save, so it never builds a copy.
- `finishSave` decides whether the buffer moved on using an edit sequence number
  instead of comparing strings, which is what makes it work for both modes.

### Fixed

- Refilling the window no longer discards edits that had not reached the document
  yet: a refill commits the window first.
- Caret callbacks no longer re-enter the refill (`SetText` moves the caret, which
  used to refill again).
- Font zoom and window resizes rebuild the window, so no blank strip appears
  below the last line and jump targets stay on screen.

## [1.3.0] - 2026-11-01

### Added

- Open size limits. Fyne lays out the whole buffer, so a big enough file used to
  exhaust memory and take the window down with it. Files over 16 MiB now ask
  before opening and load in **large-file mode** (word wrap, live word/character
  counts, undo snapshots and crash recovery off); files over 256 MiB are refused
  with an explanation. Oversized stdin is refused the same way.

### Changed

- Saving streams the encoding, line-ending translation and whitespace trim
  straight into the temp file. For a 48 MB document that is ~0.1 MB of allocation
  instead of ~47 MB per save.
- Crash-recovery snapshots are streamed the same way rather than copying the
  buffer into a byte slice first.
- Indentation detection only looks at the first 64 KiB of a file, and trimming
  trailing whitespace builds one copy instead of two.

### Fixed

- Opening a large file no longer splits the entire buffer into a `[]string` just
  to guess its indentation (16 bytes of header per line, before Fyne had laid out
  a single character).
- A file that grows past the limit between the size check and the read is refused
  instead of being silently truncated into the buffer — truncation would have
  looked like a complete document and saved back short.

## [1.2.3] - 2026-10-28

### Added

- Crash recovery for untitled buffers. Buffers with no file were never
  snapshotted, so they were exactly the ones a crash could lose; they are now
  written to a draft slot and offered back at the next launch.

### Changed

- Saves run on a background goroutine and so do recovery snapshots, so a slow
  disk or network mount no longer freezes the window. Edits typed while a save
  is in flight are kept and leave the document dirty.
- Word and character counts are recounted once typing pauses for large buffers,
  instead of on every keystroke.
- `debug.FreeOSMemory` only runs for buffers over 8 MiB, since it stops the
  world.
- Status messages clear themselves after a few seconds.
- Saving warns when the file was changed on disk by another program since it was
  opened, instead of overwriting it silently.

### Fixed

- A column on the command line (`gaze file:10:5`) put the caret one character to
  the right. The column is 1-based, like the line.
- **Regex search treated the search offset as the start of the buffer.** `^`
  matched mid-file and `\b` fired inside a word, so find could skip matches and
  replace could rewrite text that was not a match at all.
- **Discarding unsaved changes left the recovery snapshot behind**, so the edits
  the user threw away were offered back the next time the same file was opened.
- Replace All jumped the caret to the top of the buffer; it now stays where it
  was.
- Trimming trailing whitespace on save discarded the undo history. The rewrite
  is now undoable like any other whole-buffer command.
- Esc moved focus into the editor even when the find bar was closed, stealing
  the keystroke from whatever had focus.
- `gaze -v` reported a hard-coded version and could disagree with the tag it was
  built from. The version is now stamped in with `-X main.version` by both the
  Makefile and the release workflow.

## [1.2.2] - 2026-10-20

### Added

- Encoding awareness. UTF-8, UTF-8 with a byte-order mark, and UTF-16 (LE and
  BE) are detected, edited as UTF-8 internally, and written back in their
  original form. The status bar names the encoding when it is not plain UTF-8.
- Light and dark theme screenshots in the README.

### Fixed

- **Saving a UTF-16 file destroyed it.** Files were read as raw bytes and written
  straight back, so UTF-16 content loaded as garbage and the mangled buffer was
  then saved over the original. UTF-16 files now round-trip intact.
- Binary data, UTF-32, and UTF-16 without a byte-order mark are refused with an
  explanation instead of being opened and corrupted on save.
- **Whole-buffer commands could not be undone.** `widget.Entry` clears its undo
  stack on `SetText`, and the line operations and find & replace all rewrite the
  buffer that way. Gaze now keeps a bounded snapshot stack around those rewrites
  and consults Entry's stack first, so typing still undoes natively and in the
  right order.
- Undoing back to the just-loaded state clears the unsaved-changes marker again.

## [1.2.1] - 2026-10-19

### Added

- `LICENSE`, MIT.
- Application icon: `packaging/icon.svg` as the source, with `Icon.png` rendered
  from it, installed by `make install` and shipped in the Linux archive. The
  desktop entry now refers to it instead of a stock theme icon.
- `make icon` to re-render the icon from source.

### Changed

- App ID is now `io.github.amirrezasaadi.gaze-editor`, replacing
  `com.gaze.editor`, which implied ownership of a domain the project does not
  own.

  **This moves the settings directory.** Preferences and the crash-recovery
  cache live under `~/.config/<app-id>/` and are not migrated, so upgrading
  gives you a fresh configuration.

## [1.2.0] - 2026-10-19

Initial public release.

- Monospaced editing surface with Light and Dark themes
- Atomic saves, crash-recovery autosave snapshots, session restore
- Recent files, and drag & drop to open
- Find & replace with wrap-around, match case, regular expressions with `$1`
  capture groups, and a persisted search history
- Go to line, and `file:line:col` on the command line
- Line operations: indent/outdent, move line up/down, duplicate line
- Line-ending awareness (LF, CRLF, CR) and optional trim of trailing whitespace
  on save
- Word wrap, font zoom, persisted preferences
- Live status bar
- Linux, Windows and macOS builds

[Unreleased]: https://github.com/AmirrezaSaadi/gaze-editor/compare/v1.3.0...HEAD
[1.3.0]: https://github.com/AmirrezaSaadi/gaze-editor/compare/v1.2.3...v1.3.0
[1.2.3]: https://github.com/AmirrezaSaadi/gaze-editor/compare/v1.2.2...v1.2.3
[1.2.2]: https://github.com/AmirrezaSaadi/gaze-editor/compare/v1.2.1...v1.2.2
[1.2.1]: https://github.com/AmirrezaSaadi/gaze-editor/compare/v1.2.0...v1.2.1
[1.2.0]: https://github.com/AmirrezaSaadi/gaze-editor/releases/tag/v1.2.0
