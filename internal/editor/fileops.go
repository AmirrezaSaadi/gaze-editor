package editor

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
)

const (
	prefRecent = "recent"
	prefWinW   = "winW"
	prefWinH   = "winH"

	prefLastFile = "lastFile"
	prefLastRow  = "lastRow"
	prefLastCol  = "lastCol"

	// prefOpenTabs is the list of files that were open, in tab order, so a launch
	// brings the whole set back.
	prefOpenTabs = "openTabs"
	// prefActiveTab is which of them was being edited.
	prefActiveTab = "activeTab"

	maxRecent = 10
	// maxRestoredTabs bounds how many buffers a launch reopens, so a session left
	// with dozens of them cannot turn every start into a burst of reads.
	maxRestoredTabs = 10
)

// Size limits for opening a file. Gaze keeps the whole document in a page store
// and draws only the lines on screen, so a big file no longer crashes the window
// — but the chrome around it (word counts, undo, recovery) still scans the whole
// buffer, so past a certain size it is shed instead. They are variables so tests
// can move them.
var (
	// LargeFileBytes is where opening asks first and switches to large-file mode.
	LargeFileBytes int64 = 16 << 20
	// MaxOpenBytes is the hard limit; anything larger is refused. A file this big
	// is memory-mapped rather than copied, so what it costs is the line index
	// (four bytes a line) and, when wrapping, a visual-row index (eight bytes a
	// line more): a couple of hundred megabytes for a file of ordinary line
	// length, not the file's own size. The limit is where that bookkeeping stops
	// being reasonable, not where the renderer does (it draws one screenful).
	MaxOpenBytes int64 = 2 << 30
)

// openMode records how a document was opened.
type openMode int

const (
	openNormal openMode = iota
	openLarge
)

// large reports whether the document is in large-file mode.
func (m openMode) large() bool { return m == openLarge }

// errTooLarge is returned when a file grows past MaxOpenBytes while it is being
// read. Truncating the buffer instead would hand the user something that looks
// whole and then saves back short.
var errTooLarge = errors.New("file is larger than the open size limit")

// limitReader fails once more than limit bytes have been read, rather than
// silently truncating the way io.LimitReader would.
type limitReader struct {
	r     io.Reader
	n     int64
	limit int64
}

func (l *limitReader) Read(p []byte) (int, error) {
	if l.n > l.limit {
		return 0, errTooLarge
	}
	n, err := l.r.Read(p)
	l.n += int64(n)
	if l.n > l.limit {
		return 0, errTooLarge
	}
	return n, err
}

// fileSize reports the size of path, for the open size gate.
func fileSize(path string) (int64, error) {
	fi, err := os.Stat(path)
	if err != nil {
		return 0, err
	}
	return fi.Size(), nil
}

// humanBytes renders a byte count the way a person reads it.
func humanBytes(n int64) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := int64(unit), 0
	for v := n / unit; v >= unit; v /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(n)/float64(div), "KMGTPE"[exp])
}

// confirmOpenSize decides whether a file of size bytes may be opened, asking the
// user first when it is merely large. proceed may run asynchronously, once the
// user has answered.
func (e *Editor) confirmOpenSize(name string, size int64, proceed func(openMode)) {
	switch {
	case size >= MaxOpenBytes:
		e.reportTooLarge(name, size)
	case size >= LargeFileBytes:
		dialog.ShowConfirm("Open large file?",
			fmt.Sprintf("%s is %s.\n\nGaze opens a file this big by memory-mapping it, so the text itself is never copied into memory, and it draws only the lines on screen. What it does keep is a line index, which costs memory in proportion to the number of lines. Reading it happens in the background, so the window stays usable while it loads. Continue?",
				name, humanBytes(size)),
			func(ok bool) {
				defer e.focusCode()
				if !ok {
					e.setStatus("open cancelled — " + name)
					return
				}
				proceed(openLarge)
			}, e.win)
	default:
		proceed(openNormal)
	}
}

// reportTooLarge explains a refusal and why the limit exists. A size of zero
// means "at least the limit, exact size unknown".
func (e *Editor) reportTooLarge(name string, size int64) {
	detail := fmt.Sprintf("%s is over Gaze's %s limit.", name, humanBytes(MaxOpenBytes))
	if size > 0 {
		detail = fmt.Sprintf("%s is %s, over Gaze's %s limit.", name, humanBytes(size), humanBytes(MaxOpenBytes))
	}
	dialog.ShowInformation("File too large",
		detail+"\n\nGaze memory-maps what it opens, so the file's own bytes cost almost nothing, but it still indexes every line and cannot draw or search a document without that index. This is where building it stops being reasonable; a tool built to stream a file (less, grep, or a database) is a better fit for one this big.",
		e.win)
	e.setStatus("refused " + name + " — too large (over " + humanBytes(MaxOpenBytes) + ")")
}

