package editor

import (
	"os"
	"path/filepath"
	"sort"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// The files sidebar is a tree of one directory: the folder the user opened, listing
// what it holds, with any folder in it expandable in turn. It is a way into the
// filesystem, not a second list of the buffers - those are the tab bar's job. It is
// hidden until it is asked for: the window's text is what it is for.

const (
	// prefFiles remembers whether the tree is shown, and prefFilesRoot the folder it
	// shows.
	prefFiles     = "showFiles"
	prefFilesRoot = "filesRoot"
	// filesPanelWidth is the width the tree asks the layout for. It is fixed so the
	// text does not shift sideways as the names in the tree change length.
	filesPanelWidth = 200
	// filesPanelMinHeight keeps the tree's share of a small window sensible.
	filesPanelMinHeight = 120
	// filesMaxEntries caps what one directory contributes: a folder with a hundred
	// thousand files should not build a hundred thousand rows.
	filesMaxEntries = 500
)

// Tree node ids. The root is "", which lists the folder being shown; a node id
// carries the path it stands for, so the tree needs no lookup table of its own.
const (
	filesDirNode  = "dir:"  // a directory, opened and closed when it is clicked
	filesFileNode = "file:" // a file, opened when it is clicked
)

// filesEntry is one name in a directory listing.
type filesEntry struct {
	name string
	dir  bool
}

// filesPanel is the sidebar itself: a widget that fixes its own width, so the text
// beside it keeps a stable share of the window whatever the names in the tree are. Its
// right-hand edge carries a one-pixel rule, because Fyne's separator only draws
// horizontally and the sidebar needs an edge the text does not share.
type filesPanel struct {
	widget.BaseWidget

	inner fyne.CanvasObject
}

func newFilesPanel(inner fyne.CanvasObject) *filesPanel {
	p := &filesPanel{inner: inner}
	p.ExtendBaseWidget(p)
	return p
}

func (p *filesPanel) CreateRenderer() fyne.WidgetRenderer {
	rule := canvas.NewRectangle(theme.Color(theme.ColorNameSeparator))
	return &filesPanelRenderer{
		panel:   p,
		rule:    rule,
		objects: []fyne.CanvasObject{p.inner, rule},
	}
}

type filesPanelRenderer struct {
	panel   *filesPanel
	rule    *canvas.Rectangle
	objects []fyne.CanvasObject
}

func (r *filesPanelRenderer) Layout(size fyne.Size) {
	r.panel.inner.Resize(fyne.NewSize(size.Width-1, size.Height))
	r.rule.Move(fyne.NewPos(size.Width-1, 0))
	r.rule.Resize(fyne.NewSize(1, size.Height))
}

func (r *filesPanelRenderer) MinSize() fyne.Size {
	return fyne.NewSize(filesPanelWidth, filesPanelMinHeight)
}

func (r *filesPanelRenderer) Refresh() {
	r.rule.FillColor = theme.Color(theme.ColorNameSeparator)
	r.rule.Refresh()
}

func (r *filesPanelRenderer) Objects() []fyne.CanvasObject { return r.objects }

func (r *filesPanelRenderer) Destroy() {}

// MinSize is the fixed width the layout gives the sidebar.
func (p *filesPanel) MinSize() fyne.Size {
	return fyne.NewSize(filesPanelWidth, filesPanelMinHeight)
}

// buildFiles creates the sidebar: the tree, its header and the backdrop. It is
// called from buildLayout, after the menus that name it.
func (e *Editor) buildFiles() {
	e.dirCache = map[string][]filesEntry{}
	e.filesTree = widget.NewTree(e.filesChildren, e.filesBranch, e.filesCreate, e.filesUpdate)
	e.filesTree.OnSelected = e.filesSelected
	e.filesTree.HideSeparators = true

	reload := newTipButton("", theme.ViewRefreshIcon(), "Read the folder again", e.reloadFiles)
	pick := newTipButton("", theme.FolderOpenIcon(), "Show another folder", e.chooseFilesRoot)
	reload.Importance, pick.Importance = widget.LowImportance, widget.LowImportance
	e.bindTips(reload, pick)

	e.filesTitle = widget.NewLabel("")
	e.filesTitle.TextStyle = fyne.TextStyle{Monospace: true}
	e.filesTitle.Truncation = fyne.TextTruncateEllipsis
	head := container.NewBorder(nil, nil,
		container.NewPadded(e.filesTitle), container.NewHBox(pick, reload))

	e.filesBG = canvas.NewRectangle(theme.Color(theme.ColorNameInputBackground))
	body := container.NewBorder(head, nil, nil, nil, e.filesTree)
	e.filesPanel = newFilesPanel(container.NewStack(e.filesBG, body))
	e.setFilesRoot(e.filesRootDir(), false)
	if !e.app.Preferences().BoolWithFallback(prefFiles, false) {
		e.filesPanel.Hide()
	}
}

// filesRootDir is the folder the tree starts in: the one last shown, else the
// directory of the file being edited, else the working directory.
func (e *Editor) filesRootDir() string {
	if dir := e.app.Preferences().String(prefFilesRoot); dir != "" {
		if st, err := os.Stat(dir); err == nil && st.IsDir() {
			return dir
		}
	}
	if e.currentFile != "" {
		return filepath.Dir(e.currentFile)
	}
	if home, err := os.UserHomeDir(); err == nil {
		return home
	}
	if wd, err := os.Getwd(); err == nil {
		return wd
	}
	return string(filepath.Separator)
}

// FilesRoot reports the folder the tree shows.
func (e *Editor) FilesRoot() string { return e.filesRoot }

// SetFilesRoot shows dir in the tree and remembers it.
func (e *Editor) SetFilesRoot(dir string) { e.setFilesRoot(dir, true) }

// setFilesRoot changes the folder the tree shows. With remember set the choice is
// persisted, and the branches that were open belong to the old folder, so they go.
func (e *Editor) setFilesRoot(dir string, remember bool) {
	if dir == "" {
		return
	}
	if abs, err := filepath.Abs(dir); err == nil {
		dir = abs
	}
	e.filesRoot = dir
	e.dirCache = map[string][]filesEntry{}
	if remember {
		e.app.Preferences().SetString(prefFilesRoot, dir)
		if e.filesTree != nil {
			e.filesTree.CloseAllBranches()
			e.filesTree.Refresh()
		}
		e.setStatus("folder: " + homePath(dir))
	}
	e.updateFilesTitle()
}

// chooseFilesRoot asks for a folder and shows it.
func (e *Editor) chooseFilesRoot() {
	d := dialog.NewFolderOpen(func(uri fyne.ListableURI, err error) {
		if err != nil || uri == nil {
			return
		}
		e.SetFilesRoot(uri.Path())
		e.filesPanel.Show()
		e.SetFiles(true)
		e.refreshFiles()
	}, e.win)
	d.Show()
}

// updateFilesTitle names the folder in the header by its own name, which is what fits
// in a narrow bar and what the user calls it; a bare root keeps its slash.
func (e *Editor) updateFilesTitle() {
	if e.filesTitle == nil {
		return
	}
	name := filepath.Base(e.filesRoot)
	if name == "" || name == string(filepath.Separator) || name == "." {
		name = e.filesRoot
	}
	e.filesTitle.SetText(shorten(name, 22))
}

// syncFilesButton shows on the toolbar whether the files sidebar is on.
func (e *Editor) syncFilesButton() {
	if e.filesBtn == nil {
		return
	}
	if e.FilesVisible() {
		e.filesBtn.Importance = widget.MediumImportance
	} else {
		e.filesBtn.Importance = widget.LowImportance
	}
	e.filesBtn.Refresh()
}

// FilesVisible reports whether the sidebar is on screen.
func (e *Editor) FilesVisible() bool {
	return e.filesPanel != nil && e.filesPanel.Visible()
}

// ToggleFiles shows or hides the files sidebar and remembers the choice.
func (e *Editor) ToggleFiles() { e.SetFiles(!e.FilesVisible()) }

// SetFiles shows or hides the files sidebar.
func (e *Editor) SetFiles(show bool) {
	e.app.Preferences().SetBool(prefFiles, show)
	if e.filesItem != nil {
		e.filesItem.Checked = show
		if menu := e.win.MainMenu(); menu != nil {
			menu.Refresh()
		}
	}
	if e.filesPanel == nil {
		return
	}
	if show {
		e.filesPanel.Show()
		e.refreshFiles() // it may have gone stale while it was hidden
	} else {
		e.filesPanel.Hide()
	}
	e.syncFilesButton()
	if e.mainPane != nil {
		e.mainPane.Refresh() // the text takes back the width, or gives it up
	}
	e.takeFocus()
}

// refreshFiles redraws the tree. Directory listings are kept; the header's button
// re-reads them.
func (e *Editor) refreshFiles() {
	if e.filesTree != nil {
		e.filesTree.Refresh()
	}
}

// reloadFiles forgets every directory listing and reads them again, for a folder
// that changed on disk while Gaze was looking at it.
func (e *Editor) reloadFiles() {
	e.dirCache = map[string][]filesEntry{}
	e.refreshFiles()
	e.setStatus("files reloaded")
}

// --- the tree's data ---------------------------------------------------------

// filesChildren returns the child node ids of uid: the entries of the folder being
// shown for the root, the entries of a folder for a folder node.
func (e *Editor) filesChildren(uid string) []string {
	switch {
	case uid == "":
		return e.dirChildren(e.filesRoot)
	case strings.HasPrefix(uid, filesDirNode):
		return e.dirChildren(strings.TrimPrefix(uid, filesDirNode))
	}
	return nil
}

// filesBranch reports whether a node can be opened.
func (e *Editor) filesBranch(uid string) bool {
	return uid == "" || strings.HasPrefix(uid, filesDirNode)
}

// filesCreate builds a row: a monospaced label, so names line up.
func (e *Editor) filesCreate(bool) fyne.CanvasObject {
	l := widget.NewLabel("")
	l.TextStyle = fyne.TextStyle{Monospace: true}
	l.Truncation = fyne.TextTruncateEllipsis
	return l
}

// filesUpdate fills a row in.
func (e *Editor) filesUpdate(uid string, _ bool, obj fyne.CanvasObject) {
	if l, ok := obj.(*widget.Label); ok {
		l.SetText(e.filesLabel(uid))
	}
}

// filesLabel is what a node is called.
func (e *Editor) filesLabel(uid string) string {
	switch {
	case strings.HasPrefix(uid, filesDirNode):
		return filepath.Base(strings.TrimPrefix(uid, filesDirNode))
	case strings.HasPrefix(uid, filesFileNode):
		return filepath.Base(strings.TrimPrefix(uid, filesFileNode))
	}
	return ""
}

// filesSelected acts on what was clicked: a folder opens or closes, a file opens in a
// buffer. Fyne only toggles a branch from its little arrow, so clicking the row does
// it here as well. The node is unselected afterwards, because Fyne does not report a
// second click on a row that is already selected - and opening the same file twice,
// or closing and reopening a folder, has to work.
func (e *Editor) filesSelected(uid string) {
	defer e.takeFocus()
	defer e.filesTree.Unselect(uid)
	if e.filesBranch(uid) {
		e.filesTree.ToggleBranch(uid)
		return
	}
	if path := strings.TrimPrefix(uid, filesFileNode); path != "" {
		e.OpenPath(path)
	}
}

// dirChildren lists a directory: its subdirectories first, then its files.
func (e *Editor) dirChildren(dir string) []string {
	entries := e.dirEntries(dir)
	out := make([]string, 0, len(entries))
	for _, f := range entries {
		path := filepath.Join(dir, f.name)
		if f.dir {
			out = append(out, filesDirNode+path)
		} else {
			out = append(out, filesFileNode+path)
		}
	}
	return out
}

// dirEntries reads a directory once and remembers it, so walking the tree back and
// forth does not read the same folder again. Hidden names are left out; a link that
// points at a directory is left out too, so the tree cannot be walked in circles.
func (e *Editor) dirEntries(dir string) []filesEntry {
	if entries, ok := e.dirCache[dir]; ok {
		return entries
	}
	dirs, files := []filesEntry{}, []filesEntry{}
	if entries, err := os.ReadDir(dir); err == nil {
		for _, de := range entries {
			name := de.Name()
			if strings.HasPrefix(name, ".") {
				continue
			}
			if de.IsDir() {
				dirs = append(dirs, filesEntry{name: name, dir: true})
				continue
			}
			if de.Type()&os.ModeSymlink != 0 {
				info, err := os.Stat(filepath.Join(dir, name))
				if err != nil || info.IsDir() {
					continue
				}
			}
			files = append(files, filesEntry{name: name})
		}
	}
	sortEntries(dirs)
	sortEntries(files)
	out := append(dirs, files...)
	if len(out) > filesMaxEntries {
		out = out[:filesMaxEntries]
	}
	if e.dirCache == nil {
		e.dirCache = map[string][]filesEntry{}
	}
	e.dirCache[dir] = out
	return out
}

// sortEntries orders a listing by name, ignoring case unless that is a tie.
func sortEntries(entries []filesEntry) {
	sort.SliceStable(entries, func(i, j int) bool {
		a, b := entries[i].name, entries[j].name
		if strings.EqualFold(a, b) {
			return a < b
		}
		return strings.ToLower(a) < strings.ToLower(b)
	})
}

// homePath writes a path the way a person reads it: the home directory becomes ~.
func homePath(p string) string {
	if home, err := os.UserHomeDir(); err == nil && home != "" && strings.HasPrefix(p, home) {
		return "~" + strings.TrimPrefix(p, home)
	}
	return p
}
