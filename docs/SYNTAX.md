# Syntax highlighting

Back to the [README](../README.md).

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
