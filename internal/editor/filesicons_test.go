package editor

import (
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
)

// Every extension family gets its own icon and everything unknown gets the plain
// file one.
func TestFileIconKinds(t *testing.T) {
	cases := []struct {
		name string
		want fileIconKind
	}{
		{"main.go", iconGo},
		{"script.py", iconPython},
		{"App.tsx", iconTS},
		{"app.js", iconJS},
		{"lib.rs", iconRust},
		{"util.c", iconC},
		{"util.h", iconC},
		{"engine.cpp", iconCPP},
		{"engine.hpp", iconCPP},
		{"Program.cs", iconCSharp},
		{"Main.java", iconJava},
		{"app.rb", iconRuby},
		{"index.php", iconPHP},
		{"View.swift", iconSwift},
		{"Main.kt", iconKotlin},
		{"init.lua", iconLua},
		{"main.dart", iconDart},
		{"index.html", iconHTML},
		{"style.css", iconCSS},
		{"style.scss", iconSass},
		{"App.vue", iconVue},
		{"App.svelte", iconSvelte},
		{"Main.hs", iconHaskell},
		{"main.zig", iconZig},
		{"Main.scala", iconScala},
		{"notes.md", iconMarkdown},
		{"README.md", iconMarkdown},
		{"run.sh", iconShell},
		{"run.ps1", iconTerminal},
		{"LICENSE", iconText},
		{"todo.txt", iconText},
		{"go.mod", iconData},
		{"config.yaml", iconData},
		{"data.json", iconData},
		{"Makefile", iconBuild},
		{"Dockerfile", iconDocker},
		{"photo.PNG", iconImage},
		{"chart.svg", iconImage},
		{"rows.csv", iconTable},
		{"mystery.bin", iconFile},
		{"noext", iconFile},
	}
	for _, c := range cases {
		if got := fileIconForName(c.name); got != c.want {
			t.Errorf("icon for %q = %v, want %v", c.name, got, c.want)
		}
	}
}

// The tree classifies folders as folders and files by their name.
func TestFilesIconKindFromNode(t *testing.T) {
	if got := filesIconKind(filesDirNode + "/tmp/src"); got != iconFolder {
		t.Fatalf("folder icon = %v, want iconFolder", got)
	}
	if got := filesIconKind(filesFileNode + "/tmp/src/main.go"); got != iconGo {
		t.Fatalf("file icon = %v, want iconGo", got)
	}
}

// Every kind has a distinct SVG resource, in the one theme colour, so the tree
// stays monochrome and follows the active theme.
func TestFilesIconResourcesAreDistinctAndThemed(t *testing.T) {
	if iconColor != theme.ColorNamePlaceHolder {
		t.Fatalf("icon colour = %v, want the placeholder colour", iconColor)
	}
	seen := map[string]fileIconKind{}
	for _, kind := range allIconKinds {
		res := filesIconResource(kind)
		if !strings.HasSuffix(res.Name(), ".svg") || len(res.Content()) == 0 {
			t.Fatalf("kind %v has no SVG resource (%q)", kind, res.Name())
		}
		if _, ok := res.(*theme.ThemedResource); !ok {
			t.Fatalf("kind %v is not a themed resource", kind)
		}
		if other, dup := seen[res.Name()]; dup && other != kind {
			t.Fatalf("kinds %v and %v share %q", other, kind, res.Name())
		}
		seen[res.Name()] = kind
	}
}

// A row shows the icon for its entry and its name, and the label keeps its room.
func TestFilesRowShowsIconAndName(t *testing.T) {
	e := newTestEditor(t)
	row := e.filesCreate(true).(*fyne.Container)
	icon := filesRowIcon(row)
	var name *filesName
	for _, child := range row.Objects {
		if n, ok := child.(*filesName); ok {
			name = n
		}
	}
	if icon == nil || name == nil {
		t.Fatalf("row children = %T, want an icon and a name", row.Objects)
	}
	e.filesUpdate(filesFileNode+"/tmp/src/main.go", false, row)
	if got, want := icon.Resource, filesIconResource(iconGo); got != want {
		t.Fatalf("icon = %v, want the Go icon", got)
	}
	if name.Text() != "main.go" {
		t.Fatalf("name = %q, want main.go", name.Text())
	}
	e.filesUpdate(filesDirNode+"/tmp/src", true, row)
	if got, want := icon.Resource, filesIconResource(iconFolder); got != want {
		t.Fatalf("folder icon = %v, want the folder icon", got)
	}
}

// The icon sits on the row's middle line, whatever height the row is given, so it
// lines up with the tree's arrow and the name.
func TestFilesRowIconIsCentred(t *testing.T) {
	row := newFilesRow(nil)
	row.Resize(fyne.NewSize(180, 30))
	var icon *fyne.Container
	for _, child := range row.Objects {
		if c, ok := child.(*fyne.Container); ok {
			icon = c
		}
	}
	if icon == nil || filesRowIcon(icon) == nil {
		t.Fatalf("row has no icon box: %#v", row.Objects)
	}
	// centre layout: child is (height-16)/2 from the top
	inner := icon.Objects[0]
	if got, want := inner.Position().Y, float32((30-filesIconSize)/2); got != want {
		t.Fatalf("icon y = %v, want %v", got, want)
	}
}

// A row is one inline icon tall - the band the tree's arrow is drawn in - so the
// arrow, the icon and the name share the row's middle line.
func TestFilesRowIsOneIconTall(t *testing.T) {
	row := newFilesRow(nil)
	if got, want := row.MinSize().Height, theme.Size(theme.SizeNameInlineIcon); got != want {
		t.Fatalf("row height = %v, want the inline icon size %v", got, want)
	}
	name := newFilesName(nil)
	if got, want := name.MinSize().Height, theme.Size(theme.SizeNameInlineIcon); got != want {
		t.Fatalf("name height = %v, want %v", got, want)
	}
}

// A name longer than its row is cut with an ellipsis rather than running over the
// next column or the scrollbar.
func TestFilesNameEllipsises(t *testing.T) {
	name := newFilesName(nil)
	name.SetText("a_rather_long_file_name_that_will_not_fit_the_sidebar.go")
	renderer := test.WidgetRenderer(name).(*filesNameRenderer)
	name.Resize(fyne.NewSize(80, theme.Size(theme.SizeNameInlineIcon)))
	renderer.Layout(fyne.NewSize(80, theme.Size(theme.SizeNameInlineIcon)))
	if got := renderer.label.Text; !strings.HasSuffix(got, "…") || strings.Contains(got, "will_not_fit") {
		t.Fatalf("truncated name = %q, want an ellipsis", got)
	}
}
