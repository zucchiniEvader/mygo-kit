package gallery

import (
	"fmt"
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
	if kit.Current().Touch {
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
					if got := tt.StaticEffects(); len(got) > 0 {
						t.Errorf("effects without dependencies: %v", got)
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

// BenchmarkSelectionPage includes app state, a new test window, its first
// frame and teardown. It excludes process launch and rasterization.
func BenchmarkSelectionPage(b *testing.B) {
	for _, design := range []string{"darwin", "ios"} {
		b.Run(design, func(b *testing.B) {
			kit.Use(kit.Lookup(design))
			b.Cleanup(func() { kit.Use(nil) })
			w, h := float32(980), float32(640)
			if kit.Current().Touch {
				w, h = 402, 874
			}
			b.ReportAllocs()
			for b.Loop() {
				a := New()
				a.Nav.Open("selection")
				tt := ui.NewTester(a.View, w, h)
				tt.Close()
			}
		})
	}
}

// TestLargeText exercises live changes of text scale and window width,
// including the narrowest form with a trailing control.
func TestLargeText(t *testing.T) {
	for _, page := range []string{"buttons", "selection", "inputs", "sheet"} {
		t.Run(page, func(t *testing.T) {
			id := page
			if id == "sheet" {
				id = "overlays"
			}
			a, tt := open(t, "ios", id, 402, 874, false)
			if page == "sheet" {
				a.sheet.Set(true)
			}
			tt.SetPreferences(ui.Preferences{TextScale: 3.12})
			for _, w := range []float32{402, 320} {
				tt.Resize(w, 874)
				tt.Advance(time.Second)
				if page == "selection" {
					r, ok := tt.Find("Icons")
					if !ok {
						t.Fatal("missing first segment")
					}
					tt.Scroll(ui.Point{X: w / 2, Y: 350}, 0, r.Y-230)
					tt.Advance(time.Second)
				}
				checks := map[string][]string{
					"buttons": {"Prominent", "Bordered"}, "selection": {"Icons", "List", "Columns"},
					"sheet": {"Cancel", "Done", "Name"}, "inputs": {"Search", "Name", "Password"},
				}
				for _, label := range checks[page] {
					r, ok := tt.Find(label)
					if !ok || r.H < 45 || r.X < 0 || r.X+r.W > w || r.Y < 0 || r.Y+r.H > 874 {
						t.Errorf("%s bounds %v at %v", label, r, w)
					}
				}
				if page == "selection" {
					tt.Advance(time.Second)
					if err := tt.Click("Columns"); err != nil || a.view.Peek() != "columns" {
						t.Fatalf("cannot choose Columns: %v", err)
					}
				}
				if got := tt.Untracked(); len(got) > 0 {
					t.Errorf("untracked reads: %v", got)
				}
				shoot(t, tt, fmt.Sprintf("ios-%s-large-%.0f", page, w))
			}
		})
	}
}

func TestNewNoteDraft(t *testing.T) {
	for _, design := range []string{"darwin", "ios"} {
		t.Run(design, func(t *testing.T) {
			w := float32(980)
			if design == "ios" {
				w = 402
			}
			a, tt := open(t, design, "overlays", w, 874, false)
			click := func(label string) {
				t.Helper()
				if err := tt.Click(label); err != nil {
					t.Fatal(err)
				}
				tt.Advance(time.Second)
			}
			dismissals := []string{"Cancel", "Escape", "Done"}
			if design == "ios" {
				dismissals = []string{"Cancel", "Escape", "Drag", "Done"}
			}
			for _, dismiss := range dismissals {
				click("Sheet")
				if err := tt.Focus("Name"); err != nil {
					t.Fatal(err)
				}
				tt.Type(dismiss)
				if dismiss == "Drag" {
					tt.FingerDown(ui.Point{X: 200, Y: 451})
					for y := float32(471); y <= 831; y += 40 {
						tt.FingerMove(ui.Point{X: 200, Y: y})
						tt.Advance(16 * time.Millisecond)
					}
					tt.FingerUp(ui.Point{X: 200, Y: 831})
					tt.Advance(time.Second)
				} else if dismiss == "Escape" {
					tt.Key(0, ui.KeyEscape)
					tt.Advance(time.Second)
				} else {
					click(dismiss)
				}
				if a.sheet.Peek() {
					t.Fatalf("%s did not close the sheet", dismiss)
				}
			}
			if notes := a.papers.Peek(); len(notes) != 3 || notes[2].name != "Done" || a.name.Peek() != "" {
				t.Errorf("draft not isolated %v, field %q", notes, a.name.Peek())
			}
		})
	}
}

func TestGalleryFallbacks(t *testing.T) {
	a := New()
	check := func(name string) {
		if name != "" && !kit.HasIconFallback(name) {
			t.Errorf("missing SVG for %q", name)
		}
	}
	for _, group := range a.groups() {
		check(group.Icon)
		for _, item := range group.Items {
			check(item.Icon)
		}
	}
	for _, pane := range a.Settings.Panes {
		check(pane.Icon)
	}
	for _, icon := range []string{"circle.lefthalf.filled", "sidebar.trailing", "square.and.arrow.up", "heart", "arrow.up", "bold", "italic", "underline", "ellipsis", "trash", "wifi", "icloud", "folder.fill", "doc.text", "arrow.right.circle"} {
		check(icon)
	}
}
