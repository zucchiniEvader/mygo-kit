package kit

import (
	"fmt"
	"image"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// each runs fn in the designs the kit is complete for.
func each(t *testing.T, fn func(t *testing.T)) {
	for _, name := range []string{"darwin", "ios"} {
		t.Run(name, func(t *testing.T) {
			Use(Lookup(name))
			t.Cleanup(func() { Use(nil) })
			fn(t)
		})
	}
}

func show(t *testing.T, w, h float32, view func()) *ui.Tester {
	t.Helper()
	tt := ui.NewTester(func() { Setup(); view() }, w, h)
	t.Cleanup(tt.Close)
	tt.Frame()
	return tt
}

func click(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	if err := tt.Click(name); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
}

// near reports whether the image has the color c at p, give or take what
// blending rounds.
func near(m *image.RGBA, p ui.Point, c s.Color) bool {
	at := m.RGBAAt(int(p.X), int(p.Y))
	off := func(a, b uint8) bool { d := int(a) - int(b); return d < -6 || d > 6 }
	return !off(at.R, c.R) && !off(at.G, c.G) && !off(at.B, c.B)
}

func TestButtons(t *testing.T) {
	each(t, func(t *testing.T) {
		clicks, off := 0, 0
		tt := show(t, 400, 300, func() {
			ui.Row().Children(func() {
				Button("Save", func() { clicks++ })
				Button("Never", func() { off++ }).Disabled(true)
				IconButton("plus", "Add", func() { clicks++ })
			})
		})
		click(t, tt, "Save")
		click(t, tt, "Add")
		_ = tt.Click("Never")
		if clicks != 2 || off != 0 {
			t.Errorf("clicks %d, disabled %d; want 2, 0", clicks, off)
		}
	})
}

func TestChoices(t *testing.T) {
	each(t, func(t *testing.T) {
		on, check, n := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(1.0)
		seg, pick, radio := ui.NewSignal("a"), ui.NewSignal("a"), ui.NewSignal("a")
		opts := func(p string) []Option[string] { return []Option[string]{{"a", p + " A"}, {"b", p + " B"}} }
		tt := show(t, 600, 800, func() {
			Form(func() {
				Section("", func() {
					Row("Sync", func() { Toggle(on, "Sync switch") })
					CustomRow(func() { Checkbox(check, "Wrap") })
					CustomRow(func() { Segments("Mode", seg, opts("Seg")...) })
					Row("Pick", func() { Picker("Quality", pick, opts("Pick")...) })
					CustomRow(func() { Radios("Every", radio, opts("Radio")...) })
					Row("Count", func() { Stepper(n, 0, 2, 1, "Count") })
				})
			})
		})
		click(t, tt, "Sync switch")
		click(t, tt, "Wrap")
		click(t, tt, "Seg B")
		click(t, tt, "Radio B")
		click(t, tt, "Quality: Pick A")
		choose(t, tt, "Pick B")
		if !on.Peek() || !check.Peek() || seg.Peek() != "b" || pick.Peek() != "b" || radio.Peek() != "b" {
			t.Errorf("on %v, check %v, seg %s, pick %s, radio %s", on.Peek(), check.Peek(), seg.Peek(), pick.Peek(), radio.Peek())
		}
		// Segments follows its value set from elsewhere.
		seg.Set("a")
		tt.Frame()
		if !tt.Checked("Seg A") {
			t.Error("Segments did not follow its value")
		}
	})
}

// choose picks an item of the menu showing: the system's, or the one drawn
// on iOS.
func choose(t *testing.T, tt *ui.Tester, item string) {
	t.Helper()
	if Current().Touch {
		tt.Advance(time.Second)
		click(t, tt, item)
		tt.Advance(time.Second)
		return
	}
	if err := tt.ChooseMenuItem(item); err != nil {
		t.Fatalf("%v in %q", err, tt.Menu())
	}
	tt.Frame()
}

// A menu of iOS opens with nothing highlighted, grays what a finger is on, and
// closes by its button.
func TestTouchMenu(t *testing.T) {
	was := Current()
	t.Cleanup(func() { Use(was) })
	Use(Lookup("ios"))
	did := ""
	tt := show(t, 390, 500, func() {
		MenuButton("More", func(m *ui.Menu) {
			m.Item("Rename").OnClick(func() { did = "rename" })
			m.Item("Delete").Danger().OnClick(func() { did = "delete" })
		})
	})
	// back is the color of an item's row, right of its text.
	back := func(item string) s.Color {
		r, ok := tt.Find(item)
		if !ok {
			t.Fatalf("no %q", item)
		}
		c := tt.Image().RGBAAt(180, int(r.Y+r.H/2))
		return s.RGB(c.R, c.G, c.B)
	}
	open := func() {
		t.Helper()
		click(t, tt, "More")
		tt.Advance(time.Second)
	}
	open()
	tt.MoveTo(ui.Point{X: 380, Y: 490})
	tt.Advance(time.Second)
	plain := back("Rename")
	if plain != back("Delete") {
		t.Errorf("opens with a row highlighted: %v and %v", plain, back("Delete"))
	}
	for _, item := range []string{"Rename", "Delete"} {
		r, _ := tt.Find(item)
		tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
		tt.Advance(time.Second)
		c := back(item)
		if c == plain || c.R != c.G || int(c.B)-int(c.R) > 4 {
			t.Errorf("%s under a finger is %v, want a gray other than %v", item, c, plain)
		}
	}
	open()
	if tt.HasText("Rename") {
		t.Error("its button does not close it")
	}
	open()
	click(t, tt, "Delete")
	tt.Advance(time.Second)
	if did != "delete" || tt.HasText("Rename") {
		t.Errorf("did %q", did)
	}
}

// The menu of a row opens on a tablet too, and a tap on the row closes it.
func TestTouchContextMenu(t *testing.T) {
	was := Current()
	t.Cleanup(func() { Use(was) })
	Use(Lookup("ios"))
	did := ""
	tt := show(t, 834, 900, func() {
		SourceList("Items", ui.NewSignal(""), func() []Group {
			return []Group{{Items: []Item{{ID: "one", Label: "one", Menu: func(m *ui.Menu) {
				m.Item("Rename").OnClick(func() { did = "rename" })
			}}}}}
		})
	})
	for _, end := range []string{"one", "Rename"} {
		if err := tt.RightClick("one"); err != nil {
			t.Fatal(err)
		}
		tt.Advance(time.Second)
		if !tt.HasText("Rename") {
			t.Fatal("no menu")
		}
		click(t, tt, end)
		tt.Advance(time.Second)
		if tt.HasText("Rename") {
			t.Errorf("a click on %q leaves the menu", end)
		}
	}
	if did != "rename" {
		t.Error("its item does nothing")
	}
}

// A sheet comes from the bottom of a phone, and is a card in the middle of a
// tablet.
func TestTouchSheet(t *testing.T) {
	was := Current()
	t.Cleanup(func() { Use(was) })
	Use(Lookup("ios"))
	for _, w := range []float32{390, 834} {
		open := ui.NewSignal(false)
		tt := show(t, w, 1000, func() {
			Sheet(open, SheetOptions{Title: "New Note"}, func() { Body("Inside") })
		})
		open.Set(true)
		tt.Advance(time.Second)
		r, ok := tt.Find("New Note")
		if !ok {
			t.Fatalf("%v wide: no sheet", w)
		}
		if tablet := w > 600; tablet != (r.X > 100) {
			t.Errorf("%v wide: the sheet's title is at %v", w, r)
		}
		click(t, tt, "Done")
		tt.Advance(time.Second)
		if open.Peek() || tt.HasText("Inside") {
			t.Errorf("%v wide: the sheet stays", w)
		}
	}
}

func TestSegmentsFollowPointer(t *testing.T) {
	each(t, func(t *testing.T) {
		at := ui.NewSignal("a")
		tt := show(t, 400, 100, func() {
			Segments("Mode", at, Option[string]{"a", "First"}, Option[string]{"b", "Second"}, Option[string]{"c", "Third"})
		})
		tt.Advance(time.Second)
		mid := func(name string) ui.Point {
			r, ok := tt.Find(name)
			if !ok {
				t.Fatalf("no %q", name)
			}
			return ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
		}
		p := mid("First")
		tt.Press(p, 0)
		for _, name := range []string{"Second", "Third"} {
			p = mid(name)
			tt.MoveTo(p)
		}
		if at.Peek() != "c" {
			t.Errorf("dragged to the third, chose %q", at.Peek())
		}
		tt.Release(p)
		tt.MoveTo(mid("First"))
		if at.Peek() != "c" {
			t.Errorf("a pointer not pressed chose %q", at.Peek())
		}
	})
}

func TestChoiceRows(t *testing.T) {
	each(t, func(t *testing.T) {
		one, a, b := ui.NewSignal(""), ui.NewSignal(false), ui.NewSignal(true)
		tt := show(t, 400, 500, func() {
			Choices("When", one, Choice[string]{"now", "Now", "Recommended"}, Choice[string]{"later", "Later", ""})
			CheckRow(a, "Mac", "")
			CheckRow(b, "Phone", "Beta")
		})
		if !tt.HasText("Recommended") || !tt.HasText("Beta") {
			t.Error("the notes do not show")
		}
		click(t, tt, "Now")
		click(t, tt, "Later")
		click(t, tt, "Mac")
		click(t, tt, "Phone")
		if one.Peek() != "later" || !a.Peek() || b.Peek() {
			t.Errorf("one %q, a %v, b %v", one.Peek(), a.Peek(), b.Peek())
		}
		if !tt.Checked("Later") || tt.Checked("Now") || !tt.Checked("Mac") || tt.Checked("Phone") {
			t.Error("the rows do not say what is chosen")
		}
		// A long one wraps rather than leaving the window.
		if r, ok := tt.Find("Later"); !ok || r.W > 400 {
			t.Errorf("row %v, %v", r, ok)
		}
	})
}

func TestComposer(t *testing.T) {
	each(t, func(t *testing.T) {
		text, busy, fresh := ui.NewSignal(""), ui.NewSignal(false), ui.NewSignal(true)
		sent, stopped := 0, 0
		tt := show(t, 500, 400, func() {
			Composer(text, ComposerOptions{
				Placeholder: func() string { return "Say something" },
				OnSend:      func() { sent++; text.Set(""); busy.Set(true); fresh.Set(false) },
				Busy:        busy.Get, OnStop: func() { stopped++; busy.Set(false) },
				Tools: func() { Footnote("Model") },
				Tray:  func() { Footnote("Project") }, InTray: fresh.Get,
			}).Focus()
		})
		if !tt.HasText("Project") || !tt.HasText("Model") || !tt.Focused("Message") {
			t.Error("the tray, the tools or the focus is missing")
		}
		tt.Type("  ")
		_ = tt.Click("Send")
		if sent != 0 {
			t.Error("a blank message was sent")
		}
		if err := tt.Focus("Message"); err != nil {
			t.Fatal(err)
		}
		tt.Type("Hi")
		click(t, tt, "Send")
		if _, ok := tt.Find("Send"); ok || sent != 1 || tt.HasText("Project") {
			t.Errorf("sent %d, Send shows %v, tray shows %v", sent, ok, tt.HasText("Project"))
		}
		// Nothing is sent before the answer is there.
		if err := tt.Focus("Message"); err != nil {
			t.Fatal(err)
		}
		tt.Type("More")
		tt.Key(ui.Cmd, ui.KeyEnter)
		if sent != 1 || text.Peek() != "More" {
			t.Errorf("sent %d with %q left", sent, text.Peek())
		}
		click(t, tt, "Stop")
		if err := tt.Focus("Message"); err != nil {
			t.Fatal(err)
		}
		tt.Key(ui.Cmd, ui.KeyEnter)
		if stopped != 1 || sent != 2 {
			t.Errorf("stopped %d, sent %d", stopped, sent)
		}

		// Enter alone sends, where it is not a touch screen's Return.
		touch := Current().Touch
		busy.Set(false)
		tt.Frame()
		if err := tt.Focus("Message"); err != nil {
			t.Fatal(err)
		}
		tt.Type("One")
		if !touch {
			tt.Key(ui.Shift, ui.KeyEnter)
			tt.Type("two")
			if text.Peek() != "One\ntwo" {
				t.Errorf("Shift+Enter made %q", text.Peek())
			}
		}
		tt.Key(0, ui.KeyEnter)
		if touch && (sent != 2 || text.Peek() != "One\n") || !touch && (sent != 3 || text.Peek() != "") {
			t.Errorf("after Enter sent %d with %q left", sent, text.Peek())
		}
		if !touch {
			tt.Key(0, ui.KeyEnter)
			if text.Peek() != "" || sent != 3 {
				t.Errorf("Enter with nothing written sent %d and left %q", sent, text.Peek())
			}
			busy.Set(false)
			tt.Frame()
			tt.Compose("ni", 2)
			tt.Key(0, ui.KeyEnter)
			if sent != 3 {
				t.Error("Enter was taken from an input method")
			}
		}
		if got := tt.Untracked(); len(got) > 0 {
			t.Errorf("untracked reads: %v", got)
		}
	})
}

// What is chosen keeps its text as it was, and rows side by side stay apart.
func TestSidebarButtons(t *testing.T) {
	Use(Lookup("darwin"))
	t.Cleanup(func() { Use(nil) })
	chosen, selected := ui.NewSignal(""), ui.NewSignal("")
	n := NewNavigation("App", selected, func() []Group {
		return []Group{{Items: []Item{{ID: "a", Label: "An item"}}}}
	}, func(string) {})
	n.SidebarTop = func() {
		for _, name := range []string{"First", "Second"} {
			SidebarButton("plus", name, func() bool { return chosen.Get() == name }, func() { chosen.Set(name) })
		}
	}
	tt := show(t, 900, 500, n.View)
	ink := func(name string) float64 { // how heavy the row's text is on what is behind it
		r, ok := tt.Find(name)
		if !ok {
			t.Fatalf("no %s", name)
		}
		img, sum := tt.Image(), 0.0
		k := float32(img.Bounds().Dx()) / 900
		back := float64(img.RGBAAt(int((r.X+r.W-12)*k), int((r.Y+r.H/2)*k)).R)
		for x := int((r.X + 2) * k); x < int((r.X+r.W-12)*k); x++ {
			for y := int((r.Y + 6) * k); y < int((r.Y+r.H-6)*k); y++ {
				sum += max(0, back-float64(img.RGBAAt(x, y).R)) / back
			}
		}
		return sum
	}
	tt.MoveTo(ui.Point{X: 800, Y: 400})
	for _, name := range []string{"First", "Second", "An item"} {
		was := ink(name)
		click(t, tt, name)
		tt.MoveTo(ui.Point{X: 800, Y: 400})
		if now := ink(name); was == 0 || now < was*0.96 || now > was*1.04 {
			t.Errorf("%s weighed %.1f, and %.1f once chosen", name, was, now)
		}
	}
	a, _ := tt.Find("First")
	b, _ := tt.Find("Second")
	if b.Y-(a.Y+a.H) < 2 {
		t.Errorf("rows touch: %v %v", a, b)
	}
}

func TestDisclosure(t *testing.T) {
	each(t, func(t *testing.T) {
		open, chosen, n := ui.NewSignal(false), ui.NewSignal(false), 0
		tt := show(t, 400, 400, func() {
			SidebarButton("plus", "New", chosen.Get, func() { n++ })
			Disclosure("Details", open, func() { CodeBox("Command", "go vet") })
		})
		if tt.HasText("go vet") {
			t.Error("it starts open")
		}
		click(t, tt, "Details")
		if !open.Peek() || !tt.HasText("go vet") {
			t.Error("it does not open")
		}
		click(t, tt, "Details")
		if open.Peek() || tt.HasText("go vet") {
			t.Error("it does not close")
		}
		if click(t, tt, "New"); n != 1 {
			t.Errorf("%d clicks", n)
		}
	})
}

func TestDiff(t *testing.T) {
	each(t, func(t *testing.T) {
		long := strings.Repeat("+more\n", diffLines)
		tt := show(t, 500, 400, func() {
			Diff("a.go", "diff --git a/a.go b/a.go\nindex 1..2\n--- a/a.go\n+++ b/a.go\n@@ -1 +1 @@\n-old\n+new\n")
			Diff("b.go", "@@ -0,0 +1,1500 @@\n"+long).Style(s.MaxHeight(60))
		})
		for _, want := range []string{"@@ -1 +1 @@", "-old", "+new", "1 more lines"} {
			if !tt.HasText(want) {
				t.Errorf("no %q", want)
			}
		}
		if tt.HasText("index 1..2") {
			t.Error("it shows what git says of the file")
		}
	})
}

func TestToolbarOver(t *testing.T) {
	Use(Lookup("darwin"))
	t.Cleanup(func() { Use(nil) })
	page, sub := ui.NewSignal(1), ui.NewSignal("")
	nav := NewNavigation("App", ui.NewSignal("a"), func() []Group { return []Group{{Items: []Item{{ID: "a", Label: "Item"}}}} }, func(string) {
		bar := ToolbarOver()
		ui.DynamicOn(page.Get, func(n int) {
			bar.Over(func() { Page(func() { Body(fmt.Sprintf("Page %d", n)) }) })
		})
	})
	nav.Steady = true
	nav.Subtitle = func(string) string { return sub.Get() }
	tt := show(t, 800, 500, nav.View)
	top := func(text string) float32 {
		r, ok := tt.Find(text)
		if !ok {
			t.Fatalf("no %q", text)
		}
		return r.Y
	}
	first := top("Page 1")
	page.Set(2)
	tt.Advance(time.Second)
	if got := top("Page 2"); got != first || got < Current().Metrics.Toolbar {
		t.Errorf("the first page is at %v, the next at %v", first, got)
	}
	sub.Set("Below")
	tt.Frame()
	if !tt.HasText("Below") {
		t.Error("no subtitle")
	}
}

func TestStepperStops(t *testing.T) {
	Use(Lookup("ios"))
	t.Cleanup(func() { Use(nil) })
	n := ui.NewSignal(1.0)
	tt := show(t, 300, 100, func() { Stepper(n, 0, 2, 1, "Copies") })
	for range 3 {
		_ = tt.Click("Increase Copies")
		tt.Frame()
	}
	if n.Peek() != 2 {
		t.Errorf("value %v, want the limit, 2", n.Peek())
	}
}

func TestFields(t *testing.T) {
	each(t, func(t *testing.T) {
		name, notes := ui.NewSignal(""), ui.NewSignal("")
		tt := show(t, 400, 300, func() {
			ui.Column().Children(func() {
				TextField(name, "Name")
				TextArea(notes, "Notes", 2, 5)
			})
		})
		click(t, tt, "Name")
		tt.Type("Ada")
		click(t, tt, "Notes")
		tt.Type("Hi")
		if name.Peek() != "Ada" || notes.Peek() != "Hi" {
			t.Errorf("name %q, notes %q", name.Peek(), notes.Peek())
		}
	})
}

// TestSelectionColor holds the lists to one rule: the accent shows only
// while the keys move the choice.
func TestSelectionColor(t *testing.T) {
	Use(Lookup("darwin"))
	t.Cleanup(func() { Use(nil) })
	names := []string{"one", "two", "three"}
	self := func(v string) string { return v }
	row := func(v string) { ui.Text(v) }
	lists := map[string]func(sel *ui.Signal[string]){
		"List": func(sel *ui.Signal[string]) { List(names, self, self, sel, row) },
		"Table": func(sel *ui.Signal[string]) {
			Table(names, self, self, sel, []ui.TableColumn{{Title: "Name"}}, func(v string, _ int) { ui.Text(v) })
		},
		"Tree": func(sel *ui.Signal[string]) {
			Tree(names, self, self, func(string) []string { return nil }, sel, row)
		},
		"SourceList": func(sel *ui.Signal[string]) {
			SourceList("Items", sel, func() []Group {
				return []Group{{Items: []Item{{ID: "one", Label: "one"}, {ID: "two", Label: "two"}, {ID: "three", Label: "three"}}}}
			})
		},
	}
	for kind, list := range lists {
		t.Run(kind, func(t *testing.T) {
			sel, text := ui.NewSignal(""), ui.NewSignal("")
			tt := show(t, 300, 400, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
					ui.Column().Style(s.Width(s.Fill), s.Height(300)).Children(func() { list(sel) })
					TextField(text, "Elsewhere")
				})
			})
			look := func(when string, accent bool) {
				t.Helper()
				tt.Advance(time.Second)
				r, ok := tt.Find(sel.Peek())
				if !ok {
					t.Fatalf("%s: no row %q", when, sel.Peek())
				}
				// Right of its text, inside the row.
				p := ui.Point{X: 200, Y: r.Y + r.H/2}
				m := tt.Image()
				if got := near(m, p, s.Hex("#0088ff")); got != accent {
					t.Errorf("%s: accent %v, want %v (color %v)", when, got, accent, m.RGBAAt(int(p.X), int(p.Y)))
				}
				// 0.2 of the gray 127 over white.
				if !accent && !near(m, p, s.Hex("#e5e5e5")) {
					t.Errorf("%s: not the neutral gray: %v", when, m.RGBAAt(int(p.X), int(p.Y)))
				}
			}
			click(t, tt, "one")
			if sel.Peek() != "one" {
				t.Fatalf("chose %q", sel.Peek())
			}
			look("clicked", false)
			tt.Key(0, ui.KeyDown)
			if sel.Peek() != "two" {
				t.Fatalf("Down chose %q", sel.Peek())
			}
			look("moved by keys", true)
			click(t, tt, "three")
			look("clicked after keys", false)
			tt.Key(0, ui.KeyUp)
			look("moved by keys again", true)
			click(t, tt, "Elsewhere")
			look("focus gone", false)
		})
	}
}

