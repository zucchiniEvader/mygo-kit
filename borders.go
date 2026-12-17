package kit

import (
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// An observer belongs to its window. Only the window's UI thread writes
// this map and its signals, including when the OS posts on another thread.
var borders = map[*ui.Context]*ui.Signal[bool]{}

func observeBorders(c *ui.Context) {
	if !mygo.App.IsReady() {
		return
	}
	var on *ui.Signal[bool]
	initial, stop := systemBorders(func(v bool) { c.Post(func() { on.Set(v) }) })
	if stop == nil {
		return
	}
	on = ui.NewSignal(initial)
	borders[c] = on
	ui.OnCleanup(func() { stop(); delete(borders, c) })
}

func controlBorder() s.Attr {
	c := ui.Current()
	on, additional := borders[c], Current().ShowBorders
	return s.Dynamic(func() s.Attr {
		if c.Preferences().HighContrast || on != nil && on.Get() || additional != nil && additional() {
			return s.Of(s.BorderWidth(1), s.BorderColor(s.Palette.TextMuted))
		}
		return s.Attr{}
	})
}
