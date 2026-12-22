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

// pickMaxItems caps a picker's list. A thousand matches is not a list, it is a
// haystack.
const pickMaxItems = 200

// pickRow is one row of a picker: Quick Open or the command palette. label leads the
// row and detail follows it - a directory, or a shortcut - and taking the row either
// opens a buffer (tab), opens a file (path), or runs a command (run).
type pickRow struct {
	label  string
	detail string
	path   string
	tab    int
	run    func()
}

// rowText is one row as drawn: the name, then what follows it, so a long path is
// what gets shortened when the row is narrow.
func (r pickRow) rowText() string {
	if r.detail == "" {
		return r.label
	}
	return r.label + "   " + r.detail
}

// pickRank says how well q matches a row: lower is better, and -1 means it does not
// match at all. A name that starts with the query comes before a word of the detail
// that does, which comes before a name that merely contains it, which comes before
// the letters appearing in order somewhere in the name.
func pickRank(r pickRow, q string) int {
	if q == "" {
		return 0
	}
	name := strings.ToLower(r.label)
	if strings.HasPrefix(name, q) {
		return 0
	}
	// A word of the detail starting with the query: "gaze" should find
	// ~/src/gaze-editor even though the name does not start with it.
	for _, part := range strings.FieldsFunc(strings.ToLower(r.detail), detailSeparator) {
		if strings.HasPrefix(part, q) {
			return 1
		}
	}
	if strings.Contains(name, q) {
		return 2
	}
	if strings.Contains(strings.ToLower(r.detail), q) {
		return 3
	}
	if isSubsequence(q, name) {
		return 4
	}
	return -1
}

// detailSeparator splits a row's detail into the words a query may match the start
// of: path separators, and the "+" and spaces of a shortcut.
func detailSeparator(r rune) bool {
	return r == '/' || r == filepath.Separator || r == ' ' || r == '+'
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

// pickMatches filters and ranks rows for a query. With nothing typed it keeps the
// order the rows came in - the buffers in tab order, then the recents, or the menu
// order for commands - because that is the order the lists mean; a query sorts by
// match.
func pickMatches(rows []pickRow, query string) []pickRow {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		if len(rows) > pickMaxItems {
			rows = rows[:pickMaxItems]
		}
		return rows
	}
	type ranked struct {
		row  pickRow
		rank int
	}
	hits := make([]ranked, 0, len(rows))
	for _, r := range rows {
		if k := pickRank(r, q); k >= 0 {
			hits = append(hits, ranked{row: r, rank: k})
		}
	}
	sort.SliceStable(hits, func(i, j int) bool {
		if hits[i].rank != hits[j].rank {
			return hits[i].rank < hits[j].rank
		}
		// A buffer before a file when they match equally well: it is what the user
		// already has open.
		iTab, jTab := hits[i].row.tab >= 0, hits[j].row.tab >= 0
		if iTab != jTab {
			return iTab
		}
		return hits[i].row.label < hits[j].row.label
	})
	out := make([]pickRow, 0, len(hits))
	for _, h := range hits {
		if len(out) == pickMaxItems {
			break
		}
		out = append(out, h.row)
	}
	return out
}

// picker is the field over a list that Quick Open and the command palette share: a
// text field with a list under it, where Up, Down, Enter and Escape belong to the
// list and the query filters the rows as it is typed.
type picker struct {
	title       string
	placeholder string
	rows        func() []pickRow
	take        func(pickRow)

	dialog *dialog.CustomDialog
	entry  *quickEntry
	list   *widget.List
	shown  []pickRow
	sel    int
}

// open builds and shows the dialog. Called while it is up, it just returns to the
// field.
func (p *picker) open(e *Editor) {
	if p.dialog != nil {
		e.win.Canvas().Focus(p.entry)
		return
	}

	entry := newQuickEntry()
	entry.SetPlaceHolder(p.placeholder)
	entry.up = func() { p.step(-1) }
	entry.down = func() { p.step(1) }
	entry.accept = p.accept
	entry.cancel = p.close
	p.entry = entry
	p.sel = 0

	list := widget.NewList(
		func() int { return len(p.shown) },
		func() fyne.CanvasObject {
			l := widget.NewLabel("")
			l.Truncation = fyne.TextTruncateEllipsis
			l.TextStyle = fyne.TextStyle{Monospace: true}
			return l
		},
		func(i widget.ListItemID, o fyne.CanvasObject) {
			if l, ok := o.(*widget.Label); ok && i >= 0 && i < len(p.shown) {
				l.SetText(p.shown[i].rowText())
			}
		},
	)
	list.HideSeparators = true
	list.OnSelected = func(i widget.ListItemID) {
		if i >= 0 && int(i) < len(p.shown) {
			p.sel = int(i)
		}
	}
	p.list = list

	entry.OnChanged = func(string) { p.refresh() }
	entry.OnSubmitted = func(string) { p.accept() }
	p.refresh()

	body := container.NewBorder(entry, nil, nil, nil, list)
	d := dialog.NewCustom(p.title, "Close", body, e.win)
	d.Resize(fyne.NewSize(520, 380))
	p.dialog = d
	d.SetOnClosed(func() { p.closed(e) })
	d.Show()
	e.win.Canvas().Focus(entry)
}

// refresh recomputes the matches and highlights the first of them, so Enter always
// has something to take.
func (p *picker) refresh() {
	query := ""
	if p.entry != nil {
		query = p.entry.Text
	}
	p.shown = pickMatches(p.rows(), query)
	p.sel = 0
	if p.list != nil {
		p.list.UnselectAll()
		p.list.Refresh()
		if len(p.shown) > 0 {
			p.list.Select(0)
		}
	}
}

// step moves the highlight by delta, wrapping at either end, and scrolls the list to
// keep it in view.
func (p *picker) step(delta int) {
	n := len(p.shown)
	if n == 0 {
		return
	}
	p.sel = (p.sel + delta + n) % n
	if p.list != nil {
		p.list.Select(p.sel)
		p.list.ScrollTo(p.sel)
	}
}

// accept takes the highlighted row.
func (p *picker) accept() {
	if len(p.shown) == 0 {
		return
	}
	i := p.sel
	if i < 0 || i >= len(p.shown) {
		i = 0
	}
	row := p.shown[i]
	p.close()
	if p.take != nil {
		p.take(row)
	}
}

// close hides the dialog; its SetOnClosed does the forgetting and gives the keyboard
// back to the text.
func (p *picker) close() {
	if p.dialog == nil {
		return
	}
	p.dialog.Hide()
}

// closed forgets the dialog's widgets so the next open builds fresh ones.
func (p *picker) closed(e *Editor) {
	p.dialog = nil
	p.entry = nil
	p.list = nil
	p.shown = nil
	p.sel = 0
	e.focusCode()
}