func TestSheetAndConfirm(t *testing.T) {
	each(t, func(t *testing.T) {
		sheet, ask, remove := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
		sent, removed := 0, 0
		tt := show(t, 500, 700, func() {
			Sheet(sheet, SheetOptions{Title: "New Note"}, func() { Body("Inside") })
			Confirm(ask, ConfirmOptions{Title: "Send?", Action: "Send", OnAction: func() { sent++ }})
			Confirm(remove, ConfirmOptions{Title: "Delete?", Action: "Delete", Destructive: true, OnAction: func() { removed++ }})
		})
		sheet.Set(true)
		tt.Advance(time.Second)
		if !tt.HasText("Inside") {
			t.Fatal("the sheet does not show")
		}
		click(t, tt, "Done")
		if sheet.Peek() || tt.HasText("Inside") {
			t.Error("Done did not close the sheet")
		}

		ask.Set(true)
		tt.Advance(time.Second)
		tt.ClickAt(ui.Point{X: 5, Y: 5})
		if !ask.Peek() {
			t.Error("a press outside closed the question")
		}
		tt.Key(0, ui.KeyEnter)
		tt.Advance(time.Second)
		if sent != 1 || ask.Peek() {
			t.Errorf("Return: sent %d, open %v", sent, ask.Peek())
		}

		remove.Set(true)
		tt.Advance(time.Second)
		tt.Key(0, ui.KeyEnter)
		tt.Advance(time.Second)
		if removed != 0 || remove.Peek() {
			t.Errorf("Return chose the destructive action %d times, open %v", removed, remove.Peek())
		}
		remove.Set(true)
		tt.Advance(time.Second)
		click(t, tt, "Delete")
		if removed != 1 {
			t.Errorf("Delete ran %d times", removed)
		}
	})
}

