package editor

import (
	"path/filepath"
	"sort"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
)

// Quick Open is the keyboard way into a file: Ctrl+P, a few letters, Enter. It
// looks through the buffers that are open first and the recent files after them, so
// the two things a person wants - the buffer they were in, and the file they were in
// yesterday - are one or two letters away.

// quickMaxItems caps the list. A thousand matches is not a list, it is a haystack.
const quickMaxItems = 200

// quickItem is one thing Quick Open can open: a buffer (tab >= 0) or a file.
type quickItem struct {
	label  string // the name the row leads with
	detail string // where it lives, after the name
	path   string // the file to open, when it is not a buffer
	tab    int    // the buffer to switch to, or -1
}

// quickItems is what Quick Open starts from: the open buffers in tab order, then the
// recent files that are not open already.
func (e *Editor) quickItems() []quickItem {
	out := make([]quickItem, 0, len(e.tabs)+maxRecent)
	open := make(map[string]bool, len(e.tabs))
	for i := range e.tabs {
		t := e.tabs[i]
		label := t.title()
		if e.TabDirty(i) {
			label += " *"
		}
		detail := "unsaved buffer"
		if t.path != "" {
			detail = homePath(filepath.Dir(t.path))
			open[filepath.Clean(t.path)] = true
		}
		out = append(out, quickItem{label: label, detail: detail, tab: i})
	}
	for _, p := range e.recentFiles() {
		if open[filepath.Clean(p)] {
			continue // its buffer is already in the list, above
		}
		out = append(out, quickItem{
			label:  filepath.Base(p),
			detail: homePath(filepath.Dir(p)),
			path:   p,
			tab:    -1,
		})
	}
	return out
}

// quickRank says how well q matches an item: lower is better, and -1 means it does
// not match at all. A name that starts with the query comes before a directory that
// does, which comes before a name that merely contains it, which comes before the
// letters appearing in order somewhere in the name.
func quickRank(it quickItem, q string) int {
	if q == "" {
		return 0
	}
	name := strings.ToLower(it.label)
	if strings.HasPrefix(name, q) {
		return 0
	}
	// A word of the path starting with the query: "gaze" should find
	// ~/src/gaze-editor even though the name does not start with it.
	for _, part := range strings.Split(strings.ToLower(it.detail), string(filepath.Separator)) {
		if strings.HasPrefix(part, q) {
			return 1
		}
	}
	if strings.Contains(name, q) {
		return 2
	}
	if strings.Contains(strings.ToLower(it.detail), q) {
		return 3
	}
	if isSubsequence(q, name) {
		return 4
	}
	return -1
}

// isSubsequence reports whether every rune of q appears in s, in order but not
// necessarily adjacent: the way "gz" finds "gaze".
func isSubsequence(q, s string) bool {
	if q == "" {
		return true
	}
	rest := []rune(q)
	for _, r := range s {
		if r == rest[0] {
			rest = rest[1:]
			if len(rest) == 0 {
				return true
			}
		}
	}
	return false
}

// quickMatches filters and ranks the candidates for a query. With nothing typed it
// keeps the order the items came in - the buffers in tab order, then the recents -
// because that is the order the two lists mean; a query sorts by match.
func (e *Editor) quickMatches(query string) []quickItem {
	q := strings.ToLower(strings.TrimSpace(query))
	items := e.quickItems()
	if q == "" {
		if len(items) > quickMaxItems {
			items = items[:quickMaxItems]
		}
		return items
	}
	type ranked struct {
		item quickItem
		rank int
	}
	hits := make([]ranked, 0, len(items))
	for _, it := range items {
		if r := quickRank(it, q); r >= 0 {
			hits = append(hits, ranked{item: it, rank: r})
		}
	}
	sort.SliceStable(hits, func(i, j int) bool {
		if hits[i].rank != hits[j].rank {
			return hits[i].rank < hits[j].rank
		}
		// A buffer before a file when they match equally well: it is what the user
		// already has open.
		iTab, jTab := hits[i].item.tab >= 0, hits[j].item.tab >= 0
		if iTab != jTab {
			return iTab
		}
		return hits[i].item.label < hits[j].item.label
	})
	out := make([]quickItem, 0, len(hits))
	for _, h := range hits {
		if len(out) == quickMaxItems {
			break
		}
		out = append(out, h.item)
	}
	return out
}

