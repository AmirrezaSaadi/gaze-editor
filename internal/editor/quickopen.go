package editor

import (
	"path/filepath"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"
)

// Quick Open is the keyboard way into a file: Ctrl+P, a few letters, Enter. It
// looks through the buffers that are open first and the recent files after them, so
// the two things a person wants - the buffer they were in, and the file they were in
// yesterday - are one or two letters away.

// quickRows is what Quick Open starts from: the open buffers in tab order, then the
// recent files that are not open already.
func (e *Editor) quickRows() []pickRow {
	out := make([]pickRow, 0, len(e.tabs)+maxRecent)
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
		out = append(out, pickRow{label: label, detail: detail, tab: i})
	}
	for _, p := range e.recentFiles() {
		if open[filepath.Clean(p)] {
			continue // its buffer is already in the list, above
		}
		out = append(out, pickRow{
			label:  filepath.Base(p),
			detail: homePath(filepath.Dir(p)),
			path:   p,
			tab:    -1,
		})
	}
	return out
}

// QuickOpen shows the quick-open field, or returns to it when it is already up.
func (e *Editor) QuickOpen() {
	e.quick.title = "Quick Open"
	e.quick.placeholder = "Type a name"
	e.quick.rows = e.quickRows
	e.quick.take = func(r pickRow) {
		if r.tab >= 0 {
			e.activate(r.tab)
			return
		}
		if r.path != "" {
			e.OpenPath(r.path)
		}
	}
	e.quick.open(e)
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

// quickMatches filters and ranks the candidates for a query, keeping the buffers
// first.
func (e *Editor) quickMatches(query string) []pickRow {
	return pickMatches(e.quickRows(), query)
}
