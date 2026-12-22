package editor

import (
	"path/filepath"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
)

// Typing a query and pressing Enter searches the folder, and choosing a result
// opens that file at that line.
func TestFindInFilesSearchesAndOpens(t *testing.T) {
	e := newTestEditor(t)
	root := t.TempDir()
	writeAt(t, root, "a.txt", "alpha\nbeta\n")
	writeAt(t, root, "sub/b.txt", "beta two\n")
	e.SetFilesRoot(root)

	e.FindInFiles()
	if e.searchDialog == nil || e.searchEntry == nil {
		t.Fatal("the dialog did not open")
	}
	e.searchEntry.SetText("beta")
	e.searchEntry.OnSubmitted("beta")

	waitFor(t, "the search", func() bool { return len(e.searchHits) == 2 })
	waitFor(t, "the final count", func() bool {
		return strings.Contains(e.searchStatus.Text, "2 matches")
	})

	// Rows name the file relative to the folder being searched.
	if got := e.searchRowText(e.searchHits[0]); !strings.HasPrefix(got, "a.txt:2") {
		t.Fatalf("row = %q, want a.txt:2", got)
	}
	if got := e.searchRowText(e.searchHits[1]); !strings.HasPrefix(got, filepath.Join("sub", "b.txt")+":1") {
		t.Fatalf("row = %q, want sub/b.txt:1", got)
	}

	e.searchList.OnSelected(1)

	if e.searchDialog != nil {
		t.Error("choosing a result left the dialog up")
	}
	if base := filepath.Base(e.currentFile); base != "b.txt" {
		t.Fatalf("opened %q, want b.txt", e.currentFile)
	}
	if got := caretAt(e); got != "0:0" { // the start of the match
		t.Fatalf("caret = %s, want 0:0", got)
	}
	if f, ok := e.win.Canvas().Focused().(*codeView); !ok || f != e.code {
		t.Error("the keyboard did not go back to the text")
	}
}

// The dialog's checks are the find bar's: case matters only when asked, and a
// regular expression is one when asked.
func TestFindInFilesCaseAndRegex(t *testing.T) {
	e := newTestEditor(t)
	root := t.TempDir()
	writeAt(t, root, "a.txt", "Alpha\nbeta\n")
	e.SetFilesRoot(root)

	e.FindInFiles()
	find := func(query string) {
		e.searchEntry.SetText(query)
		e.startFileSearch()
		waitFor(t, "the search of "+query, func() bool {
			done := strings.Contains(e.searchStatus.Text, "match")
			return done || strings.Contains(e.searchStatus.Text, "regexp")
		})
	}

	find("alpha")
	if len(e.searchHits) != 1 {
		t.Fatalf("case-blind hits = %d, want 1", len(e.searchHits))
	}
	e.searchCase.SetChecked(true)
	find("alpha")
	if len(e.searchHits) != 0 {
		t.Fatalf("case-sensitive hits = %d, want 0", len(e.searchHits))
	}
	e.searchCase.SetChecked(false)
	e.searchRegex.SetChecked(true)
	find(`^b\w+$`)
	if len(e.searchHits) != 1 || e.searchHits[0].text != "beta" {
		t.Fatalf("regex hits = %+v, want beta", e.searchHits)
	}
	find("(")
	if !strings.Contains(e.searchStatus.Text, "regexp") {
		t.Fatalf("status = %q, want the expression's error", e.searchStatus.Text)
	}
	if len(e.searchHits) != 0 {
		t.Fatalf("a broken expression left %d hits", len(e.searchHits))
	}
}

// A search with nothing to search says so instead of opening an empty field.
func TestFindInFilesNeedsAFolder(t *testing.T) {
	e := newTestEditor(t) // an untitled buffer, no folder, no file on disk
	e.FindInFiles()
	if e.searchDialog != nil {
		t.Fatal("the dialog opened with nothing to search")
	}
	if !strings.Contains(e.status.Text, "open a folder") {
		t.Fatalf("status = %q, want a hint about the folder", e.status.Text)
	}
}

// Closing the dialog abandons a walk in flight and gives the keyboard back.
func TestFindInFilesCloses(t *testing.T) {
	e := newTestEditor(t)
	root := t.TempDir()
	writeAt(t, root, "a.txt", "needle\n")
	e.SetFilesRoot(root)
	e.FindInFiles()

	e.closeFileSearch()
	if e.searchDialog != nil || e.searchEntry != nil || e.searchList != nil {
		t.Fatal("the dialog was not forgotten")
	}
	if _, ok := e.win.Canvas().Focused().(*codeView); !ok {
		t.Error("the keyboard did not go back to the text")
	}
}

// Find in Files is in the Edit menu, with its accelerator, so the palette lists it
// too.
func TestFindInFilesIsInTheMenuAndPalette(t *testing.T) {
	e := newTestEditor(t)
	it := menuItem(e, "Edit", "Find in Files…")
	if it == nil {
		t.Fatal("Edit has no Find in Files entry")
	}
	ks, ok := it.Shortcut.(fyne.KeyboardShortcut)
	if !ok || ks.Key() != fyne.KeyF || ks.Mod() != fyne.KeyModifierControl|fyne.KeyModifierShift {
		t.Fatalf("shortcut = %s", shortcutText(it.Shortcut))
	}
	found := false
	for _, r := range e.commandRows() {
		if r.label == "Find in Files…" {
			found = true
		}
	}
	if !found {
		t.Error("the palette does not list Find in Files")
	}
}
