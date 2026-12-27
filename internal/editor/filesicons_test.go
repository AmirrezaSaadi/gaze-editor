package editor

import (
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// Every extension family gets its own icon and everything unknown gets the plain
// file one.
func TestFileIconKinds(t *testing.T) {
	cases := []struct {
		name string
		want fileIconKind
	}{
		{"main.go", iconCode},
		{"App.tsx", iconCode},
		{"style.css", iconCode},
		{"notes.md", iconText},
		{"README.md", iconText},
		{"LICENSE", iconText},
		{"todo.txt", iconText},
		{"go.mod", iconData},
		{"config.yaml", iconData},
		{"data.json", iconData},
		{"run.sh", iconTerminal},
		{"Makefile", iconBuild},
		{"Dockerfile", iconBuild},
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
	if got := filesIconKind(filesFileNode + "/tmp/src/main.go"); got != iconCode {
		t.Fatalf("file icon = %v, want iconCode", got)
	}
}

// Every kind has a distinct SVG resource, themed so it follows the active theme.
func TestFilesIconResourcesAreDistinctAndThemed(t *testing.T) {
	seen := map[string]fileIconKind{}
	for kind := iconFile; kind <= iconBuild; kind++ {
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
	var icon *widget.Icon
	var label *widget.Label
	for _, child := range row.Objects {
		switch c := child.(type) {
		case *fyne.Container:
			for _, inner := range c.Objects {
				if ic, ok := inner.(*widget.Icon); ok {
					icon = ic
				}
			}
		case *widget.Label:
			label = c
		}
	}
	if icon == nil || label == nil {
		t.Fatalf("row children = %T, want an icon and a label", row.Objects)
	}
	e.filesUpdate(filesFileNode+"/tmp/src/main.go", false, row)
	if got, want := icon.Resource, filesIconResource(iconCode); got != want {
		t.Fatalf("icon = %v, want the code icon", got)
	}
	if label.Text != "main.go" {
		t.Fatalf("label = %q, want main.go", label.Text)
	}
	e.filesUpdate(filesDirNode+"/tmp/src", true, row)
	if got, want := icon.Resource, filesIconResource(iconFolder); got != want {
		t.Fatalf("folder icon = %v, want the folder icon", got)
	}
}
