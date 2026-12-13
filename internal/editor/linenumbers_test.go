package editor

import (
	"math"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
)

// gutterTexts is the visible line numbers, top to bottom.
func gutterTexts(v *codeView) []string {
	out := make([]string, 0, len(v.numTexts))
	for _, t := range v.numTexts {
		if t.Visible() {
			out = append(out, t.Text)
		}
	}
	return out
}

// pointAtCell builds a point over the text column cell of row.
func pointAtCell(v *codeView, row, cell int) fyne.Position {
	lineH, charW := v.metrics()
	return fyne.NewPos(v.textX()+float32(cell)*charW+charW/5, v.inset()+float32(row)*lineH+lineH/2)
}

// The gutter numbers the lines that are on screen, and the line the caret is on is
// drawn brighter than the rest.
func TestLineNumbersAreDrawn(t *testing.T) {
	e := newTestEditor(t)
	setBuffer(e, "one\ntwo\nthree\nfour")
	v := e.code
	v.render()

	if got, want := gutterTexts(v), []string{"1", "2", "3", "4"}; !sameStrings(got, want) {
		t.Fatalf("gutter = %v, want %v", got, want)
	}
	if len(v.numTexts) >= 2 {
		if v.numTexts[0].Color != v.numBright {
			t.Fatalf("the caret's line number is dim: %v", v.numTexts[0].Color)
		}
		if v.numTexts[1].Color != v.numDim {
			t.Fatalf("a line without the caret is bright: %v", v.numTexts[1].Color)
		}
	}
	// Off, the gutter is gone and the text starts at the widget's inset again.
	e.ToggleLineNumbers()
	if got := gutterTexts(v); len(got) != 0 {
		t.Fatalf("line numbers still drawn: %v", got)
	}
	if v.gutterWidth() != 0 {
		t.Fatalf("gutter width = %v with line numbers off", v.gutterWidth())
	}
	if v.textX() != v.inset() {
		t.Fatalf("text starts at %v, want the inset %v", v.textX(), v.inset())
	}
}

// The gutter is as wide as the widest number, so the numbers do not move as the file
// grows into another digit.
func TestLineNumberGutterWidens(t *testing.T) {
	e := newTestEditor(t)
	v := e.code

	setBuffer(e, "one\n")
	narrow := v.gutterWidth()
	digits := len(v.numTexts[0].Text) // "1"

	body := ""
	for i := 0; i < 20; i++ {
		body += "line\n"
	}
	setBuffer(e, body)
	wide := v.gutterWidth()
	if wide <= narrow {
		t.Fatalf("gutter is %v for 21 lines and %v for one (%d digits)", wide, narrow, digits)
	}
	if got, want := wide-narrow, v.charW(); got != want {
		t.Fatalf("a digit of width cost %v, want %v", got, want)
	}
	if got, want := v.textX()-v.inset(), wide; got != want {
		t.Fatalf("the text starts %v past the inset, want the gutter %v", got, want)
	}
}

// charW is the width of one character in the view's font.
func (v *codeView) charW() float32 {
	_, w := v.metrics()
	return w
}

// A click is measured from where the text starts, not from the window edge: the gutter
// must not move the caret by its own width.
func TestLineNumbersOffsetClicks(t *testing.T) {
	e := newTestEditor(t)
	setBuffer(e, "abcdef\nsecond\n")
	v := e.code
	v.render()

	at := pointAtCell(v, 0, 3)
	if got := v.posAtPoint(at); got.row != 0 || got.col != 3 {
		t.Fatalf("click over cell 3 = %d:%d, want 0:3", got.row, got.col)
	}
	v.setCaret(pos{row: 0, col: 3})
	v.render()
	want := float32(math.Round(float64(v.textX() + 3*v.charW())))
	if got := v.caretRect.Position().X; got != want {
		t.Fatalf("caret x = %v, want %v (inset %v + gutter %v)", got, want, v.inset(), v.gutterWidth())
	}
}

