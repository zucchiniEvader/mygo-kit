package kit

import (
	"slices"

	"github.com/egoist/mygo/plugins/glass"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ChatOptions are what is around the rows of a Chat.
type ChatOptions struct {
	// Width is how wide the rows and the foot grow, 760 by default.
	Width float32
	// Foot makes what floats over the end of the rows, one below another:
	// notices, and a Composer last.
	Foot func()
	// Empty makes what shows in the middle while there are no rows, usually
	// an Empty.
	Empty func()
}

// ChatView is a Chat that shows.
type ChatView struct {
	list chatList
	// window is the one it is in, area the part of it it fills, and foot how
	// much of its bottom is covered.
	window *ui.Context
	area   ui.Element
	foot   *ui.Signal[float32]
}

type chatList interface {
	Valid() bool
	ScrollToEnd()
	HoldPlace()
	LayoutBounds() ui.Rect
}

// ScrollToEnd shows the last row, and those that come from then on.
func (c *ChatView) ScrollToEnd() {
	if c.list != nil && c.list.Valid() {
		c.list.ScrollToEnd()
	}
}

// HoldPlace keeps what shows where it is as a row changes its height, which
// a chat showing its end otherwise follows. A Disclosure does it itself.
func (c *ChatView) HoldPlace() {
	if c.list != nil && c.list.Valid() {
		c.list.HoldPlace()
	}
}

// chats are those that show.
var chats []*ChatView

// chatIn is the one a window shows last, nil where it has none.
func chatIn(window *ui.Context) *ChatView {
	for _, c := range slices.Backward(chats) {
		if c.window == window {
			return c
		}
	}
	return nil
}

// holdPlaceAt keeps the chat el shows in, if any, where it is as el changes
// its height. It goes by where el is, as a part of a row is often made
// later than the row.
func holdPlaceAt(el ui.Element) {
	r, window := el.LayoutBounds(), ui.Current()
	for _, c := range chats {
		if c.window != window || c.list == nil || !c.list.Valid() {
			continue
		}
		l := c.list.LayoutBounds()
		if r.X >= l.X && r.X < l.X+l.W && r.Y+r.H > l.Y && r.Y < l.Y+l.H-c.foot.Peek() {
			c.HoldPlace()
		}
	}
}

// Chat fills a content with rows from the oldest to the newest, as the
// messages of a conversation. It shows the end and follows it as rows come
// and grow, until the user scrolls away from it. The rows go under the
// toolbar and under the foot, and come clear of both at the ends. Make it in
// Navigation's Content itself. row is made once for an item: what changes in
// it is in signals.
func Chat[T any, K comparable](items *ui.Signal[[]T], key func(T) K, row func(item T), o ChatOptions) *ChatView {
	const gap, first = 8, 12
	m, bar := Current().Metrics, over
	if o.Width == 0 {
		o.Width = 760
	}
	foot := ui.NewSignal[float32](0)
	chat := &ChatView{window: ui.Current(), foot: foot}
	chats = append(chats, chat)
	ui.OnCleanup(func() { chats = slices.DeleteFunc(chats, func(c *ChatView) bool { return c == chat }) })
	centered := s.Of(s.Width(s.Fill), s.Align(s.Center), s.NoShrink(true))
	column := s.Of(s.Width(s.Fill), s.MaxWidth(o.Width))

	chat.area = ui.Box().Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill))
	chat.area.Children(func() {
		ui.Show(func() bool { return len(items.Get()) == 0 }, func() {
			ui.Column().Style(fill, s.Align(s.Center), s.Justify(s.Center),
				s.Padding(func() s.Edges { return s.Pad(bar.Height, 0, foot.Get(), 0) })).Children(func() {
				if o.Empty != nil {
					o.Empty()
				}
			})
		}, func() {
			list := ui.List(items, key, func(item T, r ui.ListRow) {
				ui.Column().Style(centered, s.Padding(func() s.Edges {
					top, bottom := float32(gap), float32(gap)
					if r.Index() == 0 {
						top = bar.Height + first
					}
					if r.Index() == len(items.Get())-1 {
						bottom += foot.Get()
					}
					return s.Pad(top, m.Margin, bottom, m.Margin)
				})).Children(func() {
					ui.Column().Style(column).Children(func() { row(item) })
				})
			}).FollowEnd()
			list.Style(fill)
			chat.list = list
			bar.Scrolls(list.Element)
			ui.Watch(foot.Get, func(h, _ float32) { list.ScrollbarInsets(s.Pad(bar.Height, 0, h, 0)) })
		})
		if o.Foot == nil {
			foot.Set(bar.Below)
			return
		}
		floating := ui.Column().Style(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Bottom(0)).Children(func() {
			// Text fades out below the foot, rather than showing in the gap,
			// down to the edge of a phone's screen.
			safe, d := ui.Current().SafeArea(), Current()
			fade := ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Dynamic(func() s.Attr {
				end := safe.Get().Bottom
				return s.Of(s.Bottom(-end), s.Height(m.Margin*1.6+bar.Below+end))
			}))
			if d.SolidSurfaces {
				fade.Style(s.Background(d.Colors.Grouped))
			} else {
				edge := glass.ScrollEdge{Bottom: true}
				if d.Touch {
					edge.Background = d.Colors.Grouped
				}
				fade.Material(edge)
			}
			ui.Column().Style(centered, s.Padding(m.Margin*0.3, m.Margin, m.Margin*0.8+bar.Below)).Children(func() {
				ui.Column().Style(column, s.Gap(gap)).Children(o.Foot)
			})
		})
		ui.Watch(floating.Size().Get, func(v, _ ui.Size) { foot.Set(v.Height) })
	})
	return chat
}
