package editor

import (
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// The files sidebar is a tree of the buffers that are open and the directories the
// recent files live in. Any directory in it can be opened to list what it holds, so
// the recent entries are a way in rather than a fixed list of ten. It is hidden
// until it is asked for: the window's text is what it is for.

const (
	// prefFiles remembers whether the tree is shown.
	prefFiles = "showFiles"
	// filesPanelWidth is the width the tree asks the layout for. It is fixed so the
	// text does not shift sideways as the names in the tree change length.
	filesPanelWidth = 236
	// filesPanelMinHeight keeps the tree's share of a small window sensible.
	filesPanelMinHeight = 120
	// filesMaxEntries caps what one directory contributes: a folder with a hundred
	// thousand files should not build a hundred thousand rows.
	filesMaxEntries = 500
)

// Tree node ids. The root is "", which holds the two sections. A node id carries
// the path it stands for, so the tree needs no lookup table of its own.
const (
	filesOpenNode   = "open"   // the buffers that are open
	filesRecentNode = "recent" // the directories the recent files live in
	filesGroupNode  = "group:" // a directory of the recent list, shown by its path
	filesDirNode    = "dir:"   // a directory inside the tree, shown by its name
	filesTabNode    = "tab:"   // an open buffer
	filesFileNode   = "file:"  // a file, opened when it is chosen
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

	reload := newTipButton("", theme.ViewRefreshIcon(), "Read the folders again", e.reloadFiles)
	reload.Importance = widget.LowImportance
	e.bindTips(reload)
	title := widget.NewLabelWithStyle("FILES", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	head := container.NewBorder(nil, nil, container.NewPadded(title), reload)

	e.filesBG = canvas.NewRectangle(theme.Color(theme.ColorNameInputBackground))
	body := container.NewBorder(head, nil, nil, nil, e.filesTree)
	e.filesPanel = newFilesPanel(container.NewStack(e.filesBG, body))
	if !e.app.Preferences().BoolWithFallback(prefFiles, false) {
		e.filesPanel.Hide()
	}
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

// refreshFiles redraws the tree after the set of buffers or the recent list
// changed. Directory listings are kept; the header's button re-reads them.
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

// filesChildren returns the child node ids of uid, reading a directory when uid
// stands for one.
func (e *Editor) filesChildren(uid string) []string {
	switch {
	case uid == "":
		return []string{filesOpenNode, filesRecentNode}
	case uid == filesOpenNode:
		out := make([]string, 0, len(e.tabs))
		for i := range e.tabs {
			out = append(out, filesTabNode+strconv.Itoa(i))
		}
		return out
	case uid == filesRecentNode:
		return e.recentGroups()
	case strings.HasPrefix(uid, filesGroupNode):
		return e.dirChildren(strings.TrimPrefix(uid, filesGroupNode))
	case strings.HasPrefix(uid, filesDirNode):
		return e.dirChildren(strings.TrimPrefix(uid, filesDirNode))
	}
	return nil
}

// filesBranch reports whether a node can be opened.
func (e *Editor) filesBranch(uid string) bool {
	switch uid {
	case "", filesOpenNode, filesRecentNode:
		return true
	}
	return strings.HasPrefix(uid, filesDirNode) || strings.HasPrefix(uid, filesGroupNode)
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
	case uid == filesOpenNode:
		return "Open files"
	case uid == filesRecentNode:
		return "Recent"
	case strings.HasPrefix(uid, filesTabNode):
		i, err := strconv.Atoi(strings.TrimPrefix(uid, filesTabNode))
		if err != nil || i < 0 || i >= len(e.tabs) {
			return ""
		}
		if e.TabDirty(i) {
			return e.tabs[i].title() + " *"
		}
		return e.tabs[i].title()
	case strings.HasPrefix(uid, filesGroupNode):
		return homePath(strings.TrimPrefix(uid, filesGroupNode))
	case strings.HasPrefix(uid, filesDirNode):
		return filepath.Base(strings.TrimPrefix(uid, filesDirNode))
	case strings.HasPrefix(uid, filesFileNode):
		return filepath.Base(strings.TrimPrefix(uid, filesFileNode))
	}
	return ""
}

// filesSelected opens what was clicked: a buffer jumps to its tab, a file opens in
// one. A directory only opens and closes. Either way the keyboard goes back to the
// text, because the tree is not something to type into.
func (e *Editor) filesSelected(uid string) {
	defer e.takeFocus()
	switch {
	case strings.HasPrefix(uid, filesTabNode):
		if i, err := strconv.Atoi(strings.TrimPrefix(uid, filesTabNode)); err == nil {
			e.activate(i)
		}
	case strings.HasPrefix(uid, filesFileNode):
		e.OpenPath(strings.TrimPrefix(uid, filesFileNode))
	}
}

// recentGroups is the directory of each recent file, in the order the files were
// last used, one node per directory.
func (e *Editor) recentGroups() []string {
	out := []string{}
	seen := map[string]bool{}
	for _, p := range e.recentFiles() {
		dir := filepath.Dir(p)
		if seen[dir] {
			continue
		}
		seen[dir] = true
		out = append(out, filesGroupNode+dir)
	}
	return out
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
