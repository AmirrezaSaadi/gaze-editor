package editor

import (
	"os"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
)

// reloadFile waits for a reload of path to finish and returns the buffer.
func reloadFile(t *testing.T, e *Editor) {
	t.Helper()
	before := e.editSeq
	e.ReloadFile()
	waitFor(t, "the reload", func() bool { return e.editSeq != before && !e.loading })
}

// reloadInto runs the read a confirmed reload performs, without the question.
func reloadInto(t *testing.T, e *Editor, path string) {
	t.Helper()
	before := e.editSeq
	e.reloadFrom(path)
	waitFor(t, "the reload", func() bool { return e.editSeq != before })
}

// An edited buffer is asked about first: a reload throws the edits away.
func TestReloadAsksBeforeDroppingEdits(t *testing.T) {
	e := newTestEditor(t)
	path := writeFile(t, "a.txt", "one\n")
	openFile(t, e, path)
	e.code.setCaret(pos{row: 0, col: 3})
	text(e, " edited")

	e.ReloadFile()

	if n := len(e.win.Canvas().Overlays().List()); n == 0 {
		t.Fatal("a dirty buffer should ask before losing its edits")
	}
	if got, want := e.text(), "one edited\n"; got != want {
		t.Fatalf("buffer = %q: nothing should be read before the answer", got)
	}
}

