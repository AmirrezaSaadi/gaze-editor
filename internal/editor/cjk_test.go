package editor

import (
	"math"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
)

// The grid the editor draws in assumes one cell per character. An input method
// produces characters that are twice as wide (CJK) or none at all (combining
// marks), so the width of a rune has to be counted rather than presumed.

func TestRuneCells(t *testing.T) {
	cases := []struct {
		r    rune
		want int
	}{
		{'a', 1}, {' ', 1}, {'~', 1}, {'\u00e9', 1},
		{'你', 2}, {'あ', 2}, {'한', 2}, {'Ａ', 2}, {'。', 2}, {'，', 2}, {'　', 2},
		{'\u0301', 0}, {'\u20e3', 0}, {'\u200b', 0}, {'\ufeff', 0}, {'\ufe0f', 0},
		{'α', 1}, // ambiguous width: narrow, as it is in a code editor
	}
	for _, c := range cases {
		if got := runeCells(c.r); got != c.want {
			t.Errorf("runeCells(%U) = %d, want %d", c.r, got, c.want)
		}
	}
}

func TestCJKCellGeometry(t *testing.T) {
	e := newTestEditor(t)
	const line = "a你b，c\u0301d"
	setBuffer(e, line+"\n")
	v := e.code

	// a=1 你=2 b=1 ，=2 c=1 ◌́=0 d=1
	if got, want := v.cellsOf(0), 8; got != want {
		t.Fatalf("cellsOf = %d, want %d", got, want)
	}
	// Every cell boundary maps back to a rune column drawn at that same boundary,
	// which is what makes the caret and the selection land on glyph edges.
	for _, col := range []int{0, 1, 2, 3, 4, 5, 6, 7} {
		cell := v.cellOf(pos{row: 0, col: col})
		if got := v.colAtCell(0, cell); got < col {
			t.Fatalf("colAtCell(cellOf(%d)) = %d, want at least %d", col, got, col)
		}
		if back := v.cellOf(pos{row: 0, col: v.colAtCell(0, cell)}); back != cell {
			t.Fatalf("cell %d came back as %d", cell, back)
		}
	}
	// A click in the left half of a wide character stays before it, the right half
	// snaps past it.
	if got := v.colAtCell(0, 1); got != 1 {
		t.Errorf("click on the left half of 你 = col %d, want 1", got)
	}
	if got := v.colAtCell(0, 2); got != 2 {
		t.Errorf("click on the right half of 你 = col %d, want 2", got)
	}
}

func TestCJKCaretAndSelectionDraw(t *testing.T) {
	e := newTestEditor(t)
	setBuffer(e, "你好世界 hello\n")
	v := e.code
	v.setCaret(pos{row: 0, col: 2}) // after 你好: cell 4
	_, charW := v.metrics()
	inset := v.textX() // the text starts after the gutter of line numbers
	v.render()

	// The caret sits on the whole pixel nearest the cell boundary, so that its
	// weight does not change from column to column.
	wantX := math.Round(float64(inset + 4*charW))
	if got := float64(v.caretRect.Position().X); got != wantX {
		t.Errorf("caret x = %v, want %v (after two wide characters)", got, wantX)
	}
	// Selecting "好世" covers cells 2..6 and starts where 好 starts.
	v.anchor = pos{row: 0, col: 1}
	v.caret = pos{row: 0, col: 3}
	v.render()
	var shown int
	for _, s := range v.sels {
		if !s.Visible() {
			continue
		}
		shown++
		if got := s.Position().X; !nearly(got, inset+2*charW) {
			t.Errorf("selection x = %v, want %v", got, inset+2*charW)
		}
		if got := s.Size().Width; !nearly(got, 4*charW) {
			t.Errorf("selection width = %v, want %v (two wide characters)", got, 4*charW)
		}
	}
	if shown != 1 {
		t.Fatalf("%d selection rectangles shown, want 1", shown)
	}
}

