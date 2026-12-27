package editor

import (
	"strings"

	"fyne.io/fyne/v2"
)

// The command palette is Quick Open over the menus: Ctrl+Shift+P, a few letters,
// Enter runs the command. The rows are read from the window's own menu bar, so a
// command added to a menu is in the palette without a second list to keep in step.

// CommandPalette shows the palette, or returns to it when it is already up.
func (e *Editor) CommandPalette() {
	e.palette.title = "Commands"
	e.palette.placeholder = "Type a command"
	e.palette.rows = e.commandRows
	e.palette.take = func(r pickRow) {
		if r.run != nil {
			r.run()
		}
	}
	e.palette.open(e)
}

// commandRows is every command the menus offer, in menu order. A child menu is
// flattened into its parent's rows when it holds commands (the language, line
// ending and encoding lists); one that holds files (Open Recent) is left out,
// since Quick Open is where files are searched for.
func (e *Editor) commandRows() []pickRow {
	m := e.win.MainMenu()
	if m == nil {
		return nil
	}
	var out []pickRow
	for _, menu := range m.Items {
		for _, it := range menu.Items {
			if it == nil || it.IsSeparator || it.Label == "" {
				continue
			}
			if it.ChildMenu != nil {
				if it.ChildMenu == e.recentMenu {
					continue
				}
				for _, sub := range it.ChildMenu.Items {
					if sub == nil || sub.IsSeparator || sub.Label == "" || sub.Action == nil {
						continue
					}
					out = append(out, pickRow{
						label:  it.Label + ": " + sub.Label,
						detail: menu.Label,
						run:    sub.Action,
					})
				}
				continue
			}
			if it.Action == nil {
				continue
			}
			out = append(out, pickRow{
				label:  it.Label,
				detail: shortcutText(it.Shortcut),
				run:    it.Action,
			})
		}
	}
	return out
}

// shortcutText writes a keyboard shortcut the way the menus do: Ctrl+Shift+P.
func shortcutText(sc fyne.Shortcut) string {
	ks, ok := sc.(fyne.KeyboardShortcut)
	if !ok {
		return ""
	}
	var parts []string
	if ks.Mod()&fyne.KeyModifierControl != 0 {
		parts = append(parts, "Ctrl")
	}
	if ks.Mod()&fyne.KeyModifierAlt != 0 {
		parts = append(parts, "Alt")
	}
	if ks.Mod()&fyne.KeyModifierShift != 0 {
		parts = append(parts, "Shift")
	}
	if ks.Mod()&fyne.KeyModifierSuper != 0 {
		parts = append(parts, "Meta")
	}
	parts = append(parts, string(ks.Key()))
	return strings.Join(parts, "+")
}