func TestNotifyAndPopover(t *testing.T) {
	each(t, func(t *testing.T) {
		undone, open := 0, ui.NewSignal(false)
		var c *ui.Context
		tt := show(t, 500, 500, func() {
			c = ui.Current()
			Popover(Button("More", func() { open.Set(!open.Peek()) }), open, func() { Body("Details") })
		})
		click(t, tt, "More")
		if !tt.HasText("Details") {
			t.Error("the popover does not show")
		}
		tt.ClickAt(ui.Point{X: 480, Y: 480})
		tt.Advance(time.Second)
		if open.Peek() {
			t.Error("a press outside did not close the popover")
		}
		Notify(c, Notice{Tone: Success, Message: "Moved", Action: "Undo", OnAction: func() { undone++ }})
		tt.Advance(time.Second)
		click(t, tt, "Undo")
		if undone != 1 {
			t.Errorf("Undo ran %d times", undone)
		}
	})
}

func navigation() *Navigation {
	n := NewNavigation("Mail", ui.NewSignal("in box"), func() []Group {
		return []Group{{Title: "Boxes", Items: []Item{{ID: "in box", Label: "Inbox"}, {ID: "sent/all", Label: "Sent"}}}}
	}, func(id string) { Page(func() { Body("Showing " + id) }) })
	n.Tools = []func(string){func(string) { IconButton("plus", "Compose", func() {}) }}
	n.Inspector = func(id string) { Body("About " + id) }
	return n
}