// reportOpenError surfaces a failed open, naming the size limit when that is what
// went wrong.
func (e *Editor) reportOpenError(err error, name string) {
	// A read that failed leaves nothing to replace either.
	e.reloadTab = -1
	if errors.Is(err, errTooLarge) {
		e.reportTooLarge(name, 0)
		return
	}
	dialog.ShowError(err, e.win)
	e.setStatus("open failed")
}

// SetContent loads text into the editor as the file at path ("" for untitled),
// assuming UTF-8. Line endings are normalised to \n (remembering the original
// convention) and the dirty flag is cleared with the change callback suppressed
// while loading.
func (e *Editor) SetContent(text, path string) {
	e.setContent(text, path, encUTF8)
}

// SetContentLarge loads text as a large-file buffer: the chrome that rescans or
// copies the document (live counts, the save-time trim, a long undo history) is
// switched off.
func (e *Editor) SetContentLarge(text, path string) {
	e.setContentAs(text, path, encUTF8, openLarge)
}

// setContent is SetContent with the document's encoding made explicit, so that
// a file opened as UTF-16 is written back as UTF-16 rather than converted.
func (e *Editor) setContent(text, path, enc string) {
	e.setContentAs(text, path, enc, openNormal)
}

// setContentAs installs a string as the buffer and applies the open mode it was
// approved for.
func (e *Editor) setContentAs(text, path, enc string, mode openMode) {
	text, eol := normalizeEOL(text)
	e.setDocumentAs(NewDocument(text), path, eol, enc, mode, docIndex{})
}

// setDocumentAs installs an already-built document, which is how a file that was
// streamed in (rather than read into a string) reaches the editor. It becomes its
// own tab, or takes the place of the empty buffer of a fresh window.
func (e *Editor) setDocumentAs(doc *Document, path, eol, enc string, mode openMode, ix docIndex) {
	if i := e.reloadTab; i >= 0 {
		e.reloadTab = -1
		if i < len(e.tabs) {
			e.replaceTab(i, doc, path, eol, enc, mode, ix)
			return
		}
	}
	e.addDocumentTab(doc, path, eol, enc, mode, ix)
}

// addDocumentTab opens a document as a new tab, whatever a load in flight is
// doing with the tabs that are already there.
func (e *Editor) addDocumentTab(doc *Document, path, eol, enc string, mode openMode, ix docIndex) {
	t := &tab{doc: doc, path: path, eol: eol, enc: enc, large: mode.large()}
	if t.eol == "" {
		t.eol = eolLF
	}
	if t.enc == "" {
		t.enc = encUTF8
	}
	// The indent style is settled by the first indented line, so only the head of
	// the document is looked at.
	t.useTabs, t.width = detectIndent(doc.TextRange(0, indentScanLimit))
	if t.width <= 0 {
		t.width = 4
	}
	// The language follows the file name.
	t.lang = grammarFor(path, e.languages())
	// What the file looked like when it was read, so a later save can tell whether
	// another program changed it underneath us.
	t.diskPath, t.diskMod, t.diskSize, t.diskKnown = diskStateOf(path)
	t.view = viewState{rows: ix.rows, rowsCells: ix.cells}
	e.addTab(t)
	freeMemory(doc.Len())
}

// discardChanges drops the recovery snapshot belonging to the buffer that is
// about to be abandoned. Without this the snapshot outlives the discard and the
// next open of the same file offers the thrown-away edits back.
func (e *Editor) discardChanges() {
	clearRecovery(e.recoveryKey())
}

// NewFile clears the buffer and detaches the backing path.
func (e *Editor) NewFile() {
	e.addUntitled()
	e.setStatus("new file — unsaved")
}

