package kit

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// WithMenu makes el a button that opens a menu, which menu fills. On macOS
// and Windows it is the system's. On iOS it is drawn as UIKit's UIMenu, with
// what is Danger in red: MyGo shows an action sheet there, which is for
// something else. Use it in place of el.Menu.
func WithMenu(el ui.Element, menu func(m *ui.Menu)) ui.Element {
	if makeMenu := Current().Parts.Menu; makeMenu != nil {
		return makeMenu(el, menu, false)
	}
	if !Current().Touch {
		return el.Menu(menu)
	}
	shown, show := touchMenu(el, menu, fill)
	return el.Role(ui.RoleMenuButton).Expanded(shown).OnClick(func() {
		if shown.Peek() {
			shown.Set(false)
			return
		}
		show()
	})
}

// withContextMenu gives el a menu for a long press or a secondary click, as
// WithMenu's.
func withContextMenu(el ui.Element, menu func(m *ui.Menu)) ui.Element {
	if makeMenu := Current().Parts.Menu; makeMenu != nil {
		return makeMenu(el, menu, true)
	}
	if !Current().Touch {
		return el.ContextMenu(menu)
	}
	// By the start of el's bottom, and no larger: a tap on el closes it.
	_, show := touchMenu(el, menu, s.Of(s.Left(16), s.Bottom(0), s.Width(1), s.Height(1)))
	// One without items shows nothing: this tells of all that asks for a
	// menu, a long press, a click and VoiceOver.
	return el.PopoverMenu(func(*ui.Menu) { show() })
}

// corner is where a menu unfolds from: the side of its button, and above or
// below it.
type corner struct{ end, above bool }

// touchMenu gives el a menu that shows by the part of el at places. It
// returns whether the menu shows, and what shows it.
//
// MyGo's own, opened by a tap on its button, starts with its first item
// highlighted in the accent, as for the keyboard. UIKit's starts with none,
// and grays the one under the finger. So it hangs from a box in el that
// takes no tap, and whose theme has that gray for an accent.
func touchMenu(el ui.Element, menu func(m *ui.Menu), at s.Attr) (shown *ui.Signal[bool], show func()) {
	c := ui.Current()
	shown = ui.NewSignal(false)
	from := ui.NewSignal[*corner](nil) // nil until it first shows
	el.Children(func() {
		ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0)).PassThrough(true).AccessHidden(true).Children(func() {
			ui.DynamicOn(from.Get, func(by *corner) {
				if by == nil {
					return
				}
				place := ui.Placement{Offset: 8, EdgeMargin: 12}
				if by.end {
					place.Align = s.End
				}
				if by.above {
					place.Side = ui.SideTop
				}
				ui.Themed(func() *ui.Theme { return quiet(c.Theme()) }).Style(s.Position(s.Absolute), at, s.Background(s.Transparent)).PassThrough(true).Children(func() {
					ui.Box().Style(fill).PassThrough(true).
						PopoverMenuButton(dressed(menu, *by), ui.PopoverMenuButtonOptions{Placement: place, Open: shown}).TabStop(false)
				})
			})
		})
	})
	return shown, func() {
		b, window := el.Bounds(), ui.Untrack(c.Size().Get)
		c.Post(func() {
			by := corner{end: b.X+b.W/2 > window.Width/2, above: b.Y+b.H/2 > window.Height*2/3}
			if was := from.Peek(); was == nil || *was != by {
				from.Set(&by)
			}
			c.Post(func() { shown.Set(true) })
		})
	}
}

// quiet is t with the gray of a pressed row for an accent. It is black or
// white let through, on which MyGo finds any text to read well, and keeps
// what is Danger red.
func quiet(t *ui.Theme) *ui.Theme {
	q := *t
	q.Accent = s.RGBA(0, 0, 0, 0.08)
	if t.Dark {
		q.Accent = s.RGBA(255, 255, 255, 0.12)
	}
	q.AccentText, q.InactiveAccent = t.Text, q.Accent
	return &q
}

var unfold = &ui.Transition{
	Animation: ui.Animation{Spring: ui.SpringOptions{Duration: 320 * time.Millisecond, Bounce: 0.15}},
	Opacity:   true, Pose: true, ExitDuration: 160 * time.Millisecond, ExitEase: ui.EaseOut,
}

// dressed is menu with the look of iOS 27's: rows 40 high on a pane with
// corners of 34, which stands off the content by its shadow.
func dressed(menu func(m *ui.Menu), from corner) func(m *ui.Menu) {
	x, y := float32(0), float32(0)
	if from.end {
		x = 1
	}
	if from.above {
		y = 1
	}
	return func(m *ui.Menu) {
		m.Style(
			s.Padding(10), s.Radius(34), s.MinWidth(220), s.BorderWidth(0.5),
			s.Background(s.LightDark(s.Hex("#fafafc"), s.Hex("#242426"))),
			s.BorderColor(s.LightDark(s.RGBA(0, 0, 0, 0.1), s.RGBA(255, 255, 255, 0.16))),
			s.Shadow(s.BoxShadow{Y: 8, Blur: 48, Color: s.LightDark(s.RGBA(0, 0, 0, 0.25), s.RGBA(0, 0, 0, 0.45))}),
			s.Origin(x, y), ui.Animate(unfold), s.Enter(s.Opacity(0), s.Scale(0.6)), s.Exit(s.Opacity(0), s.Scale(0.85)),
		)
		// A finger does not hover, which is what highlights a row: the press does.
		m.ItemStyle(s.MinHeight(40), s.Padding(8, 14), s.Gap(10), s.Radius(20), s.Pressed(s.Background(s.Palette.Accent)))
		m.SeparatorStyle(s.Margin(10, 14))
		menu(m)
	}
}