func TestNavigationSplit(t *testing.T) {
	each(t, func(t *testing.T) {
		n := navigation()
		tt := show(t, 1000, 700, n.View)
		if !tt.HasText("Showing in box") || !tt.HasText("Sent") {
			t.Fatalf("not a split view: %v", tt.Texts())
		}
		click(t, tt, "Sent")
		if !tt.HasText("Showing sent/all") {
			t.Error("the content did not follow the sidebar")
		}
		n.InspectorShown.Set(true)
		tt.Advance(time.Second)
		if !tt.HasText("About sent/all") {
			t.Error("no inspector")
		}
		click(t, tt, "Hide Sidebar")
		click(t, tt, "Show Sidebar")
		if n.SidebarHidden.Peek() {
			t.Error("the sidebar did not come back")
		}
	})
}

func TestNavigationStack(t *testing.T) {
	Use(Lookup("ios"))
	t.Cleanup(func() { Use(nil) })
	n := navigation()
	tt := show(t, 390, 800, n.View)
	if tt.HasText("Showing in box") {
		t.Fatal("a phone starts with the list")
	}
	click(t, tt, "Sent")
	if !tt.HasText("Showing sent/all") || n.Selected.Peek() != "sent/all" {
		t.Errorf("the row opened %v, selected %q", tt.Texts(), n.Selected.Peek())
	}
	click(t, tt, "Back")
	if !tt.HasText("Inbox") || tt.HasText("Showing sent/all") {
		t.Errorf("Back shows %v", tt.Texts())
	}
	// As an iPad's window grows, the list becomes a sidebar.
	tt.Resize(1000, 700)
	tt.Advance(time.Second)
	if !tt.HasText("Showing sent/all") || !tt.HasText("Inbox") {
		t.Errorf("wide, it shows %v", tt.Texts())
	}
}

