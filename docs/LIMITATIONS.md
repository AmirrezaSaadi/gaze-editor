# Known limitations

Back to the [README](../README.md).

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