// QuickOpen shows the quick-open field, or returns to it when it is already up.
func (e *Editor) QuickOpen() {
	if e.quickDialog != nil {
		e.win.Canvas().Focus(e.quickEntry)
		return
	}

	entry := newQuickEntry()
	entry.SetPlaceHolder("Type a name")
	entry.up = e.quickStep(-1)
	entry.down = e.quickStep(1)
	entry.accept = e.quickAccept
	entry.cancel = e.QuickClose
	e.quickEntry = entry
	e.quickSel = 0

	list := widget.NewList(
		func() int { return len(e.quickShown) },
		func() fyne.CanvasObject {
			l := widget.NewLabel("")
			l.Truncation = fyne.TextTruncateEllipsis
			l.TextStyle = fyne.TextStyle{Monospace: true}
			return l
		},
		func(i widget.ListItemID, o fyne.CanvasObject) {
			if l, ok := o.(*widget.Label); ok && i >= 0 && i < len(e.quickShown) {
				l.SetText(e.quickRowText(e.quickShown[i]))
			}
		},
	)
	list.HideSeparators = true
	list.OnSelected = func(i widget.ListItemID) {
		if i >= 0 && int(i) < len(e.quickShown) {
			e.quickSel = int(i)
		}
	}
	e.quickList = list

	entry.OnChanged = func(string) { e.refreshQuick() }
	entry.OnSubmitted = func(string) { e.quickAccept() }
	e.refreshQuick()

	body := container.NewBorder(entry, nil, nil, nil, list)
	d := dialog.NewCustom("Quick Open", "Close", body, e.win)
	d.Resize(fyne.NewSize(520, 380))
	e.quickDialog = d
	d.SetOnClosed(e.quickClosed)
	d.Show()
	e.win.Canvas().Focus(entry)
}

// quickEntry is the Quick Open field. It is an ordinary text field with one
// difference: Up, Down, Enter and Escape belong to the list and are taken before the
// field sees them. Fyne hands every key to the object the canvas has focused, and an
// entry has no use for Up and Down, so subclassing it is how the list hears them
// while typing still goes where it should. It extends the base widget with itself, so
// a click on the field focuses the subclass rather than the embedded entry.
type quickEntry struct {
	widget.Entry

	up     func()
	down   func()
	accept func()
	cancel func()
}

func newQuickEntry() *quickEntry {
	q := &quickEntry{}
	q.ExtendBaseWidget(q)
	return q
}

func (q *quickEntry) TypedKey(ev *fyne.KeyEvent) {
	switch ev.Name {
	case fyne.KeyUp:
		q.up()
	case fyne.KeyDown:
		q.down()
	case fyne.KeyEnter, fyne.KeyReturn:
		q.accept()
	case fyne.KeyEscape:
		q.cancel()
	default:
		q.Entry.TypedKey(ev)
	}
}

// quickStep returns the handler for an arrow key: it moves the highlight by delta,
// wrapping at either end, and scrolls the list to keep it in view.
func (e *Editor) quickStep(delta int) func() {
	return func() {
		n := len(e.quickShown)
		if n == 0 {
			return
		}
		e.quickSel = (e.quickSel + delta + n) % n
		if e.quickList != nil {
			e.quickList.Select(e.quickSel)
			e.quickList.ScrollTo(e.quickSel)
		}
	}
}

// quickRowText is one row: the name, then where it lives, so a long path is what
// gets shortened when the row is narrow.
func (e *Editor) quickRowText(it quickItem) string {
	if it.detail == "" {
		return it.label
	}
	return it.label + "   " + it.detail
}

// refreshQuick recomputes the matches and highlights the first of them, so Enter
// always has something to open.
func (e *Editor) refreshQuick() {
	query := ""
	if e.quickEntry != nil {
		query = e.quickEntry.Text
	}
	e.quickShown = e.quickMatches(query)
	e.quickSel = 0
	if e.quickList != nil {
		e.quickList.UnselectAll()
		e.quickList.Refresh()
		if len(e.quickShown) > 0 {
			e.quickList.Select(0)
		}
	}
}

// quickAccept opens what is highlighted: a buffer is switched to, a file is opened.
func (e *Editor) quickAccept() {
	if len(e.quickShown) == 0 {
		return
	}
	i := e.quickSel
	if i < 0 || i >= len(e.quickShown) {
		i = 0
	}
	it := e.quickShown[i]
	e.QuickClose()
	if it.tab >= 0 {
		e.activate(it.tab)
		return
	}
	if it.path != "" {
		e.OpenPath(it.path)
	}
}

// QuickClose closes the quick-open field and gives the keyboard back to the text.
func (e *Editor) QuickClose() {
	if e.quickDialog == nil {
		return
	}
	e.quickDialog.Hide() // runs SetOnClosed, which resets the fields
}

// quickClosed forgets the dialog's widgets so the next Ctrl+P builds fresh ones.
func (e *Editor) quickClosed() {
	e.quickDialog = nil
	e.quickEntry = nil
	e.quickList = nil
	e.quickShown = nil
	e.quickSel = 0
	e.focusCode()
}
