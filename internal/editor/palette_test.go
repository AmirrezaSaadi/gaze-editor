package editor

import (
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
)

// The palette is built from the menu bar, so every command the menus offer is in it
// - including the language list, flattened from its submenu.
func TestPaletteListsTheMenus(t *testing.T) {
	e := newTestEditor(t)

	rows := e.commandRows()
	if len(rows) < 30 {
		t.Fatalf("rows = %d, want the whole menu bar", len(rows))
	}
	have := map[string]pickRow{}
	for _, r := range rows {
		have[r.label] = r
	}
	for _, want := range []string{"New", "Save", "Find & Replace…", "Word Wrap",
		"Toggle Theme", "Line Numbers", "About Gaze"} {
		if _, ok := have[want]; !ok {
			t.Errorf("the palette has no %q row", want)
		}
	}
	if _, ok := have["Open Recent"]; ok {
		t.Error("the palette lists Open Recent; files are Quick Open's job")
	}
	if _, ok := have["Language: Go"]; !ok {
		t.Errorf("the language submenu is not flattened into the palette")
	}
	// A command that carries an accelerator says so, next to the name.
	if got := have["Save"].detail; got != "Ctrl+S" {
		t.Errorf("Save shows %q, want Ctrl+S", got)
	}
	if got := have["Move Line Up"].detail; got != "Ctrl+Shift+Up" {
		t.Errorf("Move Line Up shows %q, want Ctrl+Shift+Up", got)
	}
}

// Typing filters the commands and Enter runs the highlighted one.
func TestPaletteRunsTheHighlightedCommand(t *testing.T) {
	e := newTestEditor(t)
	e.SetContent("b\na\n", "")
	before := e.wrap

	e.CommandPalette()
	if e.palette.dialog == nil {
		t.Fatal("the palette did not open")
	}
	e.palette.entry.SetText("wrap")
	if len(e.palette.shown) == 0 || e.palette.shown[0].label != "Word Wrap" {
		t.Fatalf("first match for \"wrap\" = %+v, want Word Wrap", e.palette.shown)
	}
	e.palette.accept()

	if e.palette.dialog != nil {
		t.Error("the palette stayed up after Enter")
	}
	if e.wrap == before {
		t.Error("Word Wrap did not toggle")
	}
	if f, ok := e.win.Canvas().Focused().(*codeView); !ok || f != e.code {
		t.Error("the keyboard did not go back to the text")
	}
}

// A command with no shortcut shows only its name; a query that matches nothing
// leaves the palette up with nothing to run.
func TestPaletteNoMatchAndNoDetail(t *testing.T) {
	e := newTestEditor(t)
	e.CommandPalette()

	e.palette.entry.SetText("uppercase")
	if got := e.palette.shown[0].rowText(); got != "Uppercase" {
		t.Fatalf("row = %q, want just the name", got)
	}

	e.palette.entry.SetText("zzzzz")
	if len(e.palette.shown) != 0 {
		t.Fatalf("rows = %d for a query that matches nothing", len(e.palette.shown))
	}
	e.palette.accept() // nothing to take: must not panic or close
	if e.palette.dialog == nil {
		t.Error("Enter with no match closed the palette")
	}
}

// The arrows and Escape work in the palette exactly as they do in Quick Open: the
// list moves, and Escape closes and hands the keyboard back.
func TestPaletteArrowsAndEscape(t *testing.T) {
	e := newTestEditor(t)
	e.CommandPalette()

	n := len(e.palette.shown)
	if n < 3 {
		t.Fatalf("rows = %d", n)
	}
	e.palette.entry.TypedKey(&fyne.KeyEvent{Name: fyne.KeyDown})
	if e.palette.sel != 1 {
		t.Fatalf("highlight = %d after Down, want 1", e.palette.sel)
	}
	e.palette.entry.TypedKey(&fyne.KeyEvent{Name: fyne.KeyUp})
	if e.palette.sel != 0 {
		t.Fatalf("highlight = %d after Up, want 0", e.palette.sel)
	}

	e.palette.entry.TypedKey(&fyne.KeyEvent{Name: fyne.KeyEscape})
	if e.palette.dialog != nil {
		t.Error("Escape left the palette up")
	}
	if _, ok := e.win.Canvas().Focused().(*codeView); !ok {
		t.Error("Escape did not give the keyboard back to the text")
	}
}

// The palette is reachable from the menu bar, with its accelerator.
func TestPaletteIsInTheMenu(t *testing.T) {
	e := newTestEditor(t)
	it := menuItem(e, "File", "Command Palette...")
	if it == nil {
		t.Fatal("File has no Command Palette entry")
	}
	ks, ok := it.Shortcut.(fyne.KeyboardShortcut)
	if !ok {
		t.Fatalf("shortcut = %T", it.Shortcut)
	}
	if ks.Key() != fyne.KeyP || ks.Mod() != fyne.KeyModifierControl|fyne.KeyModifierShift {
		t.Fatalf("shortcut = %s", shortcutText(it.Shortcut))
	}
	if it.Action == nil {
		t.Fatal("the entry has no action")
	}
}

// shortcutText writes a shortcut the way the menus show it.
func TestShortcutText(t *testing.T) {
	cases := []struct {
		sc   fyne.Shortcut
		want string
	}{
		{&desktop.CustomShortcut{KeyName: fyne.KeyN, Modifier: fyne.KeyModifierControl}, "Ctrl+N"},
		{&desktop.CustomShortcut{KeyName: fyne.KeyP, Modifier: fyne.KeyModifierControl | fyne.KeyModifierShift}, "Ctrl+Shift+P"},
		{&desktop.CustomShortcut{KeyName: fyne.KeyS, Modifier: fyne.KeyModifierControl | fyne.KeyModifierShift}, "Ctrl+Shift+S"},
		{&desktop.CustomShortcut{KeyName: fyne.KeyEqual, Modifier: fyne.KeyModifierControl}, "Ctrl+="},
		{nil, ""},
	}
	for _, c := range cases {
		var sc fyne.Shortcut
		if c.sc != nil {
			sc = c.sc
		}
		if got := shortcutText(sc); got != c.want {
			t.Errorf("shortcutText = %q, want %q", got, c.want)
		}
	}
}

// menuItem finds a label under a top-level menu.
func menuItem(e *Editor, menu, label string) *fyne.MenuItem {
	m := e.win.MainMenu()
	if m == nil {
		return nil
	}
	for _, top := range m.Items {
		if top.Label != menu {
			continue
		}
		for _, it := range top.Items {
			if it != nil && it.Label == label {
				return it
			}
		}
	}
	return nil
}

// The palette's rows all say where they came from, so a long label narrows the
// detail rather than the name that identifies the command.
func TestPaletteRowText(t *testing.T) {
	r := pickRow{label: "Sort Lines", detail: "Edit"}
	if got, want := r.rowText(), "Sort Lines   Edit"; got != want {
		t.Fatalf("rowText = %q, want %q", got, want)
	}
	if !strings.HasPrefix(r.rowText(), r.label) {
		t.Fatal("the name must lead the row")
	}
}
