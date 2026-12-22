package editor

import (
	"os"
	"path/filepath"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"
)

// A name that starts with the query comes before a directory that does, which comes
// before a name that contains it, which comes before letters that merely appear in
// order.
func TestQuickRankOrdersMatches(t *testing.T) {
	cases := []struct {
		item  pickRow
		query string
		want  int
	}{
		{pickRow{label: "main.go", detail: "~/src/app"}, "main", 0},
		{pickRow{label: "app.go", detail: "~/src/gaze-editor"}, "gaze", 1},
		{pickRow{label: "domain.go", detail: "~/src/app"}, "main", 2},
		{pickRow{label: "notes.txt", detail: "~/src/notmain"}, "main", 3},
		{pickRow{label: "gaze.txt", detail: "~/x"}, "gz", 4},
		{pickRow{label: "gate.txt", detail: "~/x"}, "zzz", -1},
		{pickRow{label: "anything", detail: ""}, "", 0},
	}
	for _, c := range cases {
		if got := pickRank(c.item, c.query); got != c.want {
			t.Errorf("pickRank(%q, %q) = %d, want %d", c.item.label, c.query, got, c.want)
		}
	}
}

// The list starts with the buffers that are open, and a file that is open is not
// listed again among the recent files.
func TestQuickItemsListBuffersThenRecentFiles(t *testing.T) {
	e := newTestEditor(t)
	dir := t.TempDir()
	writeFiles(t, dir, "one.txt", "two.txt", "three.txt")
	e.OpenPath(filepath.Join(dir, "one.txt"))
	e.addRecent(filepath.Join(dir, "one.txt")) // open already: not repeated
	e.addRecent(filepath.Join(dir, "two.txt"))

	items := e.quickRows()
	if len(items) != 2 {
		t.Fatalf("%d items, want 2: %+v", len(items), items)
	}
	if items[0].tab != 0 || items[0].label != "one.txt" {
		t.Fatalf("first item = %+v, want the open buffer", items[0])
	}
	if items[1].tab != -1 || items[1].path != filepath.Join(dir, "two.txt") {
		t.Fatalf("second item = %+v, want the recent file", items[1])
	}
}

// Typing filters the list and Enter opens the first match.
func TestQuickOpenOpensTheFirstMatch(t *testing.T) {
	e := newTestEditor(t)
	dir := t.TempDir()
	writeFiles(t, dir, "alpha.txt", "beta.txt")
	e.addRecent(filepath.Join(dir, "alpha.txt"))
	e.addRecent(filepath.Join(dir, "beta.txt"))

	e.QuickOpen()
	if e.quick.dialog == nil || e.quick.entry == nil {
		t.Fatal("Quick Open did not open")
	}
	// The empty untitled buffer the editor starts with, then the two recents.
	if got, want := len(e.quick.shown), 3; got != want {
		t.Fatalf("%d rows before typing, want %d", got, want)
	}
	e.quick.entry.SetText("beta")
	if got, want := len(e.quick.shown), 1; got != want {
		t.Fatalf("%d rows for \"beta\", want %d", got, want)
	}
	e.quick.accept()

	if e.quick.dialog != nil {
		t.Fatal("the field stayed up after opening a file")
	}
	if got := bufferText(e); got != "beta.txt\n" {
		t.Fatalf("buffer = %q after Enter, want beta.txt", got)
	}
	if f := e.win.Canvas().Focused(); f != e.code {
		t.Fatalf("focused = %T after quick open, want the text", f)
	}
}

// A query that matches nothing leaves Enter with nothing to do and the field up.
func TestQuickOpenWithNoMatch(t *testing.T) {
	e := newTestEditor(t)
	dir := t.TempDir()
	writeFiles(t, dir, "alpha.txt")
	e.addRecent(filepath.Join(dir, "alpha.txt"))

	e.QuickOpen()
	e.quick.entry.SetText("zzzz")
	if len(e.quick.shown) != 0 {
		t.Fatalf("rows = %d for a query that matches nothing", len(e.quick.shown))
	}
	e.quick.accept()
	if e.quick.dialog == nil {
		t.Fatal("the field closed itself on an empty list")
	}
	if got := bufferText(e); got != "" {
		t.Fatalf("buffer = %q, want it untouched", got)
	}
	e.quick.close()
}

// Choosing an open buffer switches to its tab instead of reading the file again.
func TestQuickOpenSwitchesToAnOpenBuffer(t *testing.T) {
	e := newTestEditor(t)
	dir := t.TempDir()
	writeFiles(t, dir, "one.txt", "two.txt")
	e.OpenPath(filepath.Join(dir, "one.txt"))
	e.OpenPath(filepath.Join(dir, "two.txt"))

	e.QuickOpen()
	e.quick.entry.SetText("one")
	e.quick.accept()
	if got := bufferText(e); got != "one.txt\n" {
		t.Fatalf("buffer = %q after choosing one.txt", got)
	}
	if e.TabCount() != 2 {
		t.Fatalf("%d buffers, want the existing 2", e.TabCount())
	}
}