// The window of the settings is as high as its pane, up to a limit.
func TestSettingsFit(t *testing.T) {
	Use(Lookup("darwin"))
	t.Cleanup(func() { Use(nil) })
	rows := func(n int) func() {
		return func() {
			Section("", func() {
				for i := range n {
					ValueRow(fmt.Sprint("Row ", i), "1")
				}
			})
		}
	}
	at, height := ui.NewSignal("few"), float32(0)
	tt := show(t, 560, 320, func() {
		settings(at, []Pane{{ID: "few", Label: "Few", Content: rows(2)}, {ID: "many", Label: "Many", Content: rows(8)}}, func(h float32) { height = h })
	})
	tt.Advance(time.Second)
	few := height
	last, _ := tt.Find("Row 1")
	if end := last.Y + last.H; few < end || few > end+80 {
		t.Errorf("%v high for rows that end at %v", few, end)
	}
	click(t, tt, "Many")
	tt.Advance(time.Second)
	if want := few + 6*Current().Metrics.FormRow; height < want-2 || height > want+2 {
		t.Errorf("%v high with six more rows, want %v", height, want)
	}
}

func TestPickers(t *testing.T) {
	each(t, func(t *testing.T) {
		look, path := ui.NewSignal(Automatic), ui.NewSignal("")
		asked := make(chan mygo.OpenDialogOptions, 1)
		was := choosePaths
		choosePaths = func(o mygo.OpenDialogOptions) ([]string, error) {
			asked <- o
			return []string{"/opt/bin/tool"}, nil
		}
		t.Cleanup(func() { choosePaths = was })
		tt := show(t, 500, 400, func() {
			AppearancePicker(look)
			LanguagePicker()
			PathField("Program", path, PathOptions{})
		})
		pick := func(button, item string) {
			t.Helper()
			click(t, tt, button)
			choose(t, tt, item)
		}
		pick("Appearance: Automatic", "Dark")
		if look.Peek() != Dark {
			t.Errorf("chose %v", look.Peek())
		}
		if _, ok := tt.Find("Language: System Default"); !ok {
			t.Error("no choice of a language")
		}
		pick("Program: Automatic", "Choose…")
		if o := <-asked; o.Directory || o.Title != "Program" {
			t.Errorf("asked %+v", o)
		}
		for range 100 {
			if path.Peek() != "" {
				break
			}
			time.Sleep(5 * time.Millisecond)
			tt.Frame()
		}
		pick("Program: tool", "Automatic")
		if path.Peek() != "" {
			t.Errorf("%q is chosen still", path.Peek())
		}
	})
}