// Clicking a number picks the whole line, and dragging down the numbers picks several.
func TestLineNumbersSelectLines(t *testing.T) {
	e := newTestEditor(t)
	setBuffer(e, "one\ntwo\nthree\n")
	v := e.code
	v.render()

	lineH, _ := v.metrics()
	gutterX := v.inset() + 2
	tap := &fyne.PointEvent{}
	tap.Position = fyne.NewPos(gutterX, v.inset()+lineH*1.5)
	v.Tapped(tap)
	if row, col := caret(e); row != 1 || col != 3 {
		t.Fatalf("caret = %d:%d after clicking line 2, want 1:3 (the end of two)", row, col)
	}
	if !v.HasSelection() {
		t.Fatal("clicking a number selected nothing")
	}
	if from, _, _ := v.selRange(); from.row != 1 || from.col != 0 {
		t.Fatalf("selection starts at %d:%d, want 1:0", from.row, from.col)
	}

	// Dragging from the second number to the third selects both lines.
	down := &desktop.MouseEvent{}
	down.Position = fyne.NewPos(gutterX, v.inset()+lineH*1.5)
	v.MouseDown(down)
	drag := &fyne.DragEvent{}
	drag.Position = fyne.NewPos(gutterX, v.inset()+lineH*2.5)
	v.Dragged(drag)
	v.DragEnd()
	from, to, ok := v.selRange()
	if !ok {
		t.Fatal("dragging the numbers selected nothing")
	}
	if from.row != 1 || from.col != 0 || to.row != 2 || to.col != 5 {
		t.Fatalf("selection = %d:%d..%d:%d, want 1:0..2:5", from.row, from.col, to.row, to.col)
	}
	if v.HasSelection() && v.selectedText() != "two\nthree" {
		t.Fatalf("selected %q, want both lines", v.selectedText())
	}
}

// A wrapped line is numbered once, where it starts; the rows it continues onto are
// blank.
func TestLineNumbersOnWrappedLines(t *testing.T) {
	e := newTestEditor(t)
	setBuffer(e, "a line long enough to wrap several times over\nsecond\n")
	v := e.code
	charW := v.charW()
	v.Resize(fyne.NewSize(v.textX()+v.inset()+20*charW+v.barWidth(), 400))
	v.setWrap(true)
	v.render()

	if got := v.chunksOf(0); got < 2 {
		t.Fatalf("the first line takes %d rows, so nothing is wrapped", got)
	}
	// Three lines, the first of them wrapped over several visual rows: the wrapped
	// rows are not numbered, so there are as many numbers as lines.
	if rows := v.totalRows(); rows <= 3 {
		t.Fatalf("the first line only takes %d rows in all: nothing wrapped", rows)
	}
	if got, want := gutterTexts(v), []string{"1", "2", "3"}; !sameStrings(got, want) {
		t.Fatalf("numbers = %v, want %v (one per document line)", got, want)
	}
}

// The number column is chrome: the pointer over it is an arrow, not the text cursor.
func TestLineNumberCursorIsAnArrow(t *testing.T) {
	e := newTestEditor(t)
	setBuffer(e, "one\n")
	v := e.code
	v.setHover(fyne.NewPos(v.inset()+2, 5))
	if got := v.Cursor(); got != desktop.DefaultCursor {
		t.Fatalf("cursor over the numbers = %v, want the arrow", got)
	}
	v.setHover(fyne.NewPos(v.textX()+5, 5))
	if got := v.Cursor(); got != desktop.TextCursor {
		t.Fatalf("cursor over the text = %v, want the text cursor", got)
	}
}

// The choice is remembered across launches.
func TestLineNumbersAreRemembered(t *testing.T) {
	e := newTestEditor(t)
	e.ToggleLineNumbers() // off
	if e.lineNumbers {
		t.Fatal("line numbers did not turn off")
	}
	if e.lineNumbersItem != nil && e.lineNumbersItem.Checked {
		t.Fatal("the View entry still shows as checked")
	}

	second := New(e.app, e.win)
	second.BuildUI()
	if second.lineNumbers {
		t.Fatal("line numbers came back on after a restart")
	}
}
