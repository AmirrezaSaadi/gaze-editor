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
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// The files sidebar is a tree of one directory: the folder the user opened, listing
// what it holds, with any folder in it expandable in turn. It is a way into the
// filesystem, not a second list of the buffers - those are the tab bar's job. It is
// hidden until it is asked for: the window's text is what it is for.

const (
	// prefFiles remembers whether the tree is shown, prefFilesRoot the folder it shows
	// and prefFilesWidth how wide the user left it.
	prefFiles      = "showFiles"
	prefFilesRoot  = "filesRoot"
	prefFilesWidth = "filesWidth"
	// filesPanelWidth is the width the tree starts at; the edge beside it is dragged to
	// any width between filesMinWidth and filesMaxWidth, and the width is remembered.
	filesPanelWidth = 200
	filesMinWidth   = 140
	filesMaxWidth   = 480
	// filesGripWidth is how wide the strip the pointer grabs to resize the panel is.
	// The hairline it draws is one pixel of it.
	filesGripWidth = 8
	// filesIconSize is the box a tree row's icon is drawn in.
	filesIconSize = 16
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

// filesPanel is the sidebar itself: the tree, its header and the strip at its edge
// that the pointer drags to make it wider or narrower. The width it reports as its
// minimum is the width the window's layout gives it, so dragging is a matter of
// changing that number and laying the window out again.
type filesPanel struct {
	widget.BaseWidget

	ed    *Editor
	inner fyne.CanvasObject
	grip  *filesGrip
	width float32
}

func newFilesPanel(ed *Editor, inner fyne.CanvasObject) *filesPanel {
	p := &filesPanel{ed: ed, inner: inner, width: filesPanelWidth}
	p.grip = newFilesGrip(p)
	p.ExtendBaseWidget(p)
	return p
}

func (p *filesPanel) CreateRenderer() fyne.WidgetRenderer {
	return &filesPanelRenderer{
		panel:   p,
		objects: []fyne.CanvasObject{p.inner, p.grip},
	}
}

type filesPanelRenderer struct {
	panel   *filesPanel
	objects []fyne.CanvasObject
}

func (r *filesPanelRenderer) Layout(size fyne.Size) {
	r.panel.inner.Resize(fyne.NewSize(size.Width-filesGripWidth, size.Height))
	r.panel.grip.Move(fyne.NewPos(size.Width-filesGripWidth, 0))
	r.panel.grip.Resize(fyne.NewSize(filesGripWidth, size.Height))
}

func (r *filesPanelRenderer) MinSize() fyne.Size {
	return fyne.NewSize(r.panel.width, filesPanelMinHeight)
}

func (r *filesPanelRenderer) Refresh() {}

func (r *filesPanelRenderer) Objects() []fyne.CanvasObject { return r.objects }

func (r *filesPanelRenderer) Destroy() {}

// MinSize is the width the window's layout gives the sidebar: the one the user left
// it at, or the default.
func (p *filesPanel) MinSize() fyne.Size {
	return fyne.NewSize(p.width, filesPanelMinHeight)
}

// setWidth sets the sidebar's width, remembering it, and lays the window out again so
// the text takes (or gives back) the difference.
func (p *filesPanel) setWidth(w float32) {
	if w < filesMinWidth {
		w = filesMinWidth
	}
	if w > filesMaxWidth {
		w = filesMaxWidth
	}
	if w == p.width {
		return
	}
	p.width = w
	if p.ed != nil {
		p.ed.app.Preferences().SetFloat(prefFilesWidth, float64(w))
		if p.ed.mainPane != nil {
			p.ed.mainPane.Refresh()
		}
	}
}

// filesGrip is the strip along the sidebar's edge: it draws the hairline between the
// tree and the text and it is what the pointer grabs to resize the panel.
type filesGrip struct {
	widget.BaseWidget

	panel    *filesPanel
	line     *canvas.Rectangle
	hovering bool
	dragging bool
}

func newFilesGrip(p *filesPanel) *filesGrip {
	g := &filesGrip{panel: p}
	g.ExtendBaseWidget(g)
	return g
}

func (g *filesGrip) CreateRenderer() fyne.WidgetRenderer {
	line := canvas.NewRectangle(theme.Color(theme.ColorNameSeparator))
	return &filesGripRenderer{grip: g, line: line, objects: []fyne.CanvasObject{line}}
}

// filesGripRenderer draws the hairline on the left of the grab strip, so the band
// the pointer grabs is wider than the line the eye sees.
type filesGripRenderer struct {
	grip    *filesGrip
	line    *canvas.Rectangle
	objects []fyne.CanvasObject
}

func (r *filesGripRenderer) Layout(size fyne.Size) {
	r.line.Move(fyne.NewPos(0, 0))
	r.line.Resize(fyne.NewSize(1, size.Height))
}

func (r *filesGripRenderer) MinSize() fyne.Size { return fyne.NewSize(1, filesPanelMinHeight) }

func (r *filesGripRenderer) Refresh() {
	col := theme.Color(theme.ColorNameSeparator)
	if r.grip.hovering || r.grip.dragging {
		col = theme.Color(theme.ColorNamePrimary)
	}
	r.line.FillColor = col
	r.line.Refresh()
}

func (r *filesGripRenderer) Objects() []fyne.CanvasObject { return r.objects }

func (r *filesGripRenderer) Destroy() {}

func (g *filesGrip) Cursor() desktop.Cursor { return desktop.HResizeCursor }

func (g *filesGrip) MouseIn(*desktop.MouseEvent) { g.hovering = true; g.Refresh() }

func (g *filesGrip) MouseOut() { g.hovering = false; g.Refresh() }

func (g *filesGrip) MouseDown(*desktop.MouseEvent) { g.dragging = true; g.Refresh() }

func (g *filesGrip) Dragged(ev *fyne.DragEvent) {
	if g.panel != nil {
		// The delta is what the pointer moved, which does not depend on where the
		// panel's edge happens to be while it is being dragged.
		g.panel.setWidth(g.panel.width + ev.Dragged.DX)
	}
}

func (g *filesGrip) DragEnd() { g.dragging = false; g.Refresh() }

// widthPref is the width the user last left the sidebar at.
func (e *Editor) filesWidthPref() float32 {
	w := float32(e.app.Preferences().FloatWithFallback(prefFilesWidth, filesPanelWidth))
	if w < filesMinWidth {
		return filesMinWidth
	}
	if w > filesMaxWidth {
		return filesMaxWidth
	}
	return w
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
	// The name goes in the middle of the header, not in a side slot: a label that
	// ellipsises reports the width of its ellipsis as its minimum, so a side slot gives
	// it room for nothing but "...".
	head := container.NewBorder(nil, nil, nil,
		container.NewHBox(pick, reload), container.NewPadded(e.filesTitle))

	e.filesBG = canvas.NewRectangle(theme.Color(theme.ColorNameInputBackground))
	body := container.NewBorder(head, nil, nil, nil, e.filesTree)

	// With no folder chosen the panel says so and offers the button, the way an editor
	// with no project open does, rather than guessing at a directory.
	e.filesEmpty = container.NewCenter(widget.NewButton("Open Folder...", e.chooseFilesRoot))
	e.filesBody = container.NewStack(body, e.filesEmpty)

	e.filesPanel = newFilesPanel(e, container.NewStack(e.filesBG, e.filesBody))
	e.filesPanel.width = e.filesWidthPref()
	e.setFilesRoot(e.filesRootDir(), false)
	if !e.app.Preferences().BoolWithFallback(prefFiles, false) {
		e.filesPanel.Hide()
	}
}

// filesRootDir is the folder the tree starts in: the one that was last shown, or
// none. Nothing is guessed on the user's behalf.
func (e *Editor) filesRootDir() string {
	if dir := e.app.Preferences().String(prefFilesRoot); dir != "" {
		if st, err := os.Stat(dir); err == nil && st.IsDir() {
			return dir
		}
	}
	return ""
}

// FilesRoot reports the folder the tree shows.
func (e *Editor) FilesRoot() string { return e.filesRoot }

// SetFilesRoot shows dir in the tree and remembers it.
func (e *Editor) SetFilesRoot(dir string) { e.setFilesRoot(dir, true) }

// setFilesRoot changes the folder the tree shows. With remember set the choice is
// persisted, and the branches that were open belong to the old folder, so they go.
func (e *Editor) setFilesRoot(dir string, remember bool) {
	if dir != "" {
		if abs, err := filepath.Abs(dir); err == nil {
			dir = abs
		}
	}
	e.filesRoot = dir
	e.dirCache = map[string][]filesEntry{}
	if remember {
		e.app.Preferences().SetString(prefFilesRoot, dir)
		if e.filesTree != nil {
			e.filesTree.CloseAllBranches()
			e.filesTree.Refresh()
		}
		if dir != "" {
			e.setStatus("folder: " + homePath(dir))
		}
	}
	e.updateFilesTitle()
	e.updateFilesEmpty()
}

// updateFilesEmpty shows the "open a folder" notice, or the tree.
func (e *Editor) updateFilesEmpty() {
	if e.filesEmpty == nil || e.filesBody == nil {
		return
	}
	if e.filesRoot == "" {
		if e.filesTree != nil {
			e.filesTree.Hide()
		}
		e.filesEmpty.Show()
		return
	}
	e.filesEmpty.Hide()
	if e.filesTree != nil {
		e.filesTree.Show()
	}
}

// OpenFolder shows dir in the files sidebar without opening a buffer: it is what the
// command line's `gaze dir/` asks for.
func (e *Editor) OpenFolder(dir string) {
	e.SetFilesRoot(dir)
	e.SetFiles(true)
}

// chooseFilesRoot asks for a folder and shows it.
func (e *Editor) chooseFilesRoot() {
	d := dialog.NewFolderOpen(func(uri fyne.ListableURI, err error) {
		if err != nil || uri == nil {
			return
		}
		e.OpenFolder(uri.Path())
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
	if e.filesRoot == "" {
		e.filesTitle.SetText("Files")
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

// newFilesRow builds one line of the tree: an icon for what the entry is, then
// its monospaced name, so names line up whatever the icons are. It is a plain
// container - the driver walks fyne.Container children by type, so wrapping it
// in a named struct would render nothing - and filesUpdate finds the icon and
// the name among its children.
func newFilesRow(ed *Editor) *fyne.Container {
	icon := widget.NewIcon(filesIconResource(iconFile))
	// A fixed box keeps the icon slightly smaller than a default inline icon, so a
	// row is no taller than its text and the listing stays compact; the centre
	// layout puts it on the row's middle line, level with the tree's own arrow and
	// the name.
	box := container.NewCenter(container.NewGridWrap(fyne.NewSize(filesIconSize, filesIconSize), icon))
	name := newFilesName(ed)
	// The name goes in the centre slot of a border so it gets the room the icon
	// leaves, and ellipsises its own text to that width.
	return container.NewBorder(nil, nil, box, nil, name)
}

// filesCreate builds a row.
func (e *Editor) filesCreate(bool) fyne.CanvasObject { return newFilesRow(e) }

// filesUpdate fills a row in: the icon follows what the entry is, the name its
// own.
func (e *Editor) filesUpdate(uid string, _ bool, obj fyne.CanvasObject) {
	row, ok := obj.(*fyne.Container)
	if !ok {
		return
	}
	if ic := filesRowIcon(row); ic != nil {
		ic.SetResource(filesIconResource(filesIconKind(uid)))
	}
	for _, child := range row.Objects {
		if c, ok := child.(*filesName); ok {
			c.SetText(e.filesLabel(uid))
		}
	}
}

// filesRowIcon finds the icon inside a row however many layout boxes it sits in.
func filesRowIcon(o fyne.CanvasObject) *widget.Icon {
	switch c := o.(type) {
	case *widget.Icon:
		return c
	case *fyne.Container:
		for _, child := range c.Objects {
			if ic := filesRowIcon(child); ic != nil {
				return ic
			}
		}
	}
	return nil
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