func TestSettings(t *testing.T) {
	each(t, func(t *testing.T) {
		at := ui.NewSignal("general")
		tt := show(t, 560, 600, func() {
			Settings(at, Pane{ID: "general", Label: "General", Content: func() { Section("", func() { ValueRow("Size", "12") }) }},
				Pane{ID: "net", Label: "Network", Content: func() { Section("", func() { ValueRow("Proxy", "None") }) }})
		})
		if !Current().Touch {
			if tt.HasText("Proxy") {
				t.Error("both panes show")
			}
			click(t, tt, "Network")
		}
		if !tt.HasText("Proxy") {
			t.Error("no Network pane")
		}
	})
}

// TestNewPlatform adds a platform from outside, as Windows or Android will
// be: its measures reach the kit's components, and its parts replace them.
func TestNewPlatform(t *testing.T) {
	d := *Lookup("windows")
	d.Name = "haiku"
	d.Metrics.Control = 44
	d.Parts.Toggle = func(on *ui.Signal[bool], label string) ui.Element {
		return ui.Checkbox(on, "Haiku "+label)
	}
	Register(&d)
	Use(Lookup("haiku"))
	t.Cleanup(func() { Use(nil); delete(designs, "haiku") })
	on := ui.NewSignal(false)
	var button ui.Element
	tt := show(t, 300, 200, func() {
		button = Button("Save", func() {})
		Toggle(on, "Sync")
	})
	if h := button.LayoutBounds().H; h != 44 {
		t.Errorf("the button is %v high, want the design's 44", h)
	}
	click(t, tt, "Haiku Sync")
	if !on.Peek() {
		t.Error("the design's own toggle does nothing")
	}
}

func TestAppearance(t *testing.T) {
	a := ui.NewSignal(Dark)
	Use(Lookup("darwin"))
	t.Cleanup(func() { Use(nil) })
	tt := ui.NewTester(func() { SetupWith(a) }, 100, 100)
	t.Cleanup(tt.Close)
	tt.Frame()
	at := ui.Point{X: 50, Y: 50}
	if !near(tt.Image(), at, s.Hex("#1e1e1e")) {
		t.Error("not dark")
	}
	a.Set(Light)
	tt.Advance(time.Second)
	if !near(tt.Image(), at, s.Hex("#ffffff")) {
		t.Error("not light")
	}
}

// TestFolders has groups that are folders: they open and close, and have
// buttons and a menu of their own.
func TestFolders(t *testing.T) {
	Use(Lookup("darwin"))
	t.Cleanup(func() { Use(nil) })
	selected, did := ui.NewSignal("a1"), []string{}
	shut := map[string]*ui.Signal[bool]{"Alpha": ui.NewSignal(false), "Beta": ui.NewSignal(false)}
	folder := func(name string, items ...Item) Group {
		return Group{
			Title: name, Icon: "folder", Items: items, Empty: "Nothing in " + name, Collapsed: shut[name], Tooltip: "/" + name,
			Actions: func() { SmallIconButton("plus", "Add to "+name, func() { did = append(did, "add "+name) }) },
			Menu:    func(m *ui.Menu) { m.Item("Remove").OnClick(func() { did = append(did, "remove "+name) }) },
			Footer:  func() { Caption("More of " + name) },
		}
	}
	tt := show(t, 260, 500, func() {
		SourceList("Files", selected, func() []Group {
			return []Group{folder("Alpha", Item{ID: "a1", Label: "One"}, Item{ID: "a2", Label: "Two"}), folder("Beta", Item{ID: "b1", Label: "Three"})}
		})
	})
	if _, ok := tt.Find("Add to Alpha"); !ok {
		t.Error("the button is not there for assistive technology")
	}
	if err := tt.Hover("Alpha"); err != nil {
		t.Fatal(err)
	}
	click(t, tt, "Add to Alpha")
	if err := tt.RightClick("Beta"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("Remove"); err != nil {
		t.Fatal(err)
	}
	if fmt.Sprint(did) != "[add Alpha remove Beta]" || shut["Alpha"].Peek() || shut["Beta"].Peek() {
		t.Errorf("did %q, shut %v %v", did, shut["Alpha"].Peek(), shut["Beta"].Peek())
	}

	if err := tt.Focus("Files"); err != nil {
		t.Fatal(err)
	}
	key := func(k ui.Key, want string) {
		t.Helper()
		tt.Key(0, k)
		tt.Advance(time.Second)
		if got := selected.Peek(); got != want {
			t.Errorf("chose %q, want %q", got, want)
		}
	}
	key(ui.KeyDown, "a2")
	key(ui.KeyLeft, "a2")
	if !shut["Alpha"].Peek() || tt.HasText("Two") || tt.HasText("More of Alpha") {
		t.Errorf("Left leaves the folder open: %q", tt.Texts())
	}
	key(ui.KeyDown, "b1") // past what is hidden
	selected.Set("a2")
	key(ui.KeyRight, "a2")
	if !tt.HasText("Two") {
		t.Error("Right does not open the folder")
	}
	click(t, tt, "Alpha")
	if !shut["Alpha"].Peek() || tt.HasText("One") {
		t.Error("a click on the title does not close the folder")
	}
	if len(tt.Untracked()) > 0 {
		t.Errorf("untracked reads: %v", tt.Untracked())
	}
}

// TestSteadyNavigation chooses items around a content that stays: a chat,
// whose draft and focus do not go as another is opened.
func TestSteadyNavigation(t *testing.T) {
	Use(Lookup("darwin"))
	t.Cleanup(func() { Use(nil) })
	made, opened := 0, []string{}
	draft, selected, empty := ui.NewSignal(""), ui.NewSignal("a"), ui.NewSignal(false)
	var bar Toolbar
	var list ui.Element
	n := NewNavigation("Chats", selected, func() []Group {
		if empty.Get() {
			return []Group{{Empty: "No Chats"}}
		}
		return []Group{{Items: []Item{{ID: "a", Label: "First"}, {ID: "b", Label: "Second", Trailing: func() { Caption("busy") }}}}}
	}, func(string) {
		made++
		bar = ToolbarOver()
		// Made later than the content, and gone while there is nothing.
		ui.Show(func() bool { return !empty.Get() }, func() {
			list = ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
				Body(func() string { return "Chat " + selected.Get() })
				ui.Box().Style(s.Height(3000), s.NoShrink(true))
			})
			bar.Scrolls(list)
		}, nil)
		TextField(draft, "Message")
	})
	n.Steady = true
	n.PageTitle = func(id string) string { return "About " + id }
	n.OnOpen = func(id string) { opened = append(opened, id) }
	n.Tools = []func(string){
		func(string) {
			MenuButtonWith("Model", ButtonOptions{Kind: Plain, Icon: "plus"}, func(m *ui.Menu) { m.Item("Best") })
		},
		func(string) { SmallIconButton("plus", "New", func() {}) },
	}
	tt := show(t, 1000, 700, n.View)
	if !tt.HasText("busy") {
		t.Error("the item's trailing part is missing")
	}
	if bar.Height != Current().Metrics.Toolbar || bar.under.Get() {
		t.Errorf("toolbar of %v, scrolled %v", bar.Height, bar.under.Get())
	}

	if err := tt.Focus("Message"); err != nil {
		t.Fatal(err)
	}
	tt.Type("Hel")
	selected.Set("b") // as the app does, which is no choice of the user's
	tt.Advance(time.Second)
	tt.Type("lo")
	if draft.Peek() != "Hello" || made != 1 || len(opened) != 0 {
		t.Errorf("draft %q, content made %d times, opened %v", draft.Peek(), made, opened)
	}
	if !tt.HasText("Chat b") || !tt.HasText("About b") {
		t.Errorf("did not follow the choice: %v", tt.Texts())
	}

	click(t, tt, "Second") // chosen already
	click(t, tt, "First")
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyDown) // at the end
	if got := fmt.Sprint(opened); got != "[b a b]" {
		t.Errorf("opened %v, want [b a b]", got)
	}

	list.ScrollTo(0, 400)
	tt.Advance(time.Second)
	if !bar.under.Get() {
		t.Error("the toolbar does not know of what is under it")
	}
	empty.Set(true)
	tt.Advance(time.Second)
	if bar.under.Get() {
		t.Error("the toolbar frosts a list that went")
	}
	if !tt.HasText("No Chats") {
		t.Error("an empty group says nothing")
	}
	if got := tt.Untracked(); len(got) > 0 {
		t.Errorf("untracked reads: %v", got)
	}
}

