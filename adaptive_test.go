package kit

import (
	"fmt"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestNavigationRoundTrip(t *testing.T) {
	Use(Lookup("ios"))
	t.Cleanup(func() { Use(nil) })
	n := navigation()
	var opened []string
	n.OnOpen = func(id string) { opened = append(opened, id) }
	tt := show(t, 390, 800, n.View)
	resize := func(w float32) { tt.Resize(w, 800); tt.Advance(time.Second) }
	click(t, tt, "Sent")
	resize(600)
	click(t, tt, "Inbox")
	resize(599)
	if !tt.HasText("Showing in box") || tt.HasText("Showing sent/all") {
		t.Errorf("stale detail %v", tt.Texts())
	}
	click(t, tt, "Back")
	resize(601)
	resize(599)
	if tt.HasText("Showing") || !tt.HasText("Sent") {
		t.Errorf("lost root %v", tt.Texts())
	}
	resize(601)
	n.Selected.Set("sent/all")
	resize(390)
	if !tt.HasText("Showing sent/all") {
		t.Errorf("programmatic selection lost %v", tt.Texts())
	}
	resize(601)
	n.Selected.Set("")
	resize(390)
	if tt.HasText("Showing") || !tt.HasText("Inbox") {
		t.Errorf("cleared selection shows detail %v", tt.Texts())
	}
	if fmt.Sprint(opened) != "[sent/all in box]" {
		t.Errorf("opened %q", opened)
	}
}

func TestSourceListWindow(t *testing.T) {
	Use(Lookup("darwin"))
	t.Cleanup(func() { Use(nil) })
	items := benchItems(10000)
	made := 0
	for i := range items {
		items[i].Trailing = func() { made++ }
	}
	selected := ui.NewSignal(items[0].ID)
	collapsed := ui.NewSignal(false)
	query := ui.NewSignal("")
	groups := []Group{{Title: "Files", Items: items, Collapsed: collapsed, Footer: func() { Caption("Footer") }}}
	tt := show(t, 300, 360, func() { SourceList("Sources", selected, func() []Group { return Matching(groups, query.Get()) }) })
	if made == 0 || made > 60 {
		t.Fatalf("mounted %d rows in a 360 pt window", made)
	}
	tt.UseScreenReader()
	if err := tt.Focus("Sources"); err != nil {
		t.Fatal(err)
	}
	key := func(k ui.Key) { tt.Key(0, k); tt.Advance(time.Second) }
	key(ui.KeyEnd)
	if selected.Peek() != items[9999].ID || !tt.HasText(items[9999].Label) {
		t.Fatalf("end %q: %v", selected.Peek(), tt.Texts())
	}
	accessible := false
	for _, node := range tt.Access().Nodes {
		if node.Label == items[9999].Label {
			accessible = true
		}
	}
	if !accessible {
		t.Fatal("last row missing from accessibility tree")
	}
	key(ui.KeyLeft)
	if tt.HasText(items[9999].Label) || !collapsed.Peek() {
		t.Fatal("did not collapse")
	}
	key(ui.KeyRight)
	key(ui.KeyHome)
	if !tt.HasText(items[0].Label) || selected.Peek() != items[0].ID {
		t.Fatalf("home %v", tt.Texts())
	}
	query.Set("09999")
	tt.Advance(time.Second)
	if !tt.HasText(items[9999].Label) || tt.HasText("Footer") {
		t.Fatalf("filtered rows %v", tt.Texts())
	}
	click(t, tt, items[9999].Label)
	if selected.Peek() != items[9999].ID {
		t.Fatal("wrong selected item")
	}
	if reads := tt.Untracked(); len(reads) > 0 {
		t.Errorf("untracked reads: %v", reads)
	}
}

func TestDynamicText(t *testing.T) {
	Use(Lookup("ios"))
	t.Cleanup(func() { Use(nil) })
	for _, w := range []float32{320, 402} {
		t.Run(fmt.Sprint(w), func(t *testing.T) {
			var foot, button, check, body ui.Element
			on := ui.NewSignal(false)
			tt := show(t, w, 850, func() {
				Form(func() {
					foot = Footnote("Footnote")
					body = Body("Body")
					button = Button("Prominent", func() {})
					Section("", func() { CustomRow(func() { check = Checkbox(on, "Show line numbers") }) })
				})
			})
			initial := foot.LayoutBounds().H
			tt.SetPreferences(ui.Preferences{TextScale: 3})
			tt.Advance(time.Second)
			if foot.LayoutBounds().H < initial*1.9 {
				t.Errorf("footnote stayed small %v", foot.LayoutBounds())
			}
			if body.LayoutBounds().H < 48 || body.LayoutBounds().H > 85 {
				t.Errorf("body height %v", body.LayoutBounds())
			}
			if button.LayoutBounds().H < body.LayoutBounds().H {
				t.Errorf("button %v vs body %v", button.LayoutBounds(), body.LayoutBounds())
			}
			if check.LayoutBounds().H < body.LayoutBounds().H*1.8 || check.LayoutBounds().X+check.LayoutBounds().W > w {
				t.Errorf("checkbox not wrapped %v", check.LayoutBounds())
			}
			click(t, tt, "Show line numbers")
			if !on.Peek() {
				t.Error("cannot toggle")
			}
			tt.SetPreferences(ui.Preferences{TextScale: 1})
			tt.Advance(time.Second)
			if foot.LayoutBounds().H != initial {
				t.Error("did not return to normal")
			}
			if reads := tt.Untracked(); len(reads) > 0 {
				t.Errorf("untracked reads: %v", reads)
			}
		})
	}
}

func TestRegularControlBounds(t *testing.T) {
	each(t, func(t *testing.T) {
		type size struct{ w, h float32 }
		want := map[string]size{
			"button": {0, 24}, "segments": {0, 24}, "input": {0, 24}, "search": {0, 24}, "switch": {54, 24}, "tool": {28, 28},
		}
		if Current().Touch {
			want = map[string]size{
				"button": {0, 34 + 1.0/3}, "segments": {0, 32}, "input": {0, 52}, "search": {0, 44}, "switch": {63, 28}, "stepper": {94, 32}, "slider": {0, 34},
			}
		}
		els := map[string]ui.Element{}
		show(t, 402, 800, func() {
			ui.Column().Children(func() {
				els["button"] = ButtonWith("Save", ButtonOptions{Kind: Prominent}, func() {})
				els["segments"] = Segments("Sort", ui.NewSignal(0), Option[int]{Value: 0, Label: "Name"}, Option[int]{Value: 1, Label: "Date"})
				els["input"] = TextField(ui.NewSignal(""), "Title").Element
				els["search"] = SearchField(ui.NewSignal(""), "Search").Element
				els["switch"] = Toggle(ui.NewSignal(false), "Sync")
				els["tool"] = IconButton("plus", "Add", func() {})
				ui.Row().Children(func() { els["stepper"] = Stepper(ui.NewSignal(1.0), 0, 5, 1, "Count") })
				els["slider"] = Slider(ui.NewSignal(1.0), 0, 5, "Volume")
			})
		})
		for name, size := range want {
			b := els[name].LayoutBounds()
			if size.w > 0 && b.W != size.w || b.H-size.h > 0.05 || size.h-b.H > 0.05 {
				t.Errorf("%s = %v, want %v", name, b, size)
			}
		}
	})
}

func TestPlatformNavigation(t *testing.T) {
	for _, name := range []string{"windows", "android"} {
		t.Run(name, func(t *testing.T) {
			d := Lookup(name)
			Use(d)
			t.Cleanup(func() { Use(nil) })
			if !d.SVGOnly || !d.SolidSurfaces {
				t.Fatal("expected SVGs and solid surfaces")
			}
			n := navigation()
			n.Search = ui.NewSignal("")
			w := d.stackWidth()
			tt := show(t, w-1, 800, n.View)
			n.FocusSearch()
			tt.Type("sen")
			tt.Advance(time.Second)
			if !tt.HasText("Sent") || tt.HasText("Inbox") {
				t.Fatalf("search %v", tt.Texts())
			}
			click(t, tt, "Sent")
			if !tt.HasText("Showing sent/all") {
				t.Fatal(tt.Texts())
			}
			click(t, tt, "Back")
			n.Search.Set("")
			tt.Resize(w, 800)
			tt.Advance(time.Second)
			if err := tt.Focus("Mail"); err != nil {
				t.Fatal(err)
			}
			tt.Key(0, ui.KeyHome)
			tt.Advance(time.Second)
			tt.Resize(w-1, 800)
			tt.Advance(time.Second)
			if !tt.HasText("Showing in box") {
				t.Fatalf("stale detail %v", tt.Texts())
			}
			click(t, tt, "Back")
		})
	}
}

func TestAndroidMenu(t *testing.T) {
	Use(Lookup("android"))
	t.Cleanup(func() { Use(nil) })
	ran := false
	tt := show(t, 402, 874, func() {
		Form(func() {
			MenuButton("Add", func(m *ui.Menu) { m.Item("Folder").OnClick(func() { ran = true }) })
		})
	})
	click(t, tt, "Add")
	choose(t, tt, "Folder")
	if !ran {
		t.Error("menu action did not run")
	}
}

func TestBorderPreference(t *testing.T) {
	d := *Lookup("ios")
	border := ui.NewSignal(false)
	d.ShowBorders = border.Get
	Use(&d)
	t.Cleanup(func() { Use(nil) })
	tt := show(t, 160, 100, func() {
		Form(func() { Button("Save", func() {}) })
	})
	pixels := func() string { tt.Advance(time.Second); return string(tt.Image().Pix) }
	plain := pixels()
	border.Set(true)
	if pixels() == plain {
		t.Error("outline missing")
	}
	border.Set(false)
	if pixels() != plain {
		t.Error("outline persisted")
	}
}

func TestChineseAccessibility(t *testing.T) {
	Use(Lookup("ios"))
	t.Cleanup(func() { Use(nil) })
	for _, w := range []float32{320, 402} {
		t.Run(fmt.Sprint(w), func(t *testing.T) {
			on := ui.NewSignal(false)
			tt := show(t, w, 800, func() {
				Form(func() {
					Section("显示", func() { CustomRow(func() { Checkbox(on, "显示编辑器行号") }) })
					Button("确认并保存设置", func() {})
				})
			})
			for _, scale := range []float32{1, 3.12} {
				tt.SetPreferences(ui.Preferences{TextScale: scale})
				tt.Advance(time.Second)
				for _, label := range []string{"显示编辑器行号", "确认并保存设置"} {
					r, ok := tt.Find(label)
					if !ok || r.X < 0 || r.X+r.W > w || r.H < 17*scale || r.Y+r.H > 800 {
						t.Errorf("%s bounds %v", label, r)
					}
				}
				click(t, tt, "显示编辑器行号")
				if on.Peek() != (scale == 1) {
					t.Fatal("checkbox unreachable")
				}
			}
		})
	}
}

func TestSearchLabelChanges(t *testing.T) {
	items := []Item{{ID: "1", Label: "Résumé"}, {ID: "2", Label: "Comment"}}
	n := NewNavigation("Files", ui.NewSignal("1"), func() []Group { return []Group{{Title: "Files", Items: items}} }, nil)
	n.Search = ui.NewSignal("RÉSUMÉ")
	match := func(id string) {
		t.Helper()
		got := n.groups()
		if len(got) != 1 || len(got[0].Items) != 1 || got[0].Items[0].ID != id {
			t.Fatalf("wanted %s, got %v", id, got)
		}
	}
	match("1")
	items[0].Label, items[1].Label = "Draft", "Résumé"
	match("2")
	items = items[1:]
	match("2")
	n.Search.Set("")
	n.groups()
	if n.labels != nil {
		t.Error("labels retained after clearing search")
	}
}

func TestStackSearchFromDetail(t *testing.T) {
	Use(Lookup("windows"))
	t.Cleanup(func() { Use(nil) })
	n := navigation()
	n.Search = ui.NewSignal("")
	tt := show(t, 500, 700, n.View)
	click(t, tt, "Sent")
	n.FocusSearch()
	tt.Advance(time.Second)
	tt.Type("box")
	tt.Advance(time.Second)
	if !tt.Focused("Search") || n.Search.Peek() != "box" || !tt.HasText("Inbox") {
		t.Fatalf("search from detail: %q %v", n.Search.Peek(), tt.Texts())
	}
}

func TestSourceListUntitledGroup(t *testing.T) {
	Use(Lookup("darwin"))
	t.Cleanup(func() { Use(nil) })
	hidden := ui.NewSignal(false)
	selected := ui.NewSignal("b")
	tt := show(t, 300, 400, func() {
		SourceList("Files", selected, func() []Group {
			return []Group{
				{Items: []Item{{ID: "a", Label: "A"}}},
				{Collapsed: hidden, Items: []Item{{ID: "b", Label: "B"}}},
				{Items: []Item{{ID: "c", Label: "C"}}},
			}
		})
	})
	if err := tt.Focus("Files"); err != nil {
		t.Fatal(err)
	}
	for _, k := range []ui.Key{ui.KeyLeft, ui.KeyRight, ui.KeyLeft, ui.KeyDown} {
		tt.Key(0, k)
		tt.Advance(time.Second)
		if k == ui.KeyRight && hidden.Peek() {
			t.Fatal("cannot expand untitled group")
		}
	}
	if selected.Peek() != "c" {
		t.Fatal(selected.Peek())
	}
}

func TestGlassPreferences(t *testing.T) {
	d := *Lookup("ios")
	tint := ui.NewSignal(s.Transparent)
	d.GlassTint = tint.Get
	Use(&d)
	t.Cleanup(func() { Use(nil) })
	tt := show(t, 160, 100, func() { OnGlass(ui.Box().Style(s.Width(140), s.Height(80)), 14) })
	pixels := func() string { tt.Advance(time.Second); return string(tt.Image().Pix) }
	plain := pixels()
	tint.Set(s.RGBA(0, 80, 180, 0.6))
	tinted := pixels()
	if tinted == plain {
		t.Error("glass ignored tint")
	}
	tt.SetPreferences(ui.Preferences{ReduceTransparency: true, HighContrast: true})
	if pixels() == tinted {
		t.Fatal("material ignored reduced transparency and high contrast")
	}
	tint.Set(s.Transparent)
	tt.SetPreferences(ui.Preferences{})
	if pixels() != plain {
		t.Error("material tint persisted")
	}
}

func TestNeighboringSwitches(t *testing.T) {
	Use(Lookup("ios"))
	t.Cleanup(func() { Use(nil) })
	a, b := ui.NewSignal(false), ui.NewSignal(false)
	tt := show(t, 320, 480, func() {
		Form(func() {
			Section("", func() {
				Row("One", func() { Toggle(a, "First switch") })
				Row("Two", func() { Toggle(b, "Second switch") })
			})
		})
	})
	tt.SetInsets(0, 0, 0, 0)
	for i, label := range []string{"First switch", "Second switch"} {
		r, ok := tt.Find(label)
		if !ok {
			t.Fatal(label)
		}
		dy := float32(21)
		if i == 1 {
			dy = -dy
		}
		p := ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2 + dy}
		tt.FingerDown(p)
		tt.FingerUp(p)
		tt.Advance(time.Second)
		if !a.Peek() || b.Peek() != (i == 1) {
			t.Errorf("%s tap at %v selected %v %v", label, p, a.Peek(), b.Peek())
		}
	}
}
