package editor

import (
	"bytes"
	"os"
	"testing"
)

// Changing the line-ending convention changes what a save writes, and the
// buffer is dirty until it is saved because the file still has the old one.
func TestSetEOLWritesTheNewEndings(t *testing.T) {
	e := newTestEditor(t)
	path := writeFile(t, "a.txt", "one\ntwo\n")
	openFile(t, e, path)
	if e.eolLabel() != eolLF {
		t.Fatalf("opened with %q line endings, want LF", e.eolLabel())
	}

	e.SetEOL(eolCRLF)
	if !e.TabDirty(e.active) {
		t.Fatal("changing the line endings should leave the buffer dirty")
	}
	if e.eolLabel() != eolCRLF {
		t.Fatalf("line endings = %q, want CRLF", e.eolLabel())
	}
	e.SaveFile()
	waitFor(t, "the save", func() bool { return !e.saving && !e.TabDirty(e.active) })

	saved, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(saved) != "one\r\ntwo\r\n" {
		t.Fatalf("saved %q, want CRLF line endings", saved)
	}
}

func TestSetEncodingWritesTheChosenEncoding(t *testing.T) {
	e := newTestEditor(t)
	path := writeFile(t, "a.txt", "hi\n")
	openFile(t, e, path)

	e.SetEncoding(encUTF16LE)
	if !e.TabDirty(e.active) {
		t.Fatal("changing the encoding should leave the buffer dirty")
	}
	e.SaveFile()
	waitFor(t, "the save", func() bool { return !e.saving && !e.TabDirty(e.active) })

	saved, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(saved, bomUTF16LE) {
		t.Fatalf("saved %q, want a UTF-16 LE byte-order mark", saved)
	}
	// The file reads back as the same text in a fresh editor.
	e2 := newTestEditor(t)
	openFile(t, e2, path)
	if got := e2.text(); got != "hi\n" {
		t.Fatalf("reopened as %q, want %q", got, "hi\n")
	}
	if e2.encodingName() != encUTF16LE {
		t.Fatalf("reopened with encoding %q, want %q", e2.encodingName(), encUTF16LE)
	}
}

func TestSetEncodingAddsAUTF8BOM(t *testing.T) {
	e := newTestEditor(t)
	path := writeFile(t, "a.txt", "hi\n")
	openFile(t, e, path)

	e.SetEncoding(encUTF8BOM)
	e.SaveFile()
	waitFor(t, "the save", func() bool { return !e.saving && !e.TabDirty(e.active) })

	saved, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(saved, bomUTF8) || string(saved[len(bomUTF8):]) != "hi\n" {
		t.Fatalf("saved %q, want a UTF-8 BOM followed by the text", saved)
	}
}

// The menu shows what the buffer will be saved as, and follows a change.
func TestFormatMenuShowsTheCurrentFormat(t *testing.T) {
	e := newTestEditor(t)
	path := writeFile(t, "a.txt", "one\r\ntwo\r\n")
	openFile(t, e, path)

	if !e.eolItems[eolCRLF].Checked || e.eolItems[eolLF].Checked {
		t.Fatalf("opened CRLF file: LF checked=%v, CRLF checked=%v",
			e.eolItems[eolLF].Checked, e.eolItems[eolCRLF].Checked)
	}
	if !e.encItems[encUTF8].Checked {
		t.Fatal("a plain UTF-8 file should have UTF-8 checked")
	}

	e.SetEncoding(encUTF8BOM)
	if !e.encItems[encUTF8BOM].Checked || e.encItems[encUTF8].Checked {
		t.Fatal("the encoding checkmark did not move")
	}
	e.SetEOL(eolLF)
	if !e.eolItems[eolLF].Checked || e.eolItems[eolCRLF].Checked {
		t.Fatal("the line-ending checkmark did not move")
	}
	// The checkmarks are per buffer: another file keeps its own.
	other := writeFile(t, "b.txt", "x\n")
	openFile(t, e, other)
	if !e.eolItems[eolLF].Checked || !e.encItems[encUTF8].Checked {
		t.Fatal("the second file should show its own format")
	}
	e.activate(0)
	if !e.eolItems[eolLF].Checked || !e.encItems[encUTF8BOM].Checked {
		t.Fatal("switching back should show the first file's format")
	}
}

// Choosing the format the buffer already has changes nothing, so it must not
// leave the file dirty.
func TestSetSameFormatKeepsTheBufferClean(t *testing.T) {
	e := newTestEditor(t)
	path := writeFile(t, "a.txt", "one\n")
	openFile(t, e, path)

	e.SetEOL(eolLF)
	e.SetEncoding(encUTF8)
	if e.TabDirty(e.active) {
		t.Fatal("choosing the current format should not dirty the buffer")
	}
}

// The format belongs to the buffer: switching tabs and back keeps it.
func TestFormatFollowsTheTab(t *testing.T) {
	e := newTestEditor(t)
	a := writeFile(t, "a.txt", "a\n")
	b := writeFile(t, "b.txt", "b\n")
	openFile(t, e, a)
	openFile(t, e, b)

	e.SetEOL(eolCRLF)
	e.SetEncoding(encUTF16BE)
	e.activate(0)
	if e.eolLabel() != eolLF || e.encodingName() != encUTF8 {
		t.Fatalf("tab a shows %s/%s, want LF/UTF-8", e.eolLabel(), e.encodingName())
	}
	e.activate(1)
	if e.eolLabel() != eolCRLF || e.encodingName() != encUTF16BE {
		t.Fatalf("tab b shows %s/%s, want CRLF/UTF-16 BE", e.eolLabel(), e.encodingName())
	}
}

// The palette flattens the format submenus like it does the language list.
func TestPaletteListsTheFormatChoices(t *testing.T) {
	e := newTestEditor(t)
	have := map[string]bool{}
	for _, r := range e.commandRows() {
		have[r.label] = true
	}
	for _, want := range []string{
		"Line Endings: LF (Unix)",
		"Line Endings: CRLF (Windows)",
		"Encoding: UTF-8 BOM",
		"Encoding: UTF-16 LE",
	} {
		if !have[want] {
			t.Errorf("the palette has no %q row", want)
		}
	}
}
