package editor

import (
	"os"
	"path/filepath"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
)

// filesChildLabels is the label of every child of uid, in tree order.
func filesChildLabels(e *Editor, uid string) []string {
	ids := e.filesChildren(uid)
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		out = append(out, e.filesLabel(id))
	}
	return out
}

func sameStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// writeFiles creates files under dir and returns dir.
func writeFiles(t *testing.T, dir string, names ...string) {
	t.Helper()
	for _, n := range names {
		path := filepath.Join(dir, n)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(n+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// The tree's first section is the buffers that are open, named as the tabs name
// them and marked when one has unsaved changes.
func TestFilesTreeListsOpenBuffers(t *testing.T) {
	e := newTestEditor(t)
	dir := t.TempDir()
	writeFiles(t, dir, "one.txt", "two.txt")
	e.OpenPath(filepath.Join(dir, "one.txt"))
	e.OpenPath(filepath.Join(dir, "two.txt"))

	if got, want := filesChildLabels(e, filesOpenNode), []string{"one.txt", "two.txt"}; !sameStrings(got, want) {
		t.Fatalf("open files = %v, want %v", got, want)
	}
	if e.TabCount() != 2 {
		t.Fatalf("%d buffers after opening two files", e.TabCount())
	}
	test.Type(e.code, "x")
	if got, want := filesChildLabels(e, filesOpenNode), []string{"one.txt", "two.txt *"}; !sameStrings(got, want) {
		t.Fatalf("open files = %v, want %v after editing the second", got, want)
	}
}

// The Recent section holds the directory of each recent file once, and opening one
// lists what the directory holds.
func TestFilesTreeGroupsRecentByDirectory(t *testing.T) {
	e := newTestEditor(t)
	first, second := t.TempDir(), t.TempDir()
	writeFiles(t, first, "a.txt", "b.txt", "sub/c.txt")
	writeFiles(t, second, "d.txt")

	e.addRecent(filepath.Join(first, "a.txt"))
	e.addRecent(filepath.Join(first, "b.txt"))
	e.addRecent(filepath.Join(second, "d.txt"))

	if got, want := filesChildLabels(e, filesRecentNode), []string{second, first}; !sameStrings(got, want) {
		t.Fatalf("recent folders = %v, want %v", got, want)
	}
	// Subdirectories come before files, each sorted by name ignoring case.
	if got, want := filesChildLabels(e, filesGroupNode+first), []string{"sub", "a.txt", "b.txt"}; !sameStrings(got, want) {
		t.Fatalf("listing of %s = %v, want %v", first, got, want)
	}
	if got, want := filesChildLabels(e, filesDirNode+filepath.Join(first, "sub")), []string{"c.txt"}; !sameStrings(got, want) {
		t.Fatalf("listing of sub = %v, want %v", got, want)
	}
	if !e.filesBranch(filesGroupNode + first) {
		t.Fatal("a recent folder should be a branch")
	}
	if e.filesBranch(filesFileNode + filepath.Join(first, "a.txt")) {
		t.Fatal("a file should not be a branch")
	}
}

// Hidden names are left out of a listing, and a name that cannot be read does not
// take the rest of the folder with it.
func TestFilesTreeSkipsHiddenNames(t *testing.T) {
	e := newTestEditor(t)
	dir := t.TempDir()
	writeFiles(t, dir, "keep.txt", ".hidden", ".git/config", "Build.txt")
	if err := os.Symlink(dir, filepath.Join(dir, "loop")); err != nil {
		t.Logf("no symlinks here: %v", err)
	}

	got := filesChildLabels(e, filesGroupNode+dir)
	want := []string{"Build.txt", "keep.txt"}
	if len(got) > 0 && got[0] == "loop" {
		want = append([]string{"loop"}, want...)
	}
	if !sameStrings(got, want) {
		t.Fatalf("listing = %v, want %v", got, want)
	}
	if _, ok := e.dirCache[dir]; !ok {
		t.Fatal("the directory was not remembered")
	}
}

// A directory listing is read once: opening and closing a folder again does not
// touch the disk.
func TestFilesTreeRemembersListings(t *testing.T) {
	e := newTestEditor(t)
	dir := t.TempDir()
	writeFiles(t, dir, "a.txt")
	if ids := e.filesChildren(filesGroupNode + dir); len(ids) != 1 {
		t.Fatalf("listing = %v", ids)
	}
	writeFiles(t, dir, "later.txt") // added behind the tree's back
	if ids := e.filesChildren(filesGroupNode + dir); len(ids) != 1 {
		t.Fatalf("a second walk re-read the folder: %v", ids)
	}
	e.reloadFiles()
	if ids := e.filesChildren(filesGroupNode + dir); len(ids) != 2 {
		t.Fatalf("listing after a reload = %v, want the new file too", ids)
	}
}

// Choosing a file opens it in a buffer, and choosing an open buffer shows its tab.
func TestFilesTreeSelectionOpensAndSwitches(t *testing.T) {
	e := newTestEditor(t)
	dir := t.TempDir()
	writeFiles(t, dir, "one.txt", "two.txt")
	one, two := filepath.Join(dir, "one.txt"), filepath.Join(dir, "two.txt")

	e.filesSelected(filesFileNode + one)
	if got := bufferText(e); got != "one.txt\n" {
		t.Fatalf("buffer = %q after choosing one.txt", got)
	}
	e.filesSelected(filesFileNode + two)
	if got := bufferText(e); got != "two.txt\n" {
		t.Fatalf("buffer = %q after choosing two.txt", got)
	}
	if e.TabCount() != 2 {
		t.Fatalf("%d buffers, want 2", e.TabCount())
	}
	e.filesSelected(filesTabNode + "0")
	if got := bufferText(e); got != "one.txt\n" {
		t.Fatalf("buffer = %q after choosing the first tab", got)
	}
	if f := e.win.Canvas().Focused(); f != e.code {
		t.Fatalf("focused = %T after choosing from the tree, want the text", f)
	}
}

// The sidebar starts hidden, and the choice is remembered.
func TestFilesSidebarToggles(t *testing.T) {
	e := newTestEditor(t)
	if e.FilesVisible() {
		t.Fatal("the sidebar should start hidden")
	}
	widthHidden := 0.0
	e.win.Resize(fyne.NewSize(900, 650))
	e.win.Content().Resize(fyne.NewSize(900, 650))
	widthHidden = float64(e.code.Size().Width)

	e.SetFiles(true)
	if !e.FilesVisible() {
		t.Fatal("the sidebar was not shown")
	}
	if !e.app.Preferences().Bool(prefFiles) {
		t.Fatal("showing the sidebar was not remembered")
	}
	if e.filesItem != nil && !e.filesItem.Checked {
		t.Fatal("the View entry did not follow")
	}
	shown := float64(e.code.Size().Width)
	if shown >= widthHidden {
		t.Fatalf("the text is %v wide beside a %v-wide sidebar, was %v", shown, filesPanelWidth, widthHidden)
	}

	e.ToggleFiles()
	if e.FilesVisible() {
		t.Fatal("the sidebar was not hidden again")
	}
	if e.app.Preferences().Bool(prefFiles) {
		t.Fatal("hiding the sidebar was not remembered")
	}
	if got := float64(e.code.Size().Width); got != widthHidden {
		t.Fatalf("the text is %v wide after hiding the sidebar, want %v", got, widthHidden)
	}
	if f := e.win.Canvas().Focused(); f != e.code {
		t.Fatalf("focused = %T after toggling the sidebar, want the text", f)
	}
}

// A window that was left with the sidebar open opens with it again.
func TestFilesSidebarRestoresShown(t *testing.T) {
	e := newTestEditor(t)
	e.SetFiles(true)

	// A second editor over the same app is what a restart looks like.
	w := test.NewWindow(nil)
	second := New(e.app, w)
	second.BuildUI()
	if !second.FilesVisible() {
		t.Fatal("the sidebar was not restored")
	}
}
