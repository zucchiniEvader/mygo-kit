package kit

import (
	"fmt"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// A chat shows its end, clear of what floats over it, and follows it.
func TestChat(t *testing.T) {
	each(t, func(t *testing.T) {
		items, text, notice := ui.NewSignalFunc([]string{}, nil), ui.NewSignal(""), ui.NewSignal(false)
		more, sent := ui.NewSignal(false), 0
		var chat *ChatView
		n := NewNavigation("Chats", ui.NewSignal("a"), func() []Group { return []Group{{Items: []Item{{ID: "a", Label: "First"}}}} }, func(string) {
			chat = Chat(items, func(v string) string { return v }, func(v string) {
				Body(v)
				if v == "row 0" {
					Disclosure("More", more, func() { Body("Details of it") })
				}
			}, ChatOptions{
				Empty: func() { Empty(EmptyOptions{Title: "Nothing Yet"}) },
				Foot: func() {
					ui.Show(notice, func() { Banner(BannerOptions{Message: "Careful"}) }, nil)
					Composer(text, ComposerOptions{OnSend: func() { sent++ }})
				},
			})
		})
		n.Tools = []func(string){func(string) { IconButton("plus", "Add", func() {}) }}
		w, h := float32(1000), float32(700)
		if Current().Touch {
			w, h = 400, 800
		}
		tt := show(t, w, h, n.View)
		if Current().Touch {
			click(t, tt, "First")
		}
		if !tt.HasText("Nothing Yet") {
			t.Fatalf("an empty chat says %v", tt.Texts())
		}
		chat.ScrollToEnd() // of nothing
		chat.HoldPlace()

		add := func(upTo int) {
			for i := len(items.Peek()); i < upTo; i++ {
				items.Set(append(items.Peek()[:i:i], fmt.Sprint("row ", i)))
				tt.Frame()
			}
			tt.Advance(time.Second)
		}
		clear := func(when, row string) {
			t.Helper()
			r, ok := tt.Find(row)
			field, _ := tt.Find("Message")
			if !ok || r.Y+r.H > field.Y {
				t.Errorf("%s: %s is at %v (%v), the field at %v", when, row, r, ok, field)
			}
			if l := chat.list.LayoutBounds(); l.Y+l.H < field.Y+field.H {
				t.Errorf("%s: the rows end at %v, rather than go on under the field at %v", when, l, field)
			}
		}
		add(1)
		if r, _ := tt.Find("row 0"); !Current().Touch && r.Y < Current().Metrics.Toolbar {
			t.Errorf("the first row is at %v, under the toolbar", r)
		}
		click(t, tt, "More")
		if !tt.HasText("Details of it") {
			t.Error("the fold does not open")
		}
		add(60)
		clear("at the end", "row 59")
		text.Set("1\n2\n3\n4\n5")
		tt.Advance(time.Second)
		clear("with a long message", "row 59")
		notice.Set(true)
		tt.Advance(time.Second)
		clear("with a notice", "row 59")
		add(80)
		clear("with more rows", "row 79")

		// On a phone the tools are below the field.
		field, _ := tt.Find("Send")
		if tool, ok := tt.Find("Add"); Current().Touch && (!ok || tool.Y < field.Y+field.H) {
			t.Errorf("the tool at %v (%v) covers the field at %v", tool, ok, field)
		}
		if got := tt.Untracked(); len(got) > 0 {
			t.Errorf("untracked reads: %v", got)
		}
	})
}

// A fold opened at the end grows down, its line staying in place, also one
// made after its row. Once the end shows again the chat follows it.
func TestChatFolds(t *testing.T) {
	each(t, func(t *testing.T) {
		items, late, open := ui.NewSignalFunc([]int{}, nil), ui.NewSignal(false), ui.NewSignal(false)
		var chat *ChatView
		tt := show(t, 400, 600, func() {
			chat = Chat(items, func(v int) int { return v }, func(v int) {
				Body(fmt.Sprint("row ", v))
				if v == 39 {
					ui.Show(late, func() {
						Disclosure("More", open, func() { ui.Box().Style(s.Height(300), s.NoShrink(true)) })
					}, nil)
				}
			}, ChatOptions{Foot: func() { Body("The foot") }})
		})
		for i := range 40 {
			items.Set(append(items.Peek()[:i:i], i))
		}
		tt.Advance(time.Second)
		late.Set(true)
		tt.Advance(time.Second)
		was, ok := tt.Find("More")
		if !ok {
			t.Fatal("no fold")
		}
		click(t, tt, "More")
		tt.Advance(time.Second)
		if now, _ := tt.Find("More"); !open.Peek() || now.Y != was.Y {
			t.Errorf("open: %v, the line went from %v to %v", open.Peek(), was, now)
		}
		chat.ScrollToEnd()
		tt.Advance(time.Second)
		items.Set(append(items.Peek()[:40:40], 40))
		tt.Advance(time.Second)
		foot, _ := tt.Find("The foot")
		if r, ok := tt.Find("row 40"); !ok || r.Y+r.H > foot.Y {
			t.Errorf("the new end is at %v (%v), the foot at %v", r, ok, foot)
		}
	})
	if len(chats) > 0 {
		t.Errorf("%d chats are kept once gone", len(chats))
	}
}

// What a phone's page ends with comes out from under its tools.
func TestToolsCoverNothing(t *testing.T) {
	Use(Lookup("ios"))
	t.Cleanup(func() { Use(nil) })
	var page ui.Element
	n := NewNavigation("Items", ui.NewSignal("a"), func() []Group { return []Group{{Items: []Item{{ID: "a", Label: "Alpha"}}}} }, func(string) {
		page = Page(func() {
			ui.Box().Style(s.Height(2000), s.NoShrink(true))
			Body("The end")
		})
	})
	n.Tools = []func(string){func(string) { IconButton("plus", "Add", func() {}) }}
	tt := show(t, 400, 800, n.View)
	click(t, tt, "Alpha")
	page.ScrollTo(0, 1e6)
	tt.Advance(time.Second)
	end, ok := tt.Find("The end")
	tool, _ := tt.Find("Add")
	if !ok || end.Y+end.H > tool.Y {
		t.Errorf("the end at %v (%v), the tool at %v", end, ok, tool)
	}
}

// TestNoticeOverChat has a notice show clear of the composer.
func TestNoticeOverChat(t *testing.T) {
	each(t, func(t *testing.T) {
		items, text := ui.NewSignalFunc([]string{"Hello"}, nil), ui.NewSignal("")
		var c *ui.Context
		tt := show(t, 390, 700, func() {
			c = ui.Current()
			Chat(items, func(v string) string { return v }, func(v string) { Body(v) }, ChatOptions{
				Foot: func() { Composer(text, ComposerOptions{}) },
			})
		})
		tt.Advance(time.Second)
		Notify(c, Notice{Message: "Gone", Action: "Undo"})
		tt.Advance(time.Second)
		notice, ok := tt.Find("Gone")
		field, _ := tt.Find("Message")
		if !ok || notice.Y+notice.H > field.Y {
			t.Errorf("the notice ends at %v, over a field from %v", notice.Y+notice.H, field.Y)
		}
		text.Set(strings.Repeat("line\n", 5)) // it grows
		tt.Advance(time.Second)
		notice, _ = tt.Find("Gone")
		if field, _ = tt.Find("Message"); notice.Y+notice.H > field.Y {
			t.Errorf("the notice ends at %v, over a field from %v as it grew", notice.Y+notice.H, field.Y)
		}
	})
}

// Beside a sidebar, the notice is in the middle of the chat.
func TestNoticeBesideSidebar(t *testing.T) {
	Use(Lookup("darwin"))
	t.Cleanup(func() { Use(nil) })
	text := ui.NewSignal("")
	var c *ui.Context
	n := NewNavigation("Chats", ui.NewSignal("a"), func() []Group { return nil }, func(string) {
		Chat(ui.NewSignalFunc([]string{"Hello"}, nil), func(v string) string { return v }, func(v string) { Body(v) }, ChatOptions{
			Foot: func() { Composer(text, ComposerOptions{}) },
		})
	})
	tt := show(t, 1000, 700, func() { c = ui.Current(); n.View() })
	tt.Advance(time.Second)
	Notify(c, Notice{Message: "Gone"})
	for _, sidebar := range []float32{230, 0} {
		tt.Advance(time.Second)
		r, _ := tt.Find("Gone")
		if got, want := r.X+r.W/2, sidebar+(1000-sidebar)/2; got < want-3 || got > want+3 {
			t.Errorf("with a sidebar of %v the notice is at %v, want %v", sidebar, got, want)
		}
		n.SidebarHidden.Set(true)
	}
}
