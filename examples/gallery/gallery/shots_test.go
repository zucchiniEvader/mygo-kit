package gallery

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	kit "github.com/zucchiniEvader/mygo-kit"
)

var pages = []string{"buttons", "inputs", "selection", "chat", "questions", "table", "tree", "display", "empty", "overlays"}

func open(t *testing.T, design, page string, w, h float32, dark bool) (*App, *ui.Tester) {
	t.Helper()
	kit.Use(kit.Lookup(design))
	t.Cleanup(func() { kit.Use(nil) })
	a := New()
	if page != "" {
		a.Nav.Open(page)
	}
	tt := ui.NewTesterWith(a.View, w, h, ui.TesterOptions{Dark: dark})
	t.Cleanup(tt.Close)
	if design == "ios" {
		tt.SetInsets(59, 0, 34, 0)
	} else {
		tt.SetTitleBar(ui.TitleBar{Height: 52, Left: 78})
	}
	tt.Advance(time.Second)
	return a, tt
}

// TestPages makes every page in every design, light and dark, and tells of
// signals that a view reads without following them. With KIT_SHOTS, a
// folder, it writes them as pictures.
func TestPages(t *testing.T) {
	for _, design := range []string{"darwin", "ios", "windows", "android"} {
		w, h := float32(980), float32(640)
		if d := kit.Lookup(design); d.Touch {
			w, h = 402, 874
		}
		for _, dark := range []bool{false, true} {
			for _, page := range append([]string{""}, pages...) {
				name := design + "-" + page
				if dark {
					name += "-dark"
				}
				t.Run(name, func(t *testing.T) {
					_, tt := open(t, design, page, w, h, dark)
					if got := tt.Untracked(); len(got) > 0 {
						t.Errorf("untracked reads: %v", got)
					}
					shoot(t, tt, name)
				})
			}
		}
	}
}

// TestSettings shows the settings as their window does.
func TestSettings(t *testing.T) {
	for _, design := range []string{"darwin", "ios", "windows"} {
		for _, dark := range []bool{false, true} {
			name := design + "-settings"
			if dark {
				name += "-dark"
			}
			t.Run(name, func(t *testing.T) {
				kit.Use(kit.Lookup(design))
				t.Cleanup(func() { kit.Use(nil) })
				a := New()
				tt := ui.NewTesterWith(a.Settings.View, 560, 420, ui.TesterOptions{Dark: dark})
				t.Cleanup(tt.Close)
				tt.Advance(time.Second)
				if got := tt.Untracked(); len(got) > 0 {
					t.Errorf("untracked reads: %v", got)
				}
				shoot(t, tt, name)
			})
		}
	}
}

// TestLanguages has the kit say its own words in each language.
func TestLanguages(t *testing.T) {
	for tag, send := range map[string]string{"en": "Send", "zh-Hans": "发送", "zh-Hant": "傳送", "ja": "送信"} {
		t.Run(tag, func(t *testing.T) {
			_, tt := open(t, "darwin", "chat", 980, 640, false)
			tt.SetLocale(tag)
			tt.Advance(time.Second)
			if _, ok := tt.Find(send); !ok {
				t.Errorf("no %q", send)
			}
			tt.SetLocale("")
		})
	}
}

// TestOverlays opens what floats over the window, as TestPages the pages.
func TestOverlays(t *testing.T) {
	for _, design := range []string{"darwin", "ios", "windows", "android"} {
		w, h := float32(980), float32(640)
		if kit.Lookup(design).Touch {
			w, h = 402, 874
		}
		for _, dark := range []bool{false, true} {
			name := design + "-sheet"
			if dark {
				name += "-dark"
			}
			t.Run(name, func(t *testing.T) {
				a, tt := open(t, design, "overlays", w, h, dark)
				a.sheet.Set(true)
				tt.Advance(time.Second)
				if !tt.HasText("New Note") {
					t.Error("no sheet")
				}
				if got := tt.Untracked(); len(got) > 0 {
					t.Errorf("untracked reads: %v", got)
				}
				shoot(t, tt, name)
			})
		}
	}
}

// shoot writes the window as a picture into the folder KIT_SHOTS names.
func shoot(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	dir := os.Getenv("KIT_SHOTS")
	if dir == "" {
		return
	}
	tt.SetScale(2)
	tt.Advance(time.Second)
	f, err := os.Create(filepath.Join(dir, name+".png"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, tt.Image()); err != nil {
		t.Fatal(err)
	}
}