// OpenFile shows the native open dialog and loads the chosen file into its own tab.
func (e *Editor) OpenFile() {
	d := dialog.NewFileOpen(func(r fyne.URIReadCloser, err error) {
		defer e.focusCode()
		if err != nil {
			dialog.ShowError(err, e.win)
			return
		}
		if r == nil {
			return // cancelled
		}

		path := r.URI().Path()
		name := filepath.Base(path)
		if path == "" {
			name = r.URI().Name()
		}
		// The dialog gives a reader, not a size. A file URI can be stat'ed;
		// anything else (a portal URI, say) is treated as small and left to the
		// limitReader below.
		var size int64
		if fi, serr := os.Stat(path); serr == nil {
			size = fi.Size()
		}

		e.confirmOpenSize(name, size, func(mode openMode) {
			e.startOpenReader(path, name, r, size, mode, nil)
		})
	}, e.win)
	d.Show()
}

// OpenRecent loads a file previously opened from the recent-files list.
func (e *Editor) OpenRecent(path string) {
	e.OpenPath(path)
}

// OpenPath loads path directly, reporting any error in the UI.
func (e *Editor) OpenPath(path string) {
	e.OpenPathAt(path, 0, 0)
}

// OpenPathAt loads path and, when line > 0, places the caret at line:col. Both
// numbers are 1-based, matching the file:line:col form on the command line, so
// column 0 and column 1 both mean the start of the line.
func (e *Editor) OpenPathAt(path string, line, col int) {
	size, err := fileSize(path)
	if err != nil {
		dialog.ShowError(err, e.win)
		e.setStatus("open failed")
		return
	}
	after := func() {}
	if line > 0 {
		after = func() {
			col0 := col
			if col0 > 0 {
				col0--
			}
			e.gotoLineCol(line, col0)
		}
	}
	e.confirmOpenSize(filepath.Base(path), size, func(mode openMode) {
		e.startOpen(path, mode, after)
	})
}

// openPath reads path and installs it, placing the caret at the 1-based line and
// column when line > 0. Both numbers are 1-based, matching file:line:col on the
// command line, so column 0 and column 1 both mean the start of the line.
//
// It reads on the calling goroutine; the open commands use startOpen, which only
// does that for a file small enough for it not to be noticed.
func (e *Editor) openPath(path string, mode openMode, line, col int) {
	after := func() {}
	if line > 0 {
		after = func() {
			col0 := col
			if col0 > 0 {
				col0--
			}
			e.gotoLineCol(line, col0)
		}
	}
	e.startOpen(path, mode, after)
}

// loadContent installs file text, offering a crash-recovery snapshot first when
// one exists and is at least as new as the file on disk.
func (e *Editor) loadContent(path, text, enc string) {
	e.loadContentAs(path, text, enc, openNormal)
}

// loadContentAs is loadContent with the open mode the file was approved for.
func (e *Editor) loadContentAs(path, text, enc string, mode openMode) {
	text, eol := normalizeEOL(text)
	e.loadDocumentAs(path, NewDocument(text), eol, enc, mode, docIndex{}, nil)
}

// loadDocumentAs is loadContentAs for a document that was streamed in, so a big
// file does not have to pass through a string to be installed. after, when set,
// runs once the buffer really holds the document — including the case where a
// recovery snapshot was offered first.
func (e *Editor) loadDocumentAs(path string, doc *Document, eol, enc string, mode openMode, ix docIndex, after func()) {
	suffix := ""
	if mode.large() {
		suffix = " — large-file mode"
	}
	if rec, ok := recoveryFor(path); ok {
		name := filepath.Base(path)
		dialog.ShowConfirm("Recover unsaved changes?",
			"Gaze found unsaved changes for "+name+" from an earlier session.\nRestore them?",
			func(restore bool) {
				defer e.focusCode()
				if restore {
					e.setContentAs(rec, path, enc, mode)
					e.dirty = true
					e.refreshChrome()
					e.setStatus("recovered " + shortPath(path) + suffix)
				} else {
					clearRecovery(path)
					e.setDocumentAs(doc, path, eol, enc, mode, ix)
					e.setStatus("opened " + shortPath(path) + suffix + e.languageSuffix())
				}
				e.addRecent(path)
				runAfter(after)
			}, e.win)
		return
	}
	clearRecovery(path)
	e.setDocumentAs(doc, path, eol, enc, mode, ix)
	e.addRecent(path)
	e.setStatus("opened " + shortPath(path) + suffix + e.languageSuffix())
	runAfter(after)
}

// runAfter runs a post-open step, if the caller asked for one.
func runAfter(after func()) {
	if after != nil {
		after()
	}
}

