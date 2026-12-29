package theme

import (
	"reflect"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	ftheme "fyne.io/fyne/v2/theme"
)

func TestNormalize(t *testing.T) {
	cases := map[string]string{
		NameLight:   NameLight,
		NameDark:    NameDark,
		"":          NameDark,
		"nonsense":  NameDark,
		"stargazer": NameDark,
		"starGAZEr": NameDark,
	}
	for in, want := range cases {
		if got := Normalize(in); got != want {
			t.Errorf("Normalize(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestNewThemes(t *testing.T) {
	if reflect.TypeOf(New(NameDark)) != reflect.TypeOf(ftheme.DarkTheme()) {
		t.Error("dark theme should be Fyne's stock dark theme")
	}
	if reflect.TypeOf(New(NameLight)) != reflect.TypeOf(ftheme.LightTheme()) {
		t.Error("light theme should be Fyne's stock light theme")
	}
}

func TestClampZoom(t *testing.T) {
	if got := clampZoom(0); got != ZoomMin {
		t.Errorf("clampZoom(0) = %v, want %v", got, ZoomMin)
	}
	if got := clampZoom(99); got != ZoomMax {
		t.Errorf("clampZoom(99) = %v, want %v", got, ZoomMax)
	}
	if got := clampZoom(1.5); got != 1.5 {
		t.Errorf("clampZoom(1.5) = %v, want 1.5", got)
	}
}

// Dialogs (Quick Open, the command palette and the rest) and tooltips fill with
// Fyne's overlay colour; it must follow Gaze's window background instead of the
// dark palette's blue-grey.
func TestOverlayColorFollowsWindowBackground(t *testing.T) {
	test.NewApp()
	for _, name := range Names {
		base := New(name)
		th := &scaleTheme{base: base, factor: 1}
		for _, v := range []fyne.ThemeVariant{ftheme.VariantLight, ftheme.VariantDark} {
			got := th.Color(ftheme.ColorNameOverlayBackground, v)
			want := base.Color(ftheme.ColorNameBackground, v)
			gr, gg, gb, ga := got.RGBA()
			wr, wg, wb, wa := want.RGBA()
			if gr != wr || gg != wg || gb != wb || ga != wa {
				t.Errorf("%s overlay = %v, want background %v", name, got, want)
			}
			if got := th.Color(ftheme.ColorNameInputBackground, v); got != base.Color(ftheme.ColorNameInputBackground, v) {
				t.Errorf("%s input background changed: %v", name, got)
			}
		}
	}
}

func TestZoomScalesTextOnly(t *testing.T) {
	base := New(NameDark)
	th := &scaleTheme{base: base, factor: 1.5}
	if got, want := th.Size(ftheme.SizeNameText), base.Size(ftheme.SizeNameText)*1.5; got != want {
		t.Errorf("text size = %v, want %v", got, want)
	}
	if got, want := th.Size(ftheme.SizeNamePadding), base.Size(ftheme.SizeNamePadding); got != want {
		t.Errorf("padding = %v, want %v", got, want)
	}
}
