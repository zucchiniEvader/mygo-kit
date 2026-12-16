package kit

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Card sets content apart from what is around it.
func Card(fn func()) ui.Element {
	d := Current()
	return ui.Column().Style(s.Width(s.Fill), s.Padding(d.Metrics.Margin*0.8), s.Gap(8), s.Radius(d.Metrics.CardRadius), s.Background(d.Colors.Card)).Children(fn)
}

// Badge is a count or a state in a few letters, in color, the theme's
// muted one when not set.
func Badge[V ui.StringValue](v V, color s.Color) ui.Element {
	d := Current()
	bg := d.Colors.Fill
	ink := s.Palette.TextMuted
	if color.IsSet() {
		bg, ink = color.Alpha(0.16), color
	}
	h := d.Type.Footnote * 1.65
	return ui.Text(v).Style(s.FontSize(d.Type.Footnote), s.FontWeight(s.Semibold), s.TextColor(ink), s.SingleLine(true),
		s.Padding(d.Type.Footnote*0.2, h*0.42), s.Radius(h/2), s.Background(bg), s.NoShrink(true))
}

// Dot is a state as a color, beside what says it in words.
func Dot[C s.Color | func() s.Color](color C) ui.Element {
	size := float32(math.Round(float64(Current().Metrics.Icon * 0.47)))
	el := ui.Box().Style(s.Width(size), s.Height(size), s.Radius(size/2), s.NoShrink(true)).AccessHidden(true)
	switch c := any(color).(type) {
	case s.Color:
		el.Style(s.Background(c))
	case func() s.Color:
		el.Style(s.Background(c))
	}
	return el
}

// CodeBox shows code, or what a command printed. It grows to 180 DIPs and
// scrolls from there; give it another MaxHeight for more.
func CodeBox[V ui.StringValue](label string, v V) ui.Element {
	return ui.ScrollView().Label(label).Style(s.Width(s.Fill), s.MaxHeight(180), s.Padding(8, 10), s.Radius(8), s.Background(Current().Colors.Fill)).
		Children(func() { Code(v).Selectable() })
}

// Disclosure shows what fn makes while open, below a line that opens and
// closes it. In a row of a Chat it grows down, its line staying in place.
func Disclosure(label string, open *ui.Signal[bool], fn func()) ui.Element {
	d := Current()
	var el ui.Element
	if !d.Touch {
		el = ui.Collapsible(label, open, fn)
	} else {
		el = ui.Column().Style(s.Width(s.Fill), s.NoShrink(true)).Children(func() {
			parts := ui.CollapsibleBase(open)
			parts.Trigger.Label(label).Style(s.Width(s.Fill), s.MinHeight(d.Metrics.SidebarRow), s.Align(s.Center), s.Gap(8), s.Pressed(s.Opacity(0.5))).Children(func() {
				ui.Text(label).Style(s.Grow(1), s.MinWidth(0), s.SingleLine(true))
				ui.Show(open, func() {
					Icon("chevron.down", d.Metrics.Icon*0.7, s.Palette.Accent, Semibold)
				}, func() {
					Icon("chevron.right", d.Metrics.Icon*0.7, s.Palette.Accent, Semibold)
				})
			})
			parts.Panel(func(panel ui.Element) {
				panel.Style(s.Width(s.Fill), s.Gap(8), s.Padding(4, 0, 8))
				fn()
			})
		})
	}
	was := open.Peek()
	ui.Watch(open.Get, func(now, _ bool) {
		if now != was {
			was = now
			holdPlaceAt(el)
		}
	})
	return el
}

// Progress is how much of something is done, from 0 to 1; a negative value
// is work of unknown length.
func Progress[V ui.FloatValue](value V, label string) ui.Element {
	d := Current()
	h := d.Metrics.SliderTrack
	return ui.ProgressBar(value).Label(label).Style(s.Width(s.Fill), s.Height(h), s.Radius(h/2), s.Background(d.Colors.FillPressed))
}

// Spinner shows that something short is going on.
func Spinner(label string) ui.Element { return ui.Spinner().Label(label) }

// EmptyOptions are what an Empty says.
type EmptyOptions struct {
	Icon, Title, Message string
	// Action labels a button doing what fills the place.
	Action   string
	OnAction func()
}

// Empty fills a place that has nothing to show yet.
func Empty(o EmptyOptions) ui.Element {
	d := Current()
	return ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.Align(s.Center), s.Justify(s.Center), s.Gap(6), s.Padding(d.Metrics.Margin)).Children(func() {
		icon := o.Icon
		if icon == "" {
			icon = "tray"
		}
		Icon(icon, d.Type.LargeTitle*1.6, s.Palette.TextMuted, LightWeight)
		Title(o.Title).Style(s.TextAlign(s.Center), s.Margin(6, 0, 0, 0))
		if o.Message != "" {
			Secondary(o.Message).Style(s.TextAlign(s.Center), s.MaxWidth(340))
		}
		if o.Action != "" {
			ui.Box().Style(s.Padding(10, 0, 0, 0)).Children(func() { Button(o.Action, o.OnAction) })
		}
	})
}