// What the sidebar offers is beside the button showing it, once hidden.
func TestHiddenTools(t *testing.T) {
	n := NewNavigation("Items", ui.NewSignal("a"), func() []Group { return []Group{{Items: []Item{{ID: "a", Label: "Alpha"}}}} }, func(string) {})
	n.HiddenTools = func() { IconButton("plus", "Compose", func() {}) }
	tt := show(t, 1000, 700, n.View)
	if _, ok := tt.Find("Compose"); ok {
		t.Error("it shows beside the sidebar")
	}
	click(t, tt, "Hide Sidebar")
	tt.Frame()
	if _, ok := tt.Find("Compose"); !ok {
		t.Error("it does not show with the sidebar hidden")
	}
}

// TestSheetFor edits one item after another: what the sheet says is of the
// item, also as it goes, and only Done changes anything.
func TestSheetFor(t *testing.T) {
	each(t, func(t *testing.T) {
		item, name, done := ui.NewSignal(""), ui.NewSignal(""), []string{}
		tt := show(t, 500, 700, func() {
			SheetFor(item, func(v string) SheetOptions {
				return SheetOptions{Title: "Rename " + v, Done: "Rename", Cancel: true,
					Ready:  func() bool { return name.Get() != "" },
					OnDone: func() { done = append(done, v+" to "+name.Peek()) }}
			}, func(v string) {
				Body("Was " + v)
				TextField(name, "Name").AutoFocus()
			})
			ConfirmFor(item, func(v string) ConfirmOptions { return ConfirmOptions{Title: "Sure of " + v + "?", Action: "Yes"} })
		})
		edit := func(v string) {
			t.Helper()
			name.Set("")
			item.Set(v)
			tt.Advance(time.Second)
			if !tt.HasText("Rename "+v) || !tt.HasText("Was "+v) || !tt.HasText("Sure of "+v+"?") {
				t.Fatalf("shows %q for %s", tt.Texts(), v)
			}
			click(t, tt, "Yes") // closes both, as they are about the same
			if item.Peek() != "" || tt.HasText("Was "+v) {
				t.Fatalf("left %q with %q", item.Peek(), tt.Texts())
			}
		}
		edit("a")
		edit("b")
		edit("b") // the same again
		if len(done) != 0 {
			t.Errorf("did %q", done)
		}
		if len(tt.Untracked()) > 0 || len(tt.OwnedWrites()) > 0 {
			t.Errorf("untracked reads %v, writes %v", tt.Untracked(), tt.OwnedWrites())
		}
	})
}

// TestSheetReturn has Return press Done, once it can be.
func TestSheetReturn(t *testing.T) {
	each(t, func(t *testing.T) {
		item, name, done := ui.NewSignal(0), ui.NewSignal(""), []string{}
		tt := show(t, 500, 700, func() {
			SheetFor(item, func(v int) SheetOptions {
				return SheetOptions{Title: "Rename", Cancel: true, Ready: func() bool { return name.Get() != "" },
					OnDone: func() { done = append(done, fmt.Sprint(v, name.Peek())) }}
			}, func(int) { TextField(name, "Name").AutoFocus() })
		})
		item.Set(1)
		tt.Advance(time.Second)
		if !tt.Focused("Name") {
			t.Fatal("the field does not have the focus")
		}
		tt.Key(0, ui.KeyEnter)
		tt.Advance(time.Second)
		if item.Peek() != 1 || len(done) != 0 {
			t.Fatalf("Return closed it without a name: %q", done)
		}
		tt.Type("x")
		tt.Key(0, ui.KeyEnter)
		tt.Advance(time.Second)
		if item.Peek() != 0 || fmt.Sprint(done) != "[1x]" {
			t.Errorf("Return left item %d, did %q", item.Peek(), done)
		}
		item.Set(2)
		tt.Advance(time.Second)
		click(t, tt, "Cancel")
		if item.Peek() != 0 || len(done) != 1 {
			t.Errorf("Cancel left item %d, did %q", item.Peek(), done)
		}
		item.Set(3)
		tt.Advance(time.Second)
		tt.Key(0, ui.KeyEscape)
		tt.Advance(time.Second)
		if item.Peek() != 0 || len(done) != 1 {
			t.Errorf("Escape left item %d, did %q", item.Peek(), done)
		}
	})
}

