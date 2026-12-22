package editor

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// searchIn runs a search and collects the hits.
func searchIn(t *testing.T, o searchOpts) []searchHit {
	t.Helper()
	var hits []searchHit
	if _, _, err := searchDir(o, func(h searchHit) { hits = append(hits, h) }, nil, nil); err != nil {
		t.Fatalf("searchDir: %v", err)
	}
	return hits
}

// A search reports the file, the line number, the column and the line's text, and
// walks into subdirectories.
func TestSearchDirFindsLines(t *testing.T) {
	root := t.TempDir()
	writeAt(t, root, "a.txt", "one\ntwo\nthree\n")
	writeAt(t, root, "sub/b.txt", "alpha\nbeta two\ngamma\n")

	hits := searchIn(t, searchOpts{root: root, query: "two"})
	if len(hits) != 2 {
		t.Fatalf("hits = %d, want 2: %+v", len(hits), hits)
	}
	// WalkDir is lexical, so a.txt comes before sub/b.txt.
	if got := hits[0]; got.line != 2 || got.col != 1 || got.text != "two" {
		t.Fatalf("first hit = %+v, want line 2 col 1", got)
	}
	if got := hits[1]; got.line != 2 || got.col != 6 || got.text != "beta two" {
		t.Fatalf("second hit = %+v, want line 2 col 6", got)
	}
	if base := filepath.Base(hits[1].path); base != "b.txt" {
		t.Fatalf("the second hit is in %s", base)
	}
}

// The line number is counted once per file, not once per hit: a file with many
// matches still reports the right lines, in order.
func TestSearchDirCountsLinesAcrossHits(t *testing.T) {
	root := t.TempDir()
	writeAt(t, root, "many.txt", "x\nx\nx\nx\nx\n")
	hits := searchIn(t, searchOpts{root: root, query: "x"})
	if len(hits) != 5 {
		t.Fatalf("hits = %d, want 5", len(hits))
	}
	for i, h := range hits {
		if h.line != i+1 {
			t.Fatalf("hit %d reports line %d", i, h.line)
		}
	}
}

// Hidden files and directories are skipped, as they are in the file tree.
func TestSearchDirSkipsHidden(t *testing.T) {
	root := t.TempDir()
	writeAt(t, root, "seen.txt", "needle\n")
	writeAt(t, root, ".hidden.txt", "needle\n")
	writeAt(t, root, ".git/config", "needle\n")

	hits := searchIn(t, searchOpts{root: root, query: "needle"})
	if len(hits) != 1 || filepath.Base(hits[0].path) != "seen.txt" {
		t.Fatalf("hits = %+v, want only seen.txt", hits)
	}
}

// A binary file is not text and is not searched; neither is one too big to read.
func TestSearchDirSkipsBinaryAndHuge(t *testing.T) {
	root := t.TempDir()
	writeAt(t, root, "text.txt", "needle\n")
	if err := os.WriteFile(filepath.Join(root, "bin.dat"), []byte("needle\x00\x01\x02"), 0o644); err != nil {
		t.Fatal(err)
	}
	huge := strings.Repeat("needle\n", (searchMaxFileBytes/7)+2)
	if err := os.WriteFile(filepath.Join(root, "huge.txt"), []byte(huge), 0o644); err != nil {
		t.Fatal(err)
	}

	hits := searchIn(t, searchOpts{root: root, query: "needle"})
	if len(hits) != 1 || filepath.Base(hits[0].path) != "text.txt" {
		t.Fatalf("hits = %d, want only the text file", len(hits))
	}
}

// The query language is the find bar's: a regular expression, and case only when
// asked for.
func TestSearchDirRegexAndCase(t *testing.T) {
	root := t.TempDir()
	writeAt(t, root, "a.txt", "Alpha\nbeta\n")

	if got := searchIn(t, searchOpts{root: root, query: "alpha"}); len(got) != 1 {
		t.Fatalf("a case-blind search found %d hits, want 1", len(got))
	}
	if got := searchIn(t, searchOpts{root: root, query: "alpha", matchCase: true}); len(got) != 0 {
		t.Fatalf("a case-sensitive search found %d hits, want 0", len(got))
	}
	got := searchIn(t, searchOpts{root: root, query: `^b\w+$`, regex: true})
	if len(got) != 1 || got[0].text != "beta" {
		t.Fatalf("regex hits = %+v, want beta", got)
	}
	if _, _, err := searchDir(searchOpts{root: root, query: "(", regex: true}, func(searchHit) {}, nil, nil); err == nil {
		t.Fatal("a broken expression compiled")
	}
}

// The list stops at the cap rather than carrying a file's worth of matches, and that
// is not an error.
func TestSearchDirStopsAtTheCap(t *testing.T) {
	root := t.TempDir()
	writeAt(t, root, "a.txt", strings.Repeat("hit\n", searchMaxHits+50))

	var n int
	files, hits, err := searchDir(searchOpts{root: root, query: "hit"}, func(searchHit) { n++ }, nil, nil)
	if err != nil {
		t.Fatalf("searchDir: %v", err)
	}
	if hits != searchMaxHits || n != searchMaxHits || files != 1 {
		t.Fatalf("files/hits/emitted = %d/%d/%d, want 1/%d/%d", files, hits, n, searchMaxHits, searchMaxHits)
	}
}

// A cancelled search stops and says so, so the caller can drop what it has.
func TestSearchDirCancels(t *testing.T) {
	root := t.TempDir()
	for i := range 20 {
		writeAt(t, root, filepath.Join("d", string(rune('a'+i))+".txt"), "needle\n")
	}
	stop := false
	_, _, err := searchDir(searchOpts{root: root, query: "needle"}, func(searchHit) { stop = true }, nil, func() bool { return stop })
	if err != errSearchCancelled {
		t.Fatalf("err = %v, want errSearchCancelled", err)
	}
}

// A match on a very long line is cut for the list, and the cut does not split a
// rune.
func TestSearchHitLineIsShortened(t *testing.T) {
	long := "é" + strings.Repeat("a", searchLineMax*2)
	root := t.TempDir()
	writeAt(t, root, "long.txt", long+"\n")
	hits := searchIn(t, searchOpts{root: root, query: "é"})
	if len(hits) != 1 {
		t.Fatalf("hits = %d", len(hits))
	}
	text := hits[0].text
	if len(text) > searchLineMax+len("…") {
		t.Fatalf("line kept %d bytes", len(text))
	}
	if !strings.HasSuffix(text, "…") {
		t.Fatal("a shortened line should say so")
	}
	if !utf8Valid(text) {
		t.Fatal("the cut split a rune")
	}
}

// writeAt writes a file under root, creating the directories it needs.
func writeAt(t *testing.T, root, name, body string) string {
	t.Helper()
	path := filepath.Join(root, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

// utf8Valid reports whether s is valid UTF-8, without pulling a test-only import
// into the helper's callers.
func utf8Valid(s string) bool {
	for _, r := range s {
		if r == '\uFFFD' {
			return false
		}
	}
	return true
}
