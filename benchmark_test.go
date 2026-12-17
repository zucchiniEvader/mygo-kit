package kit

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// These benchmarks measure MyGo's CPU work through scene construction.
// A Tester neither submits to the GPU nor waits for display refresh.
func benchView(b *testing.B, design string, view func()) *ui.Tester {
	b.Helper()
	previous := current
	Use(Lookup(design))
	b.Cleanup(func() { Use(previous) })
	w, h := float32(980), float32(640)
	if Current().Touch {
		w, h = 402, 874
	}
	tt := ui.NewTester(func() { Setup(); view() }, w, h)
	b.Cleanup(tt.Close)
	tt.Advance(time.Second)
	b.ReportAllocs()
	return tt
}

func BenchmarkSliderFrame(b *testing.B) {
	for _, design := range []string{"darwin", "ios"} {
		b.Run(design, func(b *testing.B) {
			v := ui.NewSignal(0.0)
			tt := benchView(b, design, func() {
				Form(func() {
					Section("Audio", func() {
						Row("Volume", func() { Slider(v, 0, 1, "Volume") })
					})
				})
			})
			for b.Loop() {
				v.Set(1 - v.Peek())
				tt.Frame()
			}
		})
	}
}

func benchItems(n int) []Item {
	items := make([]Item, n)
	for i := range items {
		name := fmt.Sprintf("Note %05d", i)
		items[i] = Item{ID: name, Label: name}
	}
	return items
}

func BenchmarkListScroll(b *testing.B) {
	for _, design := range []string{"darwin", "ios"} {
		for _, n := range []int{1000, 10000} {
			b.Run(fmt.Sprintf("%s/%d", design, n), func(b *testing.B) {
				items := benchItems(n)
				selected := ui.NewSignal("")
				var list *ui.ListElement[Item, string]
				tt := benchView(b, design, func() {
					Frame(func() {
						list = List(items, func(it Item) string { return it.ID },
							func(it Item) string { return it.Label }, selected,
							func(it Item) { Body(it.Label) })
					})
				})
				// Reverse at each end so every measured frame scrolls.
				step := Current().Metrics.SidebarRow
				for b.Loop() {
					if !list.ScrollBy(step) {
						step = -step
						if !list.ScrollBy(step) {
							b.Fatal("list did not scroll")
						}
					}
					tt.Frame()
				}
			})
		}
	}
}

// Both queries match half the rows. Compare filtering alone to the same
// filter bound to a sidebar, including the resulting view update.
func BenchmarkSearch(b *testing.B) {
	for _, n := range []int{100, 1000, 10000} {
		items := benchItems(n)
		groups := []Group{{Title: "Notes", Items: items[:n/2]}, {Title: "Drafts", Items: items[n/2:]}}
		queries := [2]string{"notes", "drafts"}
		b.Run(fmt.Sprintf("Matching/%d", n), func(b *testing.B) {
			i := 0
			b.ReportAllocs()
			for b.Loop() {
				found := Matching(groups, queries[i])
				if len(found) != 1 || len(found[0].Items) != n/2 {
					b.Fatal("unexpected search result")
				}
				i ^= 1
			}
		})
		b.Run(fmt.Sprintf("SourceList/%d", n), func(b *testing.B) {
			q := ui.NewSignal(queries[0])
			selected := ui.NewSignal("")
			tt := benchView(b, "darwin", func() {
				SourceList("Files", selected, func() []Group { return Matching(groups, q.Get()) })
			})
			i := 0
			for b.Loop() {
				i ^= 1
				q.Set(queries[i])
				tt.Frame()
			}
		})
		// A lower bound for a virtualized sidebar. Each query matches one
		// group, so this control needs no headers or disclosure buttons.
		b.Run(fmt.Sprintf("FlatList/%d", n), func(b *testing.B) {
			q := ui.NewSignal(queries[0])
			selected := ui.NewSignal("")
			tt := benchView(b, "darwin", func() {
				Frame(func() {
					List(func() []Item { return Matching(groups, q.Get())[0].Items },
						func(it Item) string { return it.ID }, func(it Item) string { return it.Label },
						selected, func(it Item) { Body(it.Label) })
				})
			})
			q.Set(queries[1])
			tt.Frame()
			if !tt.HasText(items[n/2].Label) {
				b.Fatal("list did not switch groups")
			}
			i := 1
			for b.Loop() {
				i ^= 1
				q.Set(queries[i])
				tt.Frame()
			}
		})
	}
}

// BenchmarkChatStream updates the content of the last message, keeping
// message identities stable as an app streaming a reply would.
func BenchmarkChatStream(b *testing.B) {
	for _, design := range []string{"darwin", "ios"} {
		b.Run(design, func(b *testing.B) {
			items := ui.NewSignalFunc(benchItems(1000), nil)
			reply := ui.NewSignal("Working")
			last := items.Peek()[999].ID
			tt := benchView(b, design, func() {
				Chat(items, func(it Item) string { return it.ID }, func(it Item) {
					if it.ID == last {
						Body(reply)
					} else {
						Body(it.Label)
					}
				}, ChatOptions{Foot: func() { Composer(ui.NewSignal(""), ComposerOptions{}) }})
			})
			if !tt.HasText("Working") {
				b.Fatal("last message not mounted")
			}
			lines := [...]string{"Working", "Working on the next part of the answer. This text may wrap onto another line."}
			i := 0
			for b.Loop() {
				i ^= 1
				reply.Set(lines[i])
				tt.Frame()
			}
		})
	}
}
