package editor

import "fyne.io/fyne/v2"

// eolChoices and encChoices are the line-ending and encoding options offered in
// the File menu, in menu order.
var eolChoices = []struct{ name, label string }{
	{eolLF, "LF (Unix)"},
	{eolCRLF, "CRLF (Windows)"},
	{eolCR, "CR (Old Mac)"},
}

var encChoices = []struct{ name, label string }{
	{encUTF8, "UTF-8"},
	{encUTF8BOM, "UTF-8 BOM"},
	{encUTF16LE, "UTF-16 LE"},
	{encUTF16BE, "UTF-16 BE"},
}

// buildFormatMenus builds the Line Endings and Encoding submenus of the File menu.
func (e *Editor) buildFormatMenus() (*fyne.MenuItem, *fyne.MenuItem) {
	e.eolItems = make(map[string]*fyne.MenuItem, len(eolChoices))
	eolItems := make([]*fyne.MenuItem, 0, len(eolChoices))
	for _, c := range eolChoices {
		name := c.name
		it := fyne.NewMenuItem(c.label, func() { e.SetEOL(name) })
		e.eolItems[name] = it
		eolItems = append(eolItems, it)
	}
	eolItem := fyne.NewMenuItem("Line Endings", nil)
	eolItem.ChildMenu = fyne.NewMenu("Line Endings", eolItems...)

	e.encItems = make(map[string]*fyne.MenuItem, len(encChoices))
	encItems := make([]*fyne.MenuItem, 0, len(encChoices))
	for _, c := range encChoices {
		name := c.name
		it := fyne.NewMenuItem(c.label, func() { e.SetEncoding(name) })
		e.encItems[name] = it
		encItems = append(encItems, it)
	}
	encItem := fyne.NewMenuItem("Encoding", nil)
	encItem.ChildMenu = fyne.NewMenu("Encoding", encItems...)
	return eolItem, encItem
}

// validEOL reports whether name is a line-ending convention Gaze can write.
func validEOL(name string) bool {
	switch name {
	case eolLF, eolCRLF, eolCR:
		return true
	}
	return false
}

// validEncoding reports whether name is an encoding Gaze can write.
func validEncoding(name string) bool {
	switch name {
	case encUTF8, encUTF8BOM, encUTF16LE, encUTF16BE:
		return true
	}
	return false
}

// encodingName is the active buffer's encoding, with plain UTF-8 as the default.
func (e *Editor) encodingName() string {
	if e.enc == "" {
		return encUTF8
	}
	return e.enc
}

// SetEOL changes the line-ending convention the active buffer is saved with. The
// file on disk still has the old convention, so the buffer becomes dirty.
func (e *Editor) SetEOL(eol string) {
	if !validEOL(eol) {
		return
	}
	if e.eolLabel() == eol {
		e.setStatus("line endings: " + eol)
		return
	}
	e.eol = eol
	if e.active >= 0 && e.active < len(e.tabs) {
		e.tabs[e.active].eol = eol
	}
	e.markFormatDirty()
	e.setStatus("line endings: " + eol + " — save to apply")
}

// SetEncoding changes the encoding the active buffer is saved in. The file on
// disk is still in the old encoding, so the buffer becomes dirty.
func (e *Editor) SetEncoding(enc string) {
	if !validEncoding(enc) {
		return
	}
	if e.encodingName() == enc {
		e.setStatus("encoding: " + enc)
		return
	}
	e.enc = enc
	if e.active >= 0 && e.active < len(e.tabs) {
		e.tabs[e.active].enc = enc
	}
	e.markFormatDirty()
	e.setStatus("encoding: " + enc + " — save to apply")
}

// markFormatDirty records that the buffer will be written differently from what
// is on disk, and refreshes everything that shows it.
func (e *Editor) markFormatDirty() {
	e.dirty = true
	if e.active >= 0 && e.active < len(e.tabs) {
		e.tabs[e.active].dirty = true
	}
	e.syncFormatMenu()
	e.refreshChrome()
	e.refreshChips()
	e.maybeAutosave()
}

// syncFormatMenu puts the checkmarks on the format the active buffer will be
// saved in.
func (e *Editor) syncFormatMenu() {
	if e.eolItems == nil {
		return
	}
	eol := e.eolLabel()
	for name, it := range e.eolItems {
		it.Checked = name == eol
	}
	enc := e.encodingName()
	for name, it := range e.encItems {
		it.Checked = name == enc
	}
	if menu := e.win.MainMenu(); menu != nil {
		menu.Refresh()
	}
}