// ReloadFile reads the buffer's file again and replaces what is in the tab. The
// buffer keeps its place in the tab bar and its caret keeps its line, so a reload
// after an outside change is not a jump back to the top of the file.
func (e *Editor) ReloadFile() {
	path := e.currentFile
	if path == "" {
		e.setStatus("nothing to reload — this buffer has no file")
		return
	}
	if !e.dirty {
		e.reloadFrom(path)
		return
	}
	dialog.ShowConfirm("Reload from disk",
		filepath.Base(path)+" has unsaved changes.\nThrow them away and read the file again?",
		func(reload bool) {
			defer e.focusCode()
			if !reload {
				e.setStatus("reload cancelled")
				return
			}
			e.reloadFrom(path)
		}, e.win)
}

// reloadFrom starts a read of path that replaces the tab already holding it.
func (e *Editor) reloadFrom(path string) {
	i := e.tabFor(path)
	if i < 0 {
		return // the buffer was closed while the question was up
	}
	e.reloadTab = i
	e.loadPath(path, openModeFor(sizeOf(path)), nil)
}

// openModeFor picks the reading mode for a file of this size.
func openModeFor(size int64) openMode {
	if size >= LargeFileBytes {
		return openLarge
	}
	return openNormal
}

// replaceTab puts a freshly read document into a tab that is already open.
func (e *Editor) replaceTab(i int, doc *Document, path, eol, enc string, mode openMode, ix docIndex) {
	t := e.tabs[i]
	old := t.doc
	// Where the reader was looking, kept across the reload if the new text still
	// has that line. The visible buffer's caret lives in the view, not in the tab
	// it was stashed into.
	row, col := t.view.caret.row, t.view.caret.col
	if i == e.active && e.code != nil {
		row, col = e.code.caret.row, e.code.caret.col
	}

	t.doc = doc
	t.eol, t.enc = eol, enc
	if t.eol == "" {
		t.eol = eolLF
	}
	if t.enc == "" {
		t.enc = encUTF8
	}
	t.large = mode.large()
	t.useTabs, t.width = detectIndent(doc.TextRange(0, indentScanLimit))
	if t.width <= 0 {
		t.width = 4
	}
	t.lang = grammarFor(path, e.languages())
	t.diskPath, t.diskMod, t.diskSize, t.diskKnown = diskStateOf(path)
	// The buffer now matches the file, and nothing that was edited is left to undo.
	t.dirty = false
	t.statKnown = false
	t.statWords, t.statChars = 0, 0
	t.view = viewState{rows: ix.rows, rowsCells: ix.cells}
	t.view.caret = clampPosTo(doc, pos{row: row, col: col})
	t.view.anchor = t.view.caret

	clearRecovery(path)
	e.active = i
	e.loadActive(t)
	e.refreshTabs()
	e.refreshFiles()
	e.setStatus("reloaded " + shortPath(path))
	freeMemory(old.Len())
}

// SaveFile writes back to the current path, or falls back to Save As. The write
// itself happens off the UI goroutine, so a slow disk or network mount cannot
// freeze the window.
func (e *Editor) SaveFile() {
	if e.saving {
		e.setStatus("save already in progress")
		return
	}
	if e.currentFile == "" {
		e.SaveAsFile()
		return
	}
	path := e.currentFile
	if e.externalChange(path) {
		// Three answers, because "no" to the overwrite question is usually "show me
		// what the other program wrote", which is a reload and not a cancel.
		e.askChangedOnDisk(path)
		return
	}
	e.saveAsync(path)
}

// askChangedOnDisk asks what to do about a file that moved on underneath the
// buffer: write over it, read it back, or leave both alone.
func (e *Editor) askChangedOnDisk(path string) {
	var d *dialog.CustomDialog
	button := func(label string, tapped func()) fyne.CanvasObject {
		return widget.NewButton(label, func() {
			d.Hide()
			tapped()
		})
	}
	content := container.NewVBox(
		widget.NewLabel(filepath.Base(path)+" was changed by another program after Gaze opened it."),
		widget.NewLabel("Overwrite it with this buffer, or read the file again and lose your edits?"),
	)
	d = dialog.NewCustomWithoutButtons("File changed on disk", content, e.win)
	d.SetButtons([]fyne.CanvasObject{
		button("Cancel", func() { e.setStatus("save cancelled — file changed on disk") }),
		button("Reload from Disk", func() { e.reloadFrom(path) }),
		button("Overwrite", func() {
			e.recordDiskState(path) // accept the change so we do not ask twice
			e.saveAsync(path)
		}),
	})
	d.SetOnClosed(e.focusCode)
	d.Show()
}

