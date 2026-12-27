package editor

import (
	"os"
	"path/filepath"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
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

// The tree is one folder: subdirectories first, then files, each sorted by name
// ignoring case, and the header names the folder.
func TestFilesTreeShowsTheFolder(t *testing.T) {
	e := newTestEditor(t)
	dir := t.TempDir()
	writeFiles(t, dir, "keep.txt", "Build.txt", "sub/inner.txt")

	e.SetFilesRoot(dir)
	if got := e.FilesRoot(); got != dir {
		t.Fatalf("root = %q, want %q", got, dir)
	}
	if got, want := filesChildLabels(e, ""), []string{"sub", "Build.txt", "keep.txt"}; !sameStrings(got, want) {
		t.Fatalf("listing = %v, want %v", got, want)
	}
	if got, want := filesChildLabels(e, filesDirNode+filepath.Join(dir, "sub")), []string{"inner.txt"}; !sameStrings(got, want) {
		t.Fatalf("listing of sub = %v, want %v", got, want)
	}
	if !e.filesBranch("") || !e.filesBranch(filesDirNode+filepath.Join(dir, "sub")) {
		t.Fatal("the root and its folders should be branches")
	}
	if e.filesBranch(filesFileNode + filepath.Join(dir, "keep.txt")) {
		t.Fatal("a file should not be a branch")
	}
	if got, want := e.filesTitle.Text, filepath.Base(dir); got != want {
		t.Fatalf("header = %q, want %q", got, want)
	}
}

// Hidden names are left out, and a link that points at a folder is skipped so the
// tree cannot be walked in circles.
func TestFilesTreeSkipsHiddenNames(t *testing.T) {
	e := newTestEditor(t)
	dir := t.TempDir()
	writeFiles(t, dir, "keep.txt", ".hidden", ".git/config")
	if err := os.Symlink(dir, filepath.Join(dir, "loop")); err != nil {
		t.Logf("no symlinks here: %v", err)
	}

	e.SetFilesRoot(dir)
	got := filesChildLabels(e, "")
	want := []string{"keep.txt"}
	if len(got) > 0 && got[0] == "loop" {
		t.Fatalf("a link to a folder was listed: %v", got)
	}
	if !sameStrings(got, want) {
		t.Fatalf("listing = %v, want %v", got, want)
	}
}

// A folder is read once: walking in and out of it again does not touch the disk. The
// header's button is what re-reads.
func TestFilesTreeRemembersListings(t *testing.T) {
	e := newTestEditor(t)
	dir := t.TempDir()
	writeFiles(t, dir, "a.txt")

	e.SetFilesRoot(dir)
	if ids := e.filesChildren(""); len(ids) != 1 {
		t.Fatalf("listing = %v", ids)
	}
	writeFiles(t, dir, "later.txt") // added behind the tree's back
	if ids := e.filesChildren(""); len(ids) != 1 {
		t.Fatalf("a second walk re-read the folder: %v", ids)
	}
	e.reloadFiles()
	if ids := e.filesChildren(""); len(ids) != 2 {
		t.Fatalf("listing after a reload = %v, want the new file too", ids)
	}
}

// Clicking a folder opens it and clicking it again closes it: the row is the target,
// not just the little arrow beside it. Clicking a file opens it, and clicking the
// same file again after its tab is gone opens it again.
func TestFilesTreeClicks(t *testing.T) {
	e := newTestEditor(t)
	dir := t.TempDir()
	writeFiles(t, dir, "one.txt", "sub/inner.txt")
	e.SetFilesRoot(dir)

	sub := filesDirNode + filepath.Join(dir, "sub")
	e.filesTree.Select(sub)
	if !e.filesTree.IsBranchOpen(sub) {
		t.Fatal("clicking a folder did not open it")
	}
	e.filesTree.Select(sub)
	if e.filesTree.IsBranchOpen(sub) {
		t.Fatal("clicking an open folder did not close it")
	}

	one := filesFileNode + filepath.Join(dir, "one.txt")
	e.filesTree.Select(one)
	if got := bufferText(e); got != "one.txt\n" {
		t.Fatalf("buffer = %q after clicking one.txt, want its text", got)
	}
	e.CloseTab()
	if e.TabCount() != 1 || e.tabs[0].path != "" {
		t.Fatalf("the tab did not close: %d buffers", e.TabCount())
	}
	e.filesTree.Select(one) // the same row, a second time
	if got := bufferText(e); got != "one.txt\n" {
		t.Fatalf("buffer = %q after clicking one.txt again, want its text", got)
	}
	if f := e.win.Canvas().Focused(); f != e.code {
		t.Fatalf("focused = %T after a click in the tree, want the text", f)
	}
}

// The folder being shown is remembered, and comes back on the next launch.
func TestFilesRootIsRemembered(t *testing.T) {
	e := newTestEditor(t)
	dir := t.TempDir()
	e.SetFilesRoot(dir)

	w := test.NewWindow(nil)
	second := New(e.app, w)
	second.BuildUI()
	if got := second.FilesRoot(); got != dir {
		t.Fatalf("root after a restart = %q, want %q", got, dir)
	}
}

// The sidebar starts hidden, and the choice is remembered. Showing it takes width
// from the text and hiding it gives the width back.
func TestFilesSidebarToggles(t *testing.T) {
	e := newTestEditor(t)
	if e.FilesVisible() {
		t.Fatal("the sidebar should start hidden")
	}
	e.win.Resize(fyne.NewSize(900, 650))
	e.win.Content().Resize(fyne.NewSize(900, 650))
	widthHidden := float64(e.code.Size().Width)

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
	if shown := float64(e.code.Size().Width); shown >= widthHidden {
		t.Fatalf("the text is %v wide beside the sidebar, was %v", shown, widthHidden)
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

	w := test.NewWindow(nil)
	second := New(e.app, w)
	second.BuildUI()
	if !second.FilesVisible() {
		t.Fatal("the sidebar was not restored")
	}
}

// With no folder chosen the panel says so instead of guessing at one: the tree is
// hidden, the notice with its button is up, and nothing is listed.
func TestFilesSidebarWithNoFolder(t *testing.T) {
	e := newTestEditor(t)
	if got := e.FilesRoot(); got != "" {
		t.Fatalf("a fresh editor chose the folder %q on its own", got)
	}
	e.SetFiles(true)
	if got := len(e.filesChildren("")); got != 0 {
		t.Fatalf("%d entries with no folder chosen", got)
	}
	if !e.filesEmpty.Visible() {
		t.Fatal("the open-a-folder notice is not showing")
	}
	if e.filesTree.Visible() {
		t.Fatal("the tree is showing with no folder chosen")
	}
	if got := e.filesTitle.Text; got != "Files" {
		t.Fatalf("header = %q with no folder chosen", got)
	}
}

// OpenFolder is what `gaze dir/` asks for: the folder in the sidebar, no buffer read.
func TestOpenFolderShowsTheSidebar(t *testing.T) {
	e := newTestEditor(t)
	dir := t.TempDir()
	writeFiles(t, dir, "one.txt")

	e.OpenFolder(dir)
	if !e.FilesVisible() {
		t.Fatal("the sidebar did not open")
	}
	if got := e.FilesRoot(); got != dir {
		t.Fatalf("root = %q, want %q", got, dir)
	}
	if e.TabCount() != 1 || e.tabs[0].path != "" || bufferText(e) != "" {
		t.Fatalf("a buffer was opened: %d tabs, first %q", e.TabCount(), e.tabs[0].path)
	}
	if e.filesEmpty.Visible() || !e.filesTree.Visible() {
		t.Fatal("the tree is not showing its folder")
	}
}

// The sidebar's edge is dragged to resize it, within reason, and the width is
// remembered.
func TestFilesPanelResizes(t *testing.T) {
	e := newTestEditor(t)
	e.win.Resize(fyne.NewSize(900, 650))
	e.win.Content().Resize(fyne.NewSize(900, 650))
	e.SetFiles(true)
	start := e.filesPanel.width
	codeWidth := e.code.Size().Width

	e.filesPanel.grip.Dragged(dragBy(60))
	if got := e.filesPanel.width; got != start+60 {
		t.Fatalf("width = %v after dragging 60px, want %v", got, start+60)
	}
	if got := e.code.Size().Width; got >= codeWidth {
		t.Fatalf("the text is %v wide after the sidebar grew from %v, want less", got, codeWidth)
	}
	if got := e.filesPanel.MinSize().Width; got != start+60 {
		t.Fatalf("the panel asks the layout for %v, want %v", got, start+60)
	}
	if got := float32(e.app.Preferences().Float(prefFilesWidth)); got != start+60 {
		t.Fatalf("the width was not remembered: %v", got)
	}

	// Dragged far enough the other way it stops at the minimum rather than vanishing.
	e.filesPanel.grip.Dragged(dragBy(-2000))
	if got := e.filesPanel.width; got != filesMinWidth {
		t.Fatalf("width = %v after dragging far left, want the minimum %v", got, filesMinWidth)
	}
	e.filesPanel.grip.Dragged(dragBy(5000))
	if got := e.filesPanel.width; got != filesMaxWidth {
		t.Fatalf("width = %v after dragging far right, want the maximum %v", got, filesMaxWidth)
	}
}

// The grip is the resize handle: the pointer over it is the horizontal-resize cursor.
func TestFilesGripCursor(t *testing.T) {
	e := newTestEditor(t)
	e.SetFiles(true)
	if got := e.filesPanel.grip.Cursor(); got != desktop.HResizeCursor {
		t.Fatalf("cursor over the edge = %v, want a resize cursor", got)
	}
}

// dragBy builds the drag event a pointer moving dx pixels sideways sends.
func dragBy(dx float32) *fyne.DragEvent {
	ev := &fyne.DragEvent{}
	ev.Dragged = fyne.NewDelta(dx, 0)
	return ev
}

// The grip draws a hairline down the panel's edge and lights up in the accent
// colour while the pointer is over it, so it reads as something to drag.
func TestFilesGripIsVisibleAndHighlights(t *testing.T) {
	e := newTestEditor(t)
	e.win.Resize(fyne.NewSize(900, 650))
	e.win.Content().Resize(fyne.NewSize(900, 650))
	e.SetFiles(true)

	g := e.filesPanel.grip
	r := test.WidgetRenderer(g).(*filesGripRenderer)
	r.Layout(fyne.NewSize(filesGripWidth, 500))
	if r.line.Size().Height != 500 || r.line.Size().Width != 1 {
		t.Fatalf("hairline %v, want 1x500", r.line.Size())
	}
	r.Refresh()
	rest := r.line.FillColor
	g.MouseIn(nil)
	if r.line.FillColor == rest {
		t.Fatal("the hairline did not change colour on hover")
	}
	g.MouseOut()
	if r.line.FillColor != rest {
		t.Fatal("the hairline stayed highlighted after the pointer left")
	}
}