// A wrapped row breaks on cell count, so a line of CJK takes twice the rows a
// line of the same number of letters would.
func TestCJKWrap(t *testing.T) {
	e := newTestEditor(t)
	setBuffer(e, strings.Repeat("あ", 10)+"\n")
	v := e.code
	if got := v.scanCells(strings.Repeat("あ", 10), 8, nil); got != 3 {
		t.Fatalf("a 20-cell line wrapped at 8 cells takes %d rows, want 3", got)
	}
	// The same line in a widget only eight cells wide wraps at those cells, so the
	// index the caret scrolls by agrees with the arithmetic.
	charW := mustCharW(v)
	// Give the widget itself exactly eight cells of text beside the scrollbar,
	// rather than trusting the window's chrome to add up to that.
	v.Resize(fyne.NewSize(v.textX()+v.inset()+v.barWidth()+8*charW+charW/2, 400))
	if got := v.wrapCells(); got != 8 {
		t.Fatalf("wrap width = %d cells, want 8", got)
	}
	v.setWrap(true)
	starts := v.wrapStarts(0)
	want := []int{0, 8, 16}
	if len(starts) != len(want) {
		t.Fatalf("wrap starts = %v, want %v", starts, want)
	}
	for i := range want {
		if starts[i] != want[i] {
			t.Fatalf("wrap starts = %v, want %v", starts, want)
		}
	}
	if got := v.chunksOf(0); got != 3 {
		t.Fatalf("chunksOf = %d, want 3", got)
	}
	// Keyboard movement to the third row lands on the last character: the first two
	// visual rows hold four CJK characters each.
	row, chunk := v.rowOf(2)
	if row != 0 || chunk != 2 {
		t.Fatalf("visual row 2 = %d:%d, want 0:2", row, chunk)
	}
	if col := v.colAtCell(0, starts[2]); col != 8 {
		t.Fatalf("the start of the third row is column %d, want 8", col)
	}
}

// A committed composition types the runes it was composed of, and undoes as the
// single edit it was.
func TestIMECommit(t *testing.T) {
	e := newTestEditor(t)
	v := e.code
	v.insertText("日本語") // what the input method hands over once it commits
	if got := bufferText(e); got != "日本語" {
		t.Fatalf("buffer = %q, want 日本語", got)
	}
	if len(v.undo) != 1 {
		t.Fatalf("one commit took %d undo steps, want 1", len(v.undo))
	}
	v.Undo()
	if got := bufferText(e); got != "" {
		t.Fatalf("buffer = %q after undo, want empty", got)
	}
	// The committed runes can also arrive one at a time; they are still typed
	// text and still coalesce.
	text := "中文"
	for _, r := range text {
		v.TypedRune(r)
	}
	if got := bufferText(e); got != text {
		t.Fatalf("buffer = %q after typing runes, want %q", got, text)
	}
	if len(v.undo) > 2 {
		t.Errorf("%d undo steps for %q typed rune by rune", len(v.undo), text)
	}
}

// A control code from an input method is not text, and a NUL in the buffer would
// make the file binary to every other program.
func TestTypedRuneIgnoresControlCodes(t *testing.T) {
	e := newTestEditor(t)
	v := e.code
	for _, r := range []rune{0, 0x01, 0x1b, 0x7f} {
		v.TypedRune(r)
	}
	if got := bufferText(e); got != "" {
		t.Fatalf("buffer = %q after control codes, want empty", got)
	}
	v.TypedRune('\t')
	if got := bufferText(e); got != "\t" {
		t.Fatalf("buffer = %q after a tab, want a tab", got)
	}
}

// Word movement stops at CJK punctuation instead of running to the end of the
// paragraph.
func TestCJKWordEdge(t *testing.T) {
	e := newTestEditor(t)
	setBuffer(e, "日本語。text\n")
	v := e.code
	v.setCaret(pos{row: 0, col: 0})
	v.wordEdge(1, false)
	if row, col := caret(e); row != 0 || col != 4 {
		t.Fatalf("caret = %d:%d after Ctrl+Right, want 0:4 (start of text)", row, col)
	}
	v.wordEdge(1, false)
	if row, col := caret(e); row != 0 || col != 8 {
		t.Fatalf("caret = %d:%d after a second Ctrl+Right, want 0:8 (end of text)", row, col)
	}
	// Back again: from the end of the ASCII word to the start of the CJK one, over
	// the punctuation in between.
	v.setCaret(pos{row: 0, col: 8})
	v.wordEdge(-1, false)
	v.wordEdge(-1, false)
	if row, col := caret(e); row != 0 || col != 0 {
		t.Fatalf("caret = %d:%d after two Ctrl+Left, want 0:0", row, col)
	}
}

func mustCharW(v *codeView) float32 {
	_, w := v.metrics()
	return w
}

func nearly(a, b float32) bool {
	d := a - b
	return d < 0.01 && d > -0.01
}

// The syntax palette follows the theme Gaze chose, not the operating system's
// preference: Settings().ThemeVariant() reports the system, so a light theme on a
// dark-mode desktop used to draw pale text on a pale page.
func TestPaletteFollowsTheTheme(t *testing.T) {
	e := newTestEditor(t)
	e.SetTheme("light")
	if got := e.code.palette[stylePlain]; got.R > 0x80 {
		t.Fatalf("plain text in the light theme = %v, want a dark colour", got)
	}
	e.SetTheme("dark")
	if got := e.code.palette[stylePlain]; got.R < 0x80 {
		t.Fatalf("plain text in the dark theme = %v, want a light colour", got)
	}
}