// saveRequest captures everything a save needs, so the file write can happen on
// a background goroutine without reading widgets concurrently with editing.
type saveRequest struct {
	path    string
	tab     int       // the buffer being saved, which may not be the visible one by now
	doc     *Document // the text is streamed from its pages
	eol     string
	enc     string
	trim    bool
	prevKey string // recovery key the buffer had before the save
	seq     uint64 // editSeq when the request was made
}

// pendingSave snapshots the current buffer and document settings.
func (e *Editor) pendingSave(path string) saveRequest {
	req := saveRequest{
		path: path,
		tab:  e.active,
		eol:  e.eol,
		enc:  e.enc,
		// Trimming needs a second copy of the buffer to compare against, so it is
		// skipped entirely in large-file mode.
		trim:    e.trimOnSave && !e.largeFile,
		prevKey: e.recoveryKey(),
		seq:     e.editSeq,
	}
	// The write runs on a background goroutine, so it gets its own view of the
	// pages: editing must not change what is being written.
	if e.doc != nil {
		req.doc = e.doc.Snapshot()
	}
	return req
}

// bytes reports the size of the text the request will write.
func (r saveRequest) bytes() int {
	if r.doc == nil {
		return 0
	}
	return r.doc.Len()
}

// render produces the bytes for disk and the \n-only buffer they came from:
// trailing whitespace is stripped when the option is on and line endings are
// converted back to the file's style.
func (r saveRequest) render() (out, trimmed string) {
	if r.doc == nil {
		return "", ""
	}
	trimmed = r.doc.Text()
	if r.trim {
		trimmed = trimTrailingSpace(trimmed)
	}
	out = trimmed
	switch r.eol {
	case eolCRLF:
		out = strings.ReplaceAll(out, "\n", "\r\n")
	case eolCR:
		out = strings.ReplaceAll(out, "\n", "\r")
	}
	return out, trimmed
}

// write renders and writes the request atomically, returning the buffer that was
// actually written.
func (r saveRequest) write() (trimmed string, err error) {
	err = writeFileAtomicWith(r.path, func(w io.Writer) error {
		if r.doc == nil {
			return errNoDocument
		}
		// Streamed straight from the document's pages: no copy of the file is
		// built in memory.
		return writeDocumentLines(w, r.doc.eachLine, r.eol, r.enc, r.trim)
	})
	if err != nil {
		return "", err
	}
	return r.bufferAfterWrite(), nil
}

// writeTo writes the request to an already-open writer, for Save As.
func (r saveRequest) writeTo(w io.Writer) error {
	if r.doc == nil {
		return errNoDocument
	}
	return writeDocumentLines(w, r.doc.eachLine, r.eol, r.enc, r.trim)
}

// errNoDocument is reported if a save is attempted with no document behind it.
var errNoDocument = errors.New("gaze: no document to save")

// bufferAfterWrite is the buffer state that matches what write put on disk.
// Trimming is mirrored back into the editor, so the trimmed text is returned when
// it is in use.
func (r saveRequest) bufferAfterWrite() string {
	if !r.trim || r.doc == nil {
		// Nothing to mirror: the buffer is already what was written.
		return ""
	}
	return trimTrailingSpace(r.doc.Text())
}

// writeTo writes the buffer to path synchronously, reporting errors in the UI.
// It is kept synchronous for callers that need the file on disk immediately;
// the interactive save paths use saveAsync.
func (e *Editor) writeTo(path string) {
	req := e.pendingSave(path)
	trimmed, err := req.write()
	if err != nil {
		dialog.ShowError(err, e.win)
		e.setStatus("save failed")
		return
	}
	e.finishSave(req, trimmed)
}

// saveAsync writes the buffer on a background goroutine and applies the result
// on the UI goroutine.
func (e *Editor) saveAsync(path string) {
	req := e.pendingSave(path)
	e.saving = true
	e.setStatus("saving " + path)
	go func() {
		trimmed, err := req.write()
		fyne.Do(func() {
			e.saving = false
			if err != nil {
				dialog.ShowError(err, e.win)
				e.setStatus("save failed")
				return
			}
			e.finishSave(req, trimmed)
		})
	}()
}

