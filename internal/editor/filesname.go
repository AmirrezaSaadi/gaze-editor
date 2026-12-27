package editor

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// filesName is the monospaced name in a tree row. A widget.Label would do the
// text just as well, but its minimum height carries two rows of padding, which
// makes the row taller than the tree's own arrow: the arrow is laid out in the
// top icon-size band of the row and ends up higher than the name and the file's
// icon. Drawing the text directly keeps the row one inline-icon tall, so the
// arrow, the icon and the name share one middle line.
type filesName struct {
	widget.BaseWidget
	ed   *Editor
	text string
}

func newFilesName(ed *Editor) *filesName {
	f := &filesName{ed: ed}
	f.ExtendBaseWidget(f)
	return f
}

// SetText names the row.
func (f *filesName) SetText(s string) {
	if f.text == s {
		return
	}
	f.text = s
	f.Refresh()
}

// Text is what the row shows (the untruncated name).
func (f *filesName) Text() string { return f.text }

func (f *filesName) CreateRenderer() fyne.WidgetRenderer {
	r := &filesNameRenderer{name: f, label: canvas.NewText(f.text, theme.ForegroundColor())}
	r.label.TextStyle = fyne.TextStyle{Monospace: true}
	r.label.TextSize = theme.TextSize()
	r.Refresh()
	return r
}

type filesNameRenderer struct {
	name  *filesName
	label *canvas.Text
}

func (r *filesNameRenderer) Layout(size fyne.Size) {
	r.fit(size.Width)
	r.label.Resize(r.label.MinSize())
	r.label.Move(fyne.NewPos(0, (size.Height-r.label.MinSize().Height)/2))
}

// MinSize is the full name's width and one inline icon's height: the height the
// tree's arrow occupies, which keeps the row compact and the icons on one line.
func (r *filesNameRenderer) MinSize() fyne.Size {
	th := r.name.Theme()
	w := fyne.MeasureText(r.name.text, theme.TextSize(), fyne.TextStyle{Monospace: true}).Width
	return fyne.NewSize(w, th.Size(theme.SizeNameInlineIcon))
}

func (r *filesNameRenderer) Refresh() {
	th := r.name.Theme()
	r.label.TextSize = th.Size(theme.SizeNameText)
	r.label.Color = th.Color(theme.ColorNameForeground, variantOf(r.name.ed))
	r.label.Refresh()
}

func (r *filesNameRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.label}
}

func (r *filesNameRenderer) Destroy() {}

// fit shortens the name with an ellipsis when it does not fit the row.
func (r *filesNameRenderer) fit(width float32) {
	size, style := r.label.TextSize, r.label.TextStyle
	text := r.name.text
	if width <= 0 || fyne.MeasureText(text, size, style).Width <= width {
		r.label.Text = text
		return
	}
	runes := []rune(text)
	for len(runes) > 0 {
		runes = runes[:len(runes)-1]
		cand := string(runes) + "…"
		if fyne.MeasureText(cand, size, style).Width <= width {
			if r.label.Text != cand {
				r.label.Text = cand
				r.label.Refresh()
			}
			return
		}
	}
	if r.label.Text != "" {
		r.label.Text = ""
		r.label.Refresh()
	}
}