// A reload reads the file again into the tab that already holds it, so the tab
// count and the place in the tab bar do not change.
func TestReloadReplacesTheBuffer(t *testing.T) {
	e := newTestEditor(t)
	path := writeFile(t, "a.txt", "one\ntwo\nthree\n")
	openFile(t, e, path)

	if err := os.WriteFile(path, []byte("one\nTWO\nthree\nfour\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	reloadFile(t, e)

	if got, want := e.text(), "one\nTWO\nthree\nfour\n"; got != want {
		t.Fatalf("buffer = %q, want %q", got, want)
	}
	if n := e.TabCount(); n != 1 {
		t.Fatalf("tabs = %d, want 1: a reload replaces, it does not open", n)
	}
	if e.IsDirty() {
		t.Fatal("a reloaded buffer should be clean")
	}
	if e.currentFile != path {
		t.Fatalf("path = %q, want %q", e.currentFile, path)
	}
}

// The caret keeps its line across a reload, even when the text around it changed.
func TestReloadKeepsTheCaretLine(t *testing.T) {
	e := newTestEditor(t)
	path := writeFile(t, "a.txt", "one\ntwo\nthree\nfour\n")
	openFile(t, e, path)
	e.code.setCaret(pos{row: 2, col: 2})
	e.code.render()

	if err := os.WriteFile(path, []byte("one\ntwo\nTHREE\nfour\nfive\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	reloadFile(t, e)

	if got, want := caretAt(e), "2:2"; got != want {
		t.Fatalf("caret = %s, want %s", got, want)
	}
}

// A reload of a file that got shorter keeps the caret inside the text.
func TestReloadClampsTheCaret(t *testing.T) {
	e := newTestEditor(t)
	path := writeFile(t, "a.txt", "one\ntwo\nthree\nfour\n")
	openFile(t, e, path)
	e.code.setCaret(pos{row: 3, col: 3})
	e.code.render()

	if err := os.WriteFile(path, []byte("one\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	reloadFile(t, e)

	// "one\n" is two lines to the document - the text and the empty line after the
	// final newline - so the caret lands at the start of that empty line.
	if got, want := caretAt(e), "1:0"; got != want {
		t.Fatalf("caret = %s, want %s (clamped to the last line)", got, want)
	}
}

// The edits made before a reload are gone, and undo has nothing to bring back.
func TestReloadDropsTheHistory(t *testing.T) {
	e := newTestEditor(t)
	path := writeFile(t, "a.txt", "one\n")
	openFile(t, e, path)
	e.code.setCaret(pos{row: 0, col: 3})
	text(e, " edited")
	if !e.IsDirty() {
		t.Fatal("typing should leave the buffer dirty")
	}

	reloadInto(t, e, path)

	if e.text() != "one\n" {
		t.Fatalf("buffer = %q, want the file's text", e.text())
	}
	if e.IsDirty() {
		t.Fatal("a reloaded buffer should be clean")
	}
	if len(e.code.undo) != 0 {
		t.Fatalf("undo history = %d entries, want none", len(e.code.undo))
	}
}

// A reload marks the file as read, so the next save does not ask about an outside
// change it has already taken.
func TestReloadRecordsTheDiskState(t *testing.T) {
	e := newTestEditor(t)
	path := writeFile(t, "a.txt", "one\n")
	openFile(t, e, path)

	if err := os.WriteFile(path, []byte("two\nthree\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	// A write within the same clock tick and the same size would not show up in a
	// modification time, so the time is set explicitly rather than slept for.
	later := time.Now().Add(2 * time.Second)
	if err := os.Chtimes(path, later, later); err != nil {
		t.Fatal(err)
	}
	if !e.externalChange(path) {
		t.Fatal("the file should look changed before the reload")
	}
	reloadFile(t, e)
	if e.externalChange(path) {
		t.Fatal("the file should look read after the reload")
	}
}

// A buffer with no file behind it has nothing to reload, and says so rather than
// opening a file dialog or clearing the text.
func TestReloadWithoutAFile(t *testing.T) {
	e := newTestEditor(t)
	setBuffer(e, "scratch\n")

	e.ReloadFile()

	if got := e.text(); got != "scratch\n" {
		t.Fatalf("buffer = %q, want it untouched", got)
	}
	if got := e.status.Text; got != "nothing to reload — this buffer has no file" {
		t.Fatalf("status = %q", got)
	}
	if n := e.TabCount(); n != 1 {
		t.Fatalf("tabs = %d, want 1", n)
	}
}

// Reload is in the File menu with Ctrl+R, so it can be found without the docs.
func TestReloadIsInTheFileMenu(t *testing.T) {
	e := newTestEditor(t)
	menu := e.win.MainMenu()
	if menu == nil {
		t.Fatal("no main menu")
	}
	var found *fyne.MenuItem
	for _, m := range menu.Items {
		if m.Label != "File" {
			continue
		}
		for _, it := range m.Items {
			if it.Label == "Reload from Disk" {
				found = it
			}
		}
	}
	if found == nil {
		t.Fatal("no Reload from Disk in the File menu")
	}
	cs, ok := found.Shortcut.(*desktop.CustomShortcut)
	if !ok || cs.KeyName != fyne.KeyR || cs.Modifier != fyne.KeyModifierControl {
		t.Fatalf("shortcut = %v, want Ctrl+R", found.Shortcut)
	}
}

// Clicking beside the numbers - in the padding or in the gap that separates them
// from the text - puts the caret at the start of that line. It must not select the
// line: a click that was meant for the text should not leave a highlighted range.
func TestClickBesideTheNumbersPlacesTheCaret(t *testing.T) {
	e := newTestEditor(t)
	setBuffer(e, "alpha\nbeta\ngamma\n")
	v := e.code
	v.render()

	lineH, _ := v.metrics()
	y := v.inset() + lineH*1 + lineH/2
	// The gap is the strip between the numbers' box and the first character.
	for _, x := range []float32{v.textX() - 1, v.textX() - 5} {
		v.MouseDown(&desktop.MouseEvent{PointEvent: fyne.PointEvent{Position: fyne.NewPos(x, y)}})
		v.MouseUp(&desktop.MouseEvent{PointEvent: fyne.PointEvent{Position: fyne.NewPos(x, y)}})
		v.render()
		if v.HasSelection() {
			t.Fatalf("click at x=%v selected %v..%v", x, v.anchor, v.caret)
		}
		if got, want := v.caret, (pos{row: 1, col: 0}); got != want {
			t.Fatalf("click at x=%v left the caret at %v, want %v", x, got, want)
		}
	}
}

// A click on a number still selects the line it belongs to.
func TestClickOnANumberStillSelectsTheLine(t *testing.T) {
	e := newTestEditor(t)
	setBuffer(e, "alpha\nbeta\n")
	v := e.code
	v.render()

	lineH, charW := v.metrics()
	x := v.inset() + charW/2
	y := v.inset() + lineH + lineH/2
	v.MouseDown(&desktop.MouseEvent{PointEvent: fyne.PointEvent{Position: fyne.NewPos(x, y)}})
	v.MouseUp(&desktop.MouseEvent{PointEvent: fyne.PointEvent{Position: fyne.NewPos(x, y)}})
	if !v.HasSelection() {
		t.Fatal("a click on the number should select its line")
	}
	if from, to, _ := v.selRange(); from.row != 1 || to.row != 1 || from.col != 0 || to.col != 4 {
		t.Fatalf("selection = %v..%v, want the whole of line 1", from, to)
	}
}

// The caret's line is drawn as a band behind the text, and the band follows the
// caret and the scrolling.
func TestCurrentLineBand(t *testing.T) {
	e := newTestEditor(t)
	setBuffer(e, "one\ntwo\nthree\nfour\n")
	v := e.code
	v.setCaret(pos{row: 2, col: 0})
	v.render()

	if !v.lineHL.Visible() {
		t.Fatal("the current line should be drawn")
	}
	lineH, _ := v.metrics()
	if got, want := v.lineHL.Position().Y, v.inset()+2*lineH; got != want {
		t.Fatalf("band y = %v, want %v for the caret's row", got, want)
	}
	v.setCaret(pos{row: 3, col: 1})
	v.render()
	if got, want := v.lineHL.Position().Y, v.inset()+3*lineH; got != want {
		t.Fatalf("band y = %v after moving, want %v", got, want)
	}
	// It spans the text, and stops short of the scrollbar.
	right := v.Size().Width - v.barWidth()
	if got := v.lineHL.Position().X + v.lineHL.Size().Width; got != right {
		t.Fatalf("band ends at %v, want %v", got, right)
	}
}

// The current line number is brighter than the rest, and the rest are faded.
func TestCurrentLineNumberStandsOut(t *testing.T) {
	e := newTestEditor(t)
	setBuffer(e, "one\ntwo\nthree\n")
	v := e.code
	v.setCaret(pos{row: 1, col: 0})
	v.render()

	if len(v.numTexts) < 2 {
		t.Fatalf("only %d numbers drawn", len(v.numTexts))
	}
	if v.numTexts[1].Color != v.numBright {
		t.Fatalf("the caret's number is %v, want the bright colour %v", v.numTexts[1].Color, v.numBright)
	}
	if v.numTexts[0].Color != v.numDim {
		t.Fatalf("line 1's number is %v, want the dim colour %v", v.numTexts[0].Color, v.numDim)
	}
	if v.numDim.A >= v.numBright.A {
		t.Fatalf("dim alpha %#x is not below bright alpha %#x", v.numDim.A, v.numBright.A)
	}
}

// A reload that fails - the file was deleted, say - must not leave the reload
// pointing at a tab: the next file opened would replace that buffer instead of
// getting a tab of its own.
func TestFailedReloadLeavesNoTargetBehind(t *testing.T) {
	e := newTestEditor(t)
	gone := writeFile(t, "gone.txt", "one\n")
	openFile(t, e, gone)
	if err := os.Remove(gone); err != nil {
		t.Fatal(err)
	}

	e.ReloadFile() // fails: there is nothing there to read
	waitFor(t, "the failed reload", func() bool { return e.reloadTab == -1 })

	other := writeFile(t, "other.txt", "two\n")
	openFile(t, e, other)

	if n := e.TabCount(); n != 2 {
		t.Fatalf("tabs = %d, want 2: the open after a failed reload should add a tab", n)
	}
	if got := e.text(); got != "two\n" {
		t.Fatalf("the active buffer = %q, want the newly opened file", got)
	}
	if got := e.TabPaths()[0]; got != gone {
		t.Fatalf("tab 0 = %q, want the buffer with the deleted file", got)
	}
}