// finishSave installs the results of a successful write into the buffer it was
// started for. That buffer may not be the visible one any more: the user can switch
// tabs while a big file is being written, and the result must land on the buffer it
// belongs to rather than on whatever is on screen.
func (e *Editor) finishSave(req saveRequest, trimmed string) {
	if req.tab < 0 || req.tab >= len(e.tabs) {
		return
	}
	t := e.tabs[req.tab]
	active := req.tab == e.active
	// The buffer is unchanged if nothing was typed into it since the request.
	sameBuffer := t.edits <= req.seq
	if active && sameBuffer && trimmed != "" {
		e.adoptTrimmed(trimmed)
	}
	t.path = req.path
	t.dirty = !sameBuffer
	t.diskPath, t.diskMod, t.diskSize, t.diskKnown = diskStateOf(req.path)
	if active {
		e.currentFile = req.path
		e.dirty = !sameBuffer
		e.diskPath, e.diskMod, e.diskSize, e.diskKnown = t.diskPath, t.diskMod, t.diskSize, t.diskKnown
		e.refreshChrome()
	}
	e.refreshChips()
	e.addRecent(req.path)
	e.saveSession()
	clearRecovery(req.path)
	if sameBuffer {
		// The buffer is what was written, so any older snapshot (a draft or a
		// previous session's) is obsolete. If the buffer moved on while the
		// write was running, its snapshot still holds recoverable edits.
		clearRecovery(req.prevKey)
	}
	e.setStatus("saved " + req.path)
	freeMemory(req.bytes())
}

// serialize renders the buffer for disk. It also returns the trimmed \n-only
// buffer so callers can keep the editor in sync with what was written.
func (e *Editor) serialize() (out, trimmed string) {
	return e.pendingSave(e.currentFile).render()
}

// adoptTrimmed mirrors a save-time trim back into the document so the buffer is
// what is on disk. The trim is recorded as one undoable edit, so it can still be
// undone.
func (e *Editor) adoptTrimmed(trimmed string) {
	if e.doc == nil || trimmed == "" {
		return
	}
	cur := e.text()
	if cur == trimmed {
		return
	}
	e.loading = true
	e.code.replaceAll(cur, trimmed)
	e.loading = false
	e.updateStats()
	e.updateInfo()
}

// recordDiskState remembers the on-disk identity of path so a later save can
// tell whether another program changed the file underneath us.
func (e *Editor) recordDiskState(path string) {
	e.diskPath, e.diskMod, e.diskSize, e.diskKnown = diskStateOf(path)
}

// diskStateOf reads the on-disk identity of a file: its path, modification time and
// size, and whether any of it could be read at all.
func diskStateOf(path string) (string, time.Time, int64, bool) {
	if path == "" {
		return "", time.Time{}, 0, false
	}
	fi, err := os.Stat(path)
	if err != nil {
		return "", time.Time{}, 0, false
	}
	return path, fi.ModTime(), fi.Size(), true
}

// externalChange reports whether path was modified by someone else since Gaze
// last read or wrote it. An unknown state (a new file) is never a conflict.
func (e *Editor) externalChange(path string) bool {
	if path == "" || !e.diskKnown || e.diskPath != path {
		return false
	}
	fi, err := os.Stat(path)
	if err != nil {
		return false // gone: let the save recreate it
	}
	return !fi.ModTime().Equal(e.diskMod) || fi.Size() != e.diskSize
}

// writeFileAtomic writes data to path via a same-directory temp file, preserving
// the target's permissions and resolving symlinks so the link itself survives.
func writeFileAtomic(path string, data []byte) error {
	return writeFileAtomicWith(path, func(w io.Writer) error {
		_, err := w.Write(data)
		return err
	})
}

// writeFileAtomicWith writes path atomically, letting fill stream the content so
// that a large document never has to be built in memory first.
func writeFileAtomicWith(path string, fill func(io.Writer) error) error {
	target := path
	if resolved, err := filepath.EvalSymlinks(path); err == nil {
		target = resolved
	}

	mode := os.FileMode(0o644)
	if fi, err := os.Stat(target); err == nil {
		mode = fi.Mode().Perm()
	}

	dir := filepath.Dir(target)
	f, err := os.CreateTemp(dir, ".gaze-*.tmp")
	if err != nil {
		return err
	}
	tmp := f.Name()
	if err := fill(f); err != nil {
		f.Close()
		os.Remove(tmp)
		return err
	}
	if err := f.Chmod(mode); err != nil {
		f.Close()
		os.Remove(tmp)
		return err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		os.Remove(tmp)
		return err
	}
	if err := f.Close(); err != nil {
		os.Remove(tmp)
		return err
	}
	if err := os.Rename(tmp, target); err != nil {
		os.Remove(tmp)
		return err
	}
	// Best-effort directory sync so the rename itself is durable.
	if d, err := os.Open(dir); err == nil {
		d.Sync()
		d.Close()
	}
	return nil
}

