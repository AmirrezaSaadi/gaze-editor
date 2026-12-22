package editor

import (
	"errors"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

// Find in Files is the folder-wide search: a query, and every line under the folder
// that matches it. Choosing a line opens the file there. The walk itself is
// searchDir's, in the background, so a large tree does not stop the window.

// searchUpdateEvery is how many hits are collected before the list is refreshed:
// often enough to feel live, rare enough not to repaint per match.
const searchUpdateEvery = 200

// FindInFiles shows the search field, or returns to it when it is already up.
func (e *Editor) FindInFiles() {
	if e.searchDialog != nil {
		e.win.Canvas().Focus(e.searchEntry)
		return
	}
	root := e.searchRoot()
	if root == "" {
		e.setStatus("open a folder to search in first (Ctrl+B)")
		return
	}
	e.searchRootPath = root

	entry := widget.NewEntry()
	entry.SetPlaceHolder("Find in files")
	entry.OnSubmitted = func(string) { e.startFileSearch() }
	e.searchEntry = entry

	e.searchStatus = widget.NewLabel("in " + homePath(root))
	e.searchStatus.Truncation = fyne.TextTruncateEllipsis
	e.searchCase = widget.NewCheck("Match case", nil)
	e.searchRegex = widget.NewCheck("Regex", nil)

	e.searchHits = nil
	list := widget.NewList(
		func() int { return len(e.searchHits) },
		func() fyne.CanvasObject {
			l := widget.NewLabel("")
			l.Truncation = fyne.TextTruncateEllipsis
			l.TextStyle = fyne.TextStyle{Monospace: true}
			return l
		},
		func(i widget.ListItemID, o fyne.CanvasObject) {
			if l, ok := o.(*widget.Label); ok && i >= 0 && i < len(e.searchHits) {
				l.SetText(e.searchRowText(e.searchHits[i]))
			}
		},
	)
	list.HideSeparators = true
	list.OnSelected = func(i widget.ListItemID) {
		if i < 0 || int(i) >= len(e.searchHits) {
			return
		}
		h := e.searchHits[i]
		e.closeFileSearch()
		e.OpenPathAt(h.path, h.line, h.col)
	}
	e.searchList = list

	searchBtn := widget.NewButton("Search", e.startFileSearch)
	searchBtn.Importance = widget.HighImportance
	foot := container.NewHBox(layout.NewSpacer(), searchBtn)
	head := container.NewVBox(entry, container.NewHBox(e.searchCase, e.searchRegex), e.searchStatus)

	body := container.NewBorder(head, foot, nil, nil, list)
	d := dialog.NewCustom("Find in Files", "Close", body, e.win)
	d.Resize(fyne.NewSize(640, 460))
	e.searchDialog = d
	d.SetOnClosed(func() {
		e.searchSeq.Add(1) // abandon a walk in flight
		e.searchDialog = nil
		e.searchEntry = nil
		e.searchList = nil
		e.searchStatus = nil
		e.searchCase = nil
		e.searchRegex = nil
		e.searchHits = nil
		e.focusCode()
	})
	d.Show()
	e.win.Canvas().Focus(entry)
}

// searchRoot is the folder a search starts from: the one the tree shows, or else the
// folder of the file being edited. With neither there is nothing to search, and the
// caller says so rather than walking the home directory.
func (e *Editor) searchRoot() string {
	if e.filesRoot != "" {
		return e.filesRoot
	}
	if e.currentFile != "" {
		if dir := filepath.Dir(e.currentFile); dir != "." && dir != "" {
			return dir
		}
	}
	return ""
}

// startFileSearch begins a walk of the search root for the field's query, showing
// the hits as they arrive.
func (e *Editor) startFileSearch() {
	if e.searchEntry == nil || e.searchDialog == nil {
		return
	}
	root := e.searchRootPath
	query := strings.TrimSpace(e.searchEntry.Text)
	seq := e.searchSeq.Add(1)

	e.searchHits = nil
	if e.searchList != nil {
		e.searchList.UnselectAll()
		e.searchList.Refresh()
	}
	if query == "" {
		e.setSearchStatus("in " + homePath(root))
		return
	}
	opts := searchOpts{
		root:      root,
		query:     query,
		regex:     e.searchRegex != nil && e.searchRegex.Checked,
		matchCase: e.searchCase != nil && e.searchCase.Checked,
	}
	e.setSearchStatus("searching…")

	go func() {
		var pending []searchHit
		flush := func() {
			if len(pending) == 0 {
				return
			}
			batch := pending
			pending = nil
			fyne.Do(func() {
				if e.searchSeq.Load() != seq || e.searchDialog == nil {
					return
				}
				e.searchHits = append(e.searchHits, batch...)
				e.searchList.Refresh()
			})
		}
		files, hits, err := searchDir(opts, func(h searchHit) {
			pending = append(pending, h)
			if len(pending) >= searchUpdateEvery {
				flush()
			}
		}, func(files, hits int) {
			fyne.Do(func() {
				if e.searchSeq.Load() != seq || e.searchDialog == nil {
					return
				}
				e.setSearchStatus(fmt.Sprintf("searching… %s in %s", count(hits, "match", "matches"), count(files, "file", "files")))
			})
		}, func() bool { return e.searchSeq.Load() != seq })
		flush()

		fyne.Do(func() {
			if e.searchSeq.Load() != seq || e.searchDialog == nil {
				return
			}
			switch {
			case errors.Is(err, errSearchCancelled):
				e.setSearchStatus("cancelled")
			case err != nil:
				e.setSearchStatus(err.Error())
			case hits == 0:
				e.setSearchStatus("no matches in " + homePath(root))
			default:
				e.setSearchStatus(fmt.Sprintf("%s in %s", count(hits, "match", "matches"), count(files, "file", "files")))
			}
		})
	}()
}

// setSearchStatus writes to the dialog's status if it is still up.
func (e *Editor) setSearchStatus(s string) {
	if e.searchStatus != nil {
		e.searchStatus.SetText(s)
	}
}

// searchRowText is one result: where the line is, then the line itself.
func (e *Editor) searchRowText(h searchHit) string {
	where := h.path
	if rel, err := filepath.Rel(e.searchRootPath, h.path); err == nil {
		where = rel
	}
	return where + ":" + strconv.Itoa(h.line) + "   " + h.text
}

// closeFileSearch closes the search dialog, abandoning any walk it started.
func (e *Editor) closeFileSearch() {
	if e.searchDialog == nil {
		return
	}
	e.searchDialog.Hide() // runs SetOnClosed, which cancels and forgets
}

// count writes "1 file" and "3 files".
func count(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return strconv.Itoa(n) + " " + many
}