// Tone is what a Banner or a Notice is about.
type Tone int

const (
	Info Tone = iota
	Success
	Warning
	Failure
)

func (t Tone) look() (icon string, color s.Color) {
	switch t {
	case Success:
		return "checkmark.circle.fill", s.Palette.Success
	case Warning:
		return "exclamationmark.triangle.fill", s.Palette.Warning
	case Failure:
		return "exclamationmark.triangle.fill", s.Palette.Danger
	}
	return "info.circle.fill", s.Palette.Accent
}

// BannerOptions are what a Banner says.
type BannerOptions struct {
	Tone     Tone
	Message  string
	Action   string
	OnAction func()
	// OnClose, when set, shows a button closing it.
	OnClose func()
}

// Banner tells about a state that stays until something is done.
func Banner(o BannerOptions) ui.Element {
	d := Current()
	icon, color := o.Tone.look()
	return ui.Row().Role(ui.RoleStatus).Label(o.Message).Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8), s.NoShrink(true),
		s.MinHeight(d.Metrics.FormRow), s.Padding(6, 8, 6, 12), s.Radius(d.Metrics.CardRadius), s.Background(color.Alpha(0.12))).Children(func() {
		Icon(icon, d.Metrics.Icon+2, color)
		ui.Text(o.Message).Selectable().Style(s.Grow(1), s.MinWidth(0))
		if o.Action != "" {
			ButtonWith(o.Action, ButtonOptions{Kind: Plain}, o.OnAction)
		}
		if o.OnClose != nil {
			SmallIconButton("xmark", say("close"), o.OnClose)
		}
	})
}

// Divider parts what is above it from what is below.
func Divider() ui.Element {
	return ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(s.Palette.Border), s.NoShrink(true)).AccessHidden(true)
}

// Notice is the outcome of what the user just did, shown for a while.
type Notice struct {
	Tone    Tone
	Message string
	// Action labels a button, as Undo.
	Action   string
	OnAction func()
}

// above is the chat, in each window, over whose foot the notices are.
var above = map[*ui.Context]*ui.Signal[*ChatView]{}

// Notify shows n near the bottom of the window, over the foot of a Chat.
// Call it on the main thread with the window's context, as ui.Current gives
// it in the view.
func Notify(c *ui.Context, n Notice) {
	if at := above[c]; at != nil {
		at.Set(chatIn(c))
	}
	t := ui.Toast{Title: n.Message, Action: n.Action, OnAction: n.OnAction}
	if n.Action != "" {
		t.Timeout = 8 * time.Second
	}
	if n.Tone != Info {
		t.Type = [...]string{"", "success", "warning", "error"}[n.Tone]
	}
	c.AddToast(t)
}

// notices places and draws what Notify shows.
func notices() {
	d := Current()
	safe, up := ui.Current().SafeArea(), float32(20)
	if d.Touch {
		up += d.Metrics.IconButton + 12 // over a page's tools
	}
	window, chat := ui.Current(), ui.NewSignal[*ChatView](nil)
	above[window] = chat
	ui.OnCleanup(func() { delete(above, window) })
	ui.ToastViewportBase(func(v ui.Element) {
		v.Style(s.Position(s.Absolute), s.Align(s.Center), s.Gap(8), s.Padding(0, 16), s.Dynamic(func() s.Attr {
			var left, right float32
			clear := up
			if c := chat.Get(); c != nil && c.area.Valid() {
				clear = max(clear, c.foot.Get()+4)
				c.area.Size().Get() // it moves as its size changes
				r := c.area.LayoutBounds()
				left, right = r.X, max(window.Size().Get().Width-r.X-r.W, 0)
			}
			return s.Of(s.Left(left), s.Right(right), s.Bottom(safe.Get().Bottom+clear))
		}))
	}, func(t ui.ToastParts) {
		tone := map[string]Tone{"success": Success, "warning": Warning, "error": Failure}[t.Type]
		h := max(d.Metrics.Control+10, 38)
		t.Root.Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8), s.MinHeight(h), s.Padding(6, h*0.4), s.Radius(h/2),
			s.Background(s.LightDark(s.Hex("#ffffff"), s.Hex("#3a3a3c"))), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
			s.Shadow(s.BoxShadow{Y: 4, Blur: 18, Color: s.RGBA(0, 0, 0, 0.18)}),
			ui.Animate(appear), s.Enter(s.Opacity(0), s.Y(12)), s.Exit(s.Opacity(0)))
		if t.Type != "" {
			icon, color := tone.look()
			Icon(icon, d.Metrics.Icon+1, color)
		}
		ui.Text(t.Title).Style(s.MinWidth(0))
		if t.Action != "" {
			t.ActionButton().Style(s.Padding(2, 4), s.TextColor(s.Palette.Accent), s.FontWeight(s.Semibold), s.Pressed(s.Opacity(0.5))).
				Children(func() { ui.Text(t.Action) })
		}
	})
}