// Closing the field puts the keyboard back in the text.
func TestQuickOpenCloses(t *testing.T) {
	e := newTestEditor(t)
	e.QuickOpen()
	e.win.Canvas().Focus(e.quick.entry)
	e.quick.close()
	if e.quick.dialog != nil || e.quick.entry != nil || e.quick.list != nil {
		t.Fatal("the field was not forgotten")
	}
	if f := e.win.Canvas().Focused(); f != e.code {
		t.Fatalf("focused = %T after closing, want the text", f)
	}
	test.Type(e.code, "x")
	if got := bufferText(e); got != "x" {
		t.Fatalf("buffer = %q after typing, want x", got)
	}
}

// The arrow keys move the highlight while the field keeps the keyboard: Up and Down
// wrap at either end, and Enter opens whatever they landed on.
func TestQuickOpenArrowKeys(t *testing.T) {
	e := newTestEditor(t)
	dir := t.TempDir()
	writeFiles(t, dir, "alpha.txt", "beta.txt", "gamma.txt")
	e.addRecent(filepath.Join(dir, "alpha.txt"))
	e.addRecent(filepath.Join(dir, "beta.txt"))
	e.addRecent(filepath.Join(dir, "gamma.txt"))

	e.QuickOpen()
	// The untitled buffer the editor starts with, then the recents newest first.
	if got := len(e.quick.shown); got != 4 {
		t.Fatalf("%d rows, want 4", got)
	}
	if e.quick.sel != 0 {
		t.Fatalf("highlight starts at %d", e.quick.sel)
	}
	e.quick.entry.TypedKey(&fyne.KeyEvent{Name: fyne.KeyDown})
	if e.quick.sel != 1 {
		t.Fatalf("highlight = %d after Down, want 1", e.quick.sel)
	}
	e.quick.entry.TypedKey(&fyne.KeyEvent{Name: fyne.KeyUp})
	if e.quick.sel != 0 {
		t.Fatalf("highlight = %d after Up, want 0", e.quick.sel)
	}
	e.quick.entry.TypedKey(&fyne.KeyEvent{Name: fyne.KeyUp}) // wraps round to the last row
	if e.quick.sel != 3 {
		t.Fatalf("highlight = %d after Up at the top, want 3", e.quick.sel)
	}
	e.quick.entry.TypedKey(&fyne.KeyEvent{Name: fyne.KeyEnter})
	if e.quick.dialog != nil {
		t.Fatal("Enter did not close the field")
	}
	if got := bufferText(e); got != "alpha.txt\n" {
		t.Fatalf("buffer = %q after Enter on the last row, want alpha.txt", got)
	}
}

// Clicking the field leaves the field focused, so the arrows keep working after the
// mouse has been used.
func TestQuickOpenClickKeepsTheArrows(t *testing.T) {
	e := newTestEditor(t)
	dir := t.TempDir()
	writeFiles(t, dir, "a.txt", "b.txt")
	e.addRecent(filepath.Join(dir, "a.txt"))
	e.addRecent(filepath.Join(dir, "b.txt"))
	e.QuickOpen()

	e.quick.entry.MouseDown(&desktop.MouseEvent{}) // what a click on the field does
	f, ok := e.win.Canvas().Focused().(*quickEntry)
	if !ok || f != e.quick.entry {
		t.Fatalf("focused = %T after a click, want the field", e.win.Canvas().Focused())
	}
	f.TypedKey(&fyne.KeyEvent{Name: fyne.KeyDown})
	if e.quick.sel != 1 {
		t.Fatalf("highlight = %d after Down from a clicked field, want 1", e.quick.sel)
	}
}

// Escape closes the field, the same key that closes the find bar.
func TestQuickOpenEscape(t *testing.T) {
	e := newTestEditor(t)
	e.QuickOpen()
	if e.quick.dialog == nil {
		t.Fatal("Quick Open did not open")
	}
	e.escape() // what the canvas Escape shortcut runs
	if e.quick.dialog != nil {
		t.Fatal("Escape did not close the field")
	}
	if f := e.win.Canvas().Focused(); f != e.code {
		t.Fatalf("focused = %T after Escape, want the text", f)
	}
}

// isSubsequence is what lets "gz" find "gaze".
func TestIsSubsequence(t *testing.T) {
	cases := []struct {
		q, s string
		want bool
	}{
		{"gz", "gaze", true},
		{"zg", "gaze", false},
		{"ga", "gaze", true},
		{"", "gaze", true},
		{"gazee", "gaze", false},
	}
	for _, c := range cases {
		if got := isSubsequence(c.q, c.s); got != c.want {
			t.Errorf("isSubsequence(%q, %q) = %v, want %v", c.q, c.s, got, c.want)
		}
	}
}

// A file that has gone from the disk since it was opened still appears, and opening
// it reports the problem rather than panicking.
func TestQuickOpenMissingRecentFile(t *testing.T) {
	e := newTestEditor(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "gone.txt")
	writeFiles(t, dir, "gone.txt")
	e.addRecent(path)
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, it := range e.quickMatches("gone") {
		if it.path == path {
			found = true
		}
	}
	if !found {
		t.Fatal("the recent file was dropped from the list")
	}
}