// SaveAsFile shows the native save dialog and re-targets the buffer.
func (e *Editor) SaveAsFile() {
	d := dialog.NewFileSave(func(wc fyne.URIWriteCloser, err error) {
		defer e.focusCode()
		if err != nil {
			dialog.ShowError(err, e.win)
			return
		}
		if wc == nil {
			return // cancelled
		}

		path := wc.URI().Path()
		req := e.pendingSave(path)
		e.saving = true
		e.setStatus("saving " + path)
		go func() {
			werr := req.writeTo(wc)
			cerr := wc.Close()
			fyne.Do(func() {
				e.saving = false
				if werr != nil {
					dialog.ShowError(werr, e.win)
					e.setStatus("save failed")
					return
				}
				if cerr != nil {
					dialog.ShowError(cerr, e.win)
					e.setStatus("save failed")
					return
				}
				e.finishSave(req, req.bufferAfterWrite())
			})
		}()
	}, e.win)

	d.SetFileName(e.defaultFileName())
	d.Show()
}

// defaultFileName suggests a sensible name in the save dialog.
func (e *Editor) defaultFileName() string {
	if e.currentFile != "" {
		return filepath.Base(e.currentFile)
	}
	return "untitled.txt"
}

// recentFiles returns the persisted recent-file list.
func (e *Editor) recentFiles() []string {
	return e.app.Preferences().StringListWithFallback(prefRecent, nil)
}

// addRecent promotes path to the front of the recent list and persists it.
func (e *Editor) addRecent(path string) {
	if path == "" {
		return
	}
	list := e.recentFiles()
	out := []string{path}
	for _, p := range list {
		if p != path && len(out) < maxRecent {
			out = append(out, p)
		}
	}
	e.app.Preferences().SetStringList(prefRecent, out)
	e.refreshRecentMenu()
}

// ClearRecent empties the recent-files list.
func (e *Editor) ClearRecent() {
	e.app.Preferences().SetStringList(prefRecent, nil)
	e.refreshRecentMenu()
}

// refreshRecentMenu rebuilds the Open Recent submenu.
func (e *Editor) refreshRecentMenu() {
	if e.recentMenu == nil {
		return
	}
	e.recentMenu.Items = nil

	paths := e.recentFiles()
	if len(paths) == 0 {
		empty := fyne.NewMenuItem("No recent files", nil)
		empty.Disabled = true
		e.recentMenu.Items = append(e.recentMenu.Items, empty)
	} else {
		for _, p := range paths {
			p := p
			e.recentMenu.Items = append(e.recentMenu.Items,
				fyne.NewMenuItem(p, func() { e.OpenRecent(p) }))
		}
		e.recentMenu.Items = append(e.recentMenu.Items,
			fyne.NewMenuItemSeparator(),
			fyne.NewMenuItem("Clear Recent", e.ClearRecent))
	}

	if e.win.MainMenu() != nil {
		e.win.MainMenu().Refresh()
	}
}

// saveSession records the open buffers, the active one and its caret for the next
// launch. Buffers without a file cannot be restored: they are what the recovery
// snapshots are for.
func (e *Editor) saveSession() {
	p := e.app.Preferences()
	paths := make([]string, 0, len(e.tabs))
	active := 0
	for i, t := range e.tabs {
		if t.path == "" {
			continue
		}
		if i == e.active {
			active = len(paths)
		}
		paths = append(paths, t.path)
	}
	p.SetStringList(prefOpenTabs, paths)
	p.SetInt(prefActiveTab, active)
	if e.currentFile == "" {
		return
	}
	// Document coordinates, so a large file reopens at the right line rather
	// than at the top of whichever window happened to be loaded.
	p.SetString(prefLastFile, e.currentFile)
	line, col := e.caretLineCol()
	p.SetInt(prefLastRow, line-1)
	p.SetInt(prefLastCol, col-1)
}

