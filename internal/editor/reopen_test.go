package editor

import (
	"os"
	"testing"
)

// Closing a clean tab and reopening it brings the buffer back, with the caret
// where it was.
func TestReopenClosedTab(t *testing.T) {
	e := newTestEditor(t)
	path := writeFile(t, "a.txt", "line one\nline two\nline three\n")
	openFile(t, e, path)
	e.gotoLineCol(2, 4)

	e.CloseTab()
	if e.TabCount() != 1 || e.currentFile != "" {
		t.Fatalf("%d tabs after closing, want the empty one left behind", e.TabCount())
	}
	e.ReopenClosedTab()
	waitFor(t, "the reopen", func() bool { return e.currentFile == path && e.TabCount() == 1 })

	if row, col := caret(e); row != 1 || col != 4 {
		t.Fatalf("caret at %d:%d after reopening, want 1:4", row, col)
	}
	if e.TabDirty(e.active) {
		t.Fatal("a clean buffer reopened from disk should not be dirty")
	}
}

// A dirty buffer whose text was kept comes back dirty, with its changes.
func TestReopenKeepsDirtyText(t *testing.T) {
	e := newTestEditor(t)
	path := writeFile(t, "a.txt", "one\n")
	openFile(t, e, path)
	text(e, "changed ")

	e.removeTab(e.active) // what the discard confirms
	e.ReopenClosedTab()
	if e.currentFile != path {
		t.Fatalf("showing %q after reopen, want %q", e.currentFile, path)
	}
	if got := e.text(); got != "changed one\n" {
		t.Fatalf("text = %q, want the unsaved changes back", got)
	}
	if !e.TabDirty(e.active) {
		t.Fatal("a dirty buffer brought back should still be dirty")
	}
}

// Reopening a background tab puts the caret back where that tab left it.
func TestReopenBackgroundTabKeepsItsCaret(t *testing.T) {
	e := newTestEditor(t)
	a := writeFile(t, "a.txt", "a\n")
	b := writeFile(t, "b.txt", "one\ntwo\nthree\n")
	openFile(t, e, a)
	openFile(t, e, b)
	e.gotoLineCol(3, 2)
	e.activate(0)

	e.closeTab(1, nil)
	e.ReopenClosedTab()
	waitFor(t, "the reopen", func() bool { return e.currentFile == b })
	if row, col := caret(e); row != 2 || col != 2 {
		t.Fatalf("caret at %d:%d, want 2:2", row, col)
	}
}

// The stack is last-in first-out and bounded.
func TestReopenClosedTabIsLastInFirstOut(t *testing.T) {
	e := newTestEditor(t)
	a := writeFile(t, "a.txt", "a\n")
	b := writeFile(t, "b.txt", "b\n")
	c := writeFile(t, "c.txt", "c\n")
	openFile(t, e, a)
	openFile(t, e, b)
	openFile(t, e, c)

	e.CloseTab() // c
	e.CloseTab() // b
	e.ReopenClosedTab()
	waitFor(t, "b", func() bool { return e.currentFile == b })
	e.ReopenClosedTab()
	waitFor(t, "c", func() bool { return e.currentFile == c })

	e.ReopenClosedTab()
	if got := e.TabCount(); got != 3 {
		t.Fatalf("%d tabs after reopening with an empty stack, want 3", got)
	}

	for range maxClosedTabs + 2 {
		p := writeFile(t, "x.txt", "x\n")
		openFile(t, e, p)
		e.CloseTab()
	}
	if got := len(e.closed); got != maxClosedTabs {
		t.Fatalf("kept %d closed tabs, want %d", got, maxClosedTabs)
	}
}

// An untitled buffer has no path to come back to, so closing it is not
// remembered.
func TestReopenIgnoresUntitled(t *testing.T) {
	e := newTestEditor(t)
	e.NewFile()
	e.removeTab(e.active)
	if got := len(e.closed); got != 0 {
		t.Fatalf("remembered %d untitled buffers", got)
	}
	e.ReopenClosedTab()
	if got := e.TabCount(); got != 1 {
		t.Fatalf("%d tabs after reopening nothing, want 1", got)
	}
}

// A file that is gone by the time it is reopened is reported, not opened.
func TestReopenMissingFile(t *testing.T) {
	e := newTestEditor(t)
	path := writeFile(t, "a.txt", "a\n")
	openFile(t, e, path)
	e.CloseTab()
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	e.ReopenClosedTab()
	if e.TabCount() != 1 || e.currentFile != "" {
		t.Fatalf("tabs=%d current=%q after reopening a missing file", e.TabCount(), e.currentFile)
	}
}

// The File menu carries the command and its shortcut, so the palette picks it
// up along with the rest.
func TestReopenIsInTheMenuAndPalette(t *testing.T) {
	e := newTestEditor(t)
	for _, r := range e.commandRows() {
		if r.label == "Reopen Closed Tab" {
			if r.detail != "Ctrl+Shift+T" {
				t.Fatalf("shortcut = %q, want Ctrl+Shift+T", r.detail)
			}
			return
		}
	}
	t.Fatal("the palette has no Reopen Closed Tab row")
}
