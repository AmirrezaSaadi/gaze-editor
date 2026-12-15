package editor

import (
	"runtime"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
)

// heap is what the process is holding on to once the garbage is gone.
func heap() uint64 {
	runtime.GC()
	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return m.HeapAlloc
}

// Switching tabs repaints the chips; it must not rebuild them. A rebuild allocates
// a widget, a renderer and two text objects per chip, and Fyne keeps a renderer for
// every widget it has drawn, so an old chip's renderer stays in memory.
func TestSwitchingTabsKeepsTheChips(t *testing.T) {
	e := newTestEditor(t)
	for i := 0; i < 4; i++ {
		p := writeFile(t, "s"+string(rune('a'+i))+".txt", codeText(50))
		openFile(t, e, p)
	}
	before := append([]fyne.CanvasObject(nil), e.tabBox.Objects...)

	e.NextTab()
	e.NextTab()

	if len(e.tabBox.Objects) != len(before) {
		t.Fatalf("chips went from %d to %d", len(before), len(e.tabBox.Objects))
	}
	for i := range before {
		if before[i] != e.tabBox.Objects[i] {
			t.Fatalf("chip %d was rebuilt by a switch", i)
		}
	}
}

// Switching tabs two thousand times must not grow the heap. It used to add about
// 3 KB per switch, for the reason in the test above.
func TestTabSwitchesDoNotGrowTheHeap(t *testing.T) {
	e := newTestEditor(t)
	for i := 0; i < 4; i++ {
		p := writeFile(t, "s"+string(rune('a'+i))+".txt", codeText(200))
		openFile(t, e, p)
	}
	base := heap()
	for i := 0; i < 2000; i++ {
		e.activate(i % 4)
	}
	if grew := int64(heap()) - int64(base); grew > 2<<20 {
		t.Fatalf("2000 tab switches grew the heap by %d KB, want under 2 MB", grew>>10)
	}
}

// A theme change clears Fyne's font caches, and the text shaper has to let go of
// the fonts it made from the old ones. It did not, which cost about 4 MB a switch.
func TestThemeSwitchesDoNotRetainFonts(t *testing.T) {
	e := newTestEditor(t)
	setBuffer(e, codeText(100))
	e.code.render()
	base := heap()
	for i := 0; i < 20; i++ {
		e.themes.Toggle()
		e.code.render()
	}
	if grew := int64(heap()) - int64(base); grew > 8<<20 {
		t.Fatalf("20 theme switches grew the heap by %d KB, want under 8 MB", grew>>10)
	}
}

// Clicking around the text costs nothing: the view reuses its text objects and its
// selection rectangles rather than allocating per click.
func TestClicksDoNotGrowTheHeap(t *testing.T) {
	e := newTestEditor(t)
	setBuffer(e, codeText(200))
	v := e.code
	v.render()
	base := heap()
	lineH, charW := v.metrics()
	for n := 0; n < 500; n++ {
		p := fyne.NewPos(v.textX()+float32(n%30)*charW+2, v.inset()+float32(n%15)*lineH+lineH/2)
		v.MouseDown(&desktop.MouseEvent{PointEvent: fyne.PointEvent{Position: p}})
		v.MouseUp(&desktop.MouseEvent{PointEvent: fyne.PointEvent{Position: p}})
		v.render()
	}
	if grew := int64(heap()) - int64(base); grew > 2<<20 {
		t.Fatalf("500 clicks grew the heap by %d KB, want under 2 MB", grew>>10)
	}
}