// sessionPaths is the list of files to reopen: the whole set when Gaze saved one,
// or the single file an older version recorded.
func (e *Editor) sessionPaths() []string {
	paths := e.app.Preferences().StringList(prefOpenTabs)
	if len(paths) == 0 {
		if last := e.app.Preferences().StringWithFallback(prefLastFile, ""); last != "" {
			paths = []string{last}
		}
	}
	if len(paths) > maxRestoredTabs {
		paths = paths[:maxRestoredTabs]
	}
	return paths
}

// RestoreSession reopens the files of the previous session and returns to where the
// caret was in the one that was being edited. It reports whether an open was
// started — a large file is read in the background, so the outcome is known later.
func (e *Editor) RestoreSession() bool {
	paths := e.sessionPaths()
	if len(paths) == 0 {
		return false
	}
	// Any file that has gone is skipped rather than reported: a launch is not the
	// moment to complain about a scratch file.
	queue := make([]string, 0, len(paths))
	for _, p := range paths {
		if fi, err := os.Stat(p); err == nil && !fi.IsDir() {
			queue = append(queue, p)
		}
	}
	if len(queue) == 0 {
		return false
	}
	e.restoreQueue = queue
	e.restoreActive = e.app.Preferences().IntWithFallback(prefActiveTab, 0)
	e.restoreNext()
	return true
}

// restoreNext opens the next file of the session, and the one after it once this
// one has been installed, so a set of tabs comes back in order.
func (e *Editor) restoreNext() {
	if len(e.restoreQueue) == 0 {
		if i := e.restoreActive; i >= 0 && i < len(e.tabs) {
			e.activate(i)
		}
		e.restoreActive = -1
		e.restoreCaret()
		return
	}
	path := e.restoreQueue[0]
	e.restoreQueue = e.restoreQueue[1:]
	mode := openNormal
	if size, err := fileSize(path); err == nil && size > LargeFileBytes {
		// A file that was open last time opens without asking about its size.
		mode = openLarge
	}
	e.startOpen(path, mode, e.restoreNext)
}

// restoreCaret puts the caret back where the previous session left it, in the buffer
// that is being edited now.
func (e *Editor) restoreCaret() {
	p := e.app.Preferences()
	row := p.IntWithFallback(prefLastRow, 0)
	col := p.IntWithFallback(prefLastCol, 0)
	if row <= 0 && col <= 0 {
		return
	}
	if last := p.StringWithFallback(prefLastFile, ""); last != "" && e.currentFile != last {
		return
	}
	e.gotoLineCol(row+1, col)
}

// onDropped opens the first file dropped onto the window.
func (e *Editor) onDropped(_ fyne.Position, uris []fyne.URI) {
	if len(uris) == 0 {
		return
	}
	path := uris[0].Path()
	if path == "" {
		return
	}
	e.OpenRecent(path)
}

// Quit persists the session and window geometry, then closes the app, prompting
// first if there are unsaved changes.
func (e *Editor) Quit() {
	if len(e.tabs) > 0 {
		e.saveActive() // the edits of the buffer being edited are still in the window
	}
	if names := e.dirtyTabs(); len(names) > 0 {
		dialog.ShowConfirm("Unsaved changes", quitMessage(names), func(ok bool) {
			if ok {
				e.quitNow()
			}
			e.focusCode()
		}, e.win)
		return
	}
	e.quitNow()
}

// quitNow abandons anything still loading and closes the app.
func (e *Editor) quitNow() {
	// A background open may still be reading: abandon it rather than let it
	// install a document into a window that is going away.
	e.loadSeq.Add(1)
	e.saveSession()
	e.saveGeometry()
	e.stopTimers()
	e.app.Quit()
}

func (e *Editor) saveGeometry() {
	if e.win == nil || e.win.Content() == nil {
		return
	}
	size := e.win.Content().Size()
	p := e.app.Preferences()
	p.SetFloat(prefWinW, float64(size.Width))
	p.SetFloat(prefWinH, float64(size.Height))
}

// freeMemoryThreshold is the buffer size above which a save or load is followed
// by a hand-back of free heap. debug.FreeOSMemory stops the world, so running it
// after every small file would cost more than it saves.
const freeMemoryThreshold = 8 << 20

// freeMemory returns freed heap back to the OS after a large file operation so
// the resident set does not creep up as files are opened and saved.
func freeMemory(n int) {
	if n < freeMemoryThreshold {
		return
	}
	debug.FreeOSMemory()
}