func TestMatching(t *testing.T) {
	groups := []Group{
		{Title: "Fruit", Collapsed: ui.NewSignal(true), Footer: func() {}, Items: []Item{{ID: "1", Label: "Red Apple"}, {ID: "2", Label: "Pear"}}},
		{Title: "Colors", Items: []Item{{ID: "3", Label: "Red"}, {ID: "4", Label: "红色"}}},
	}
	for query, want := range map[string]string{
		"red": "13", "RED apple": "1", "fruit": "12", "fruit red": "1", "红": "4", "  ": "1234", "blue": "",
	} {
		got := ""
		found := Matching(groups, query)
		for _, g := range found {
			for _, it := range g.Items {
				got += it.ID
			}
			if strings.TrimSpace(query) != "" && (g.Collapsed != nil || g.Footer != nil) {
				t.Errorf("%q: a group is as it was", query)
			}
		}
		if got != want {
			t.Errorf("%q finds %q, want %q", query, got, want)
		}
		if want == "" && (len(found) != 1 || found[0].Empty == "") {
			t.Errorf("%q does not say that it found nothing", query)
		}
	}
	if len(groups[0].Items) != 2 || groups[0].Collapsed == nil {
		t.Error("the groups given changed")
	}
}

// TestSearchShape has the ends of a Mac's search field round, also with
// larger text, and the corners of Windows' nearly square.
func TestSearchShape(t *testing.T) {
	for name, round := range map[string]bool{"darwin": true, "windows": false} {
		t.Run(name, func(t *testing.T) {
			Use(Lookup(name))
			t.Cleanup(func() { Use(nil) })
			var field ui.Element
			tt := show(t, 300, 100, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20), s.Background(s.Hex("#ff0000"))).Children(func() {
					field = SearchField(ui.NewSignal(""), "Search").Element
				})
			})
			for _, scale := range []float32{1, 2} {
				tt.SetPreferences(ui.Preferences{TextScale: scale})
				tt.Advance(time.Second)
				r := field.LayoutBounds()
				// Outside a half circle of the field's height, inside a small corner.
				at := ui.Point{X: r.X + r.H*0.12, Y: r.Y + r.H*0.12}
				if got := near(tt.Image(), at, s.Hex("#ff0000")); got != round {
					t.Errorf("at scale %v, the corner of %v is round: %v, want %v", scale, r, got, round)
				}
			}
		})
	}
}

// TestSearch looks for an item in the sidebar, and opens it with the keys.
func TestSearch(t *testing.T) {
	each(t, func(t *testing.T) {
		n := navigation()
		n.Search = ui.NewSignal("")
		opened, did := []string{}, ""
		n.OnOpen = func(id string) { opened = append(opened, id) }
		groups := n.Groups
		n.Groups = func() []Group {
			g := groups()
			g[0].Items[1].Menu = func(m *ui.Menu) { m.Item("Rename…").OnClick(func() { did = "rename" }) }
			return g
		}
		touch := Current().Touch
		w := float32(1000)
		if touch {
			w = 390
		}
		tt := show(t, w, 700, n.View)
		tt.Advance(time.Second)
		if touch {
			click(t, tt, "More for Sent")
		} else if err := tt.RightClick("Sent"); err != nil {
			t.Fatal(err)
		}
		choose(t, tt, "Rename…")
		if did != "rename" {
			t.Fatalf("the row's menu did %q", did)
		}

		if !touch {
			n.SidebarHidden.Set(true)
			tt.Advance(time.Second)
		}
		n.FocusSearch()
		tt.Advance(time.Second)
		if !tt.Focused("Search") {
			t.Fatal("the field does not have the focus")
		}
		tt.Type("sen")
		tt.Advance(time.Second)
		if tt.HasText("Inbox") && touch || !tt.HasText("Sent") || !n.Searching() {
			t.Errorf("finds %q", tt.Texts())
		}
		if !touch {
			tt.Key(0, ui.KeyEnter)
			tt.Advance(time.Second)
			if n.Selected.Peek() != "sent/all" || !tt.Focused("Search") {
				t.Errorf("Return opened %q, focus in the field %v", n.Selected.Peek(), tt.Focused("Search"))
			}
			n.FocusSearch()
			tt.Type("box") // in place of what was there
			tt.Key(0, ui.KeyDown)
			tt.Advance(time.Second)
			if n.Search.Peek() != "box" || n.Selected.Peek() != "in box" || tt.Focused("Search") {
				t.Errorf("Down: query %q, opened %q", n.Search.Peek(), n.Selected.Peek())
			}
			if fmt.Sprint(opened) != "[sent/all in box]" {
				t.Errorf("opened %q", opened)
			}
			n.FocusSearch()
			tt.Type("nothing")
			tt.Advance(time.Second)
			if !tt.HasText("No Results") {
				t.Errorf("says %q", tt.Texts())
			}
		}
		n.FocusSearch()
		tt.Key(0, ui.KeyEscape)
		tt.Advance(time.Second)
		if n.Search.Peek() != "" || !tt.HasText("Sent") {
			t.Errorf("Escape leaves %q", n.Search.Peek())
		}
		if len(tt.Untracked()) > 0 || len(tt.OwnedWrites()) > 0 {
			t.Errorf("untracked reads %v, writes %v", tt.Untracked(), tt.OwnedWrites())
		}
	})
}
