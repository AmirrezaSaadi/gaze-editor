package editor

import (
	"path/filepath"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"
)

// A tab bar that appears while the sidebar is open used to keep the size it had when
// it was hidden - zero width - so the chips were drawn on top of each other until
// something resized the window. Showing the bar now lays the window out again.
func TestTabBarLaysOutWhenItAppears(t *testing.T) {
	e := newTestEditor(t)
	e.win.Resize(fyne.NewSize(700, 400))
	e.win.Content().Resize(fyne.NewSize(700, 400))
	dir := t.TempDir()
	writeFiles(t, dir, "one.txt", "two.txt", "three.txt", "four.txt")

	e.SetFiles(true) // the text is narrower than the window from here on
	for _, name := range []string{"one.txt", "two.txt", "three.txt", "four.txt"} {
		e.OpenPath(filepath.Join(dir, name))
	}

	// A zero or negative width is what the chips were laid out at before the fix.
	if w := e.tabStrip.Size().Width; w <= 0 {
		t.Fatalf("the tab strip is %v wide", w)
	}
	if h := e.tabStrip.Size().Height; h <= 0 {
		t.Fatalf("the tab strip is %v tall", h)
	}
	chips := e.tabBox.Objects
	if len(chips) != 4 {
		t.Fatalf("%d chips, want 4", len(chips))
	}
	for i := 1; i < len(chips); i++ {
		prev, cur := chips[i-1], chips[i]
		if cur.Position().X < prev.Position().X+prev.Size().Width-0.5 {
			t.Fatalf("chip %d at x=%v overlaps chip %d, which ends at %v",
				i, cur.Position().X, i-1, prev.Position().X+prev.Size().Width)
		}
	}
}

// A chip draws its name centred on its own measured height: the name and the cross
// used to be positioned from one guessed line height, at two different text sizes, so
// some chips looked high and some low.
func TestTabChipTextIsCentred(t *testing.T) {
	e := newTestEditor(t)
	dir := t.TempDir()
	writeFiles(t, dir, "one.txt", "two.txt")
	e.OpenPath(filepath.Join(dir, "one.txt"))
	e.OpenPath(filepath.Join(dir, "two.txt"))
	e.win.Resize(fyne.NewSize(700, 400))
	e.win.Content().Resize(fyne.NewSize(700, 400))
	e.code.render()

	for _, o := range e.tabBox.Objects {
		c, ok := o.(*tabChip)
		if !ok {
			continue
		}
		objs := test.WidgetRenderer(c).Objects()
		label, cross := objs[1].(*canvas.Text), objs[3].(*canvas.Text)
		for name, tx := range map[string]*canvas.Text{"label": label, "cross": cross} {
			if !tx.Visible() {
				continue
			}
			middle := tx.Position().Y + tx.MinSize().Height/2
			if d := middle - c.Size().Height/2; d > 0.5 || d < -0.5 {
				t.Errorf("%s of chip %q sits at %v, %v off the middle of %v",
					name, c.labelText(), middle, d, c.Size().Height)
			}
		}
	}
}

// The tab bar is the chips and nothing else: the toolbar already has a new-file
// button, and a second one beside the tabs only crowded them.
func TestTabBarIsOnlyTheChips(t *testing.T) {
	e := newTestEditor(t)
	dir := t.TempDir()
	writeFiles(t, dir, "a.txt", "b.txt")
	e.OpenPath(filepath.Join(dir, "a.txt"))
	e.OpenPath(filepath.Join(dir, "b.txt"))
	e.win.Resize(fyne.NewSize(700, 400))
	e.win.Content().Resize(fyne.NewSize(700, 400))

	if got, want := e.tabStrip.Size().Width, e.tabBar.Size().Width; got != want {
		t.Fatalf("the chips have %v of a %v wide bar: something else is in the row", got, want)
	}
	if got, want := e.tabBar.MinSize().Height, tabStripHeight(); got != want {
		t.Fatalf("the bar is %v tall, want %v", got, want)
	}
}

// A chip shortens a long name to keep the bar readable, so hovering it says the whole
// thing, and where the file lives.
func TestTabChipTipNamesTheBuffer(t *testing.T) {
	e := newTestEditor(t)
	dir := t.TempDir()
	const long = "a_rather_long_file_name_here.go"
	writeFiles(t, dir, long)
	e.OpenPath(filepath.Join(dir, long))

	chip := e.tabBox.Objects[0].(*tabChip)
	ev := &desktop.MouseEvent{}
	ev.AbsolutePosition = fyne.NewPos(30, 20)
	chip.MouseIn(ev)
	if !e.tipLayer.Visible() {
		t.Fatal("hovering a chip showed nothing")
	}
	if got := e.tipText.Text; !strings.Contains(got, long) {
		t.Fatalf("tip = %q, want the whole name", got)
	}
	if got := e.tipText.Text; !strings.Contains(got, dir) {
		t.Fatalf("tip = %q, want the folder it lives in", got)
	}
	chip.MouseOut()
	if e.tipLayer.Visible() {
		t.Fatal("the tip stayed after the pointer left the chip")
	}
}
