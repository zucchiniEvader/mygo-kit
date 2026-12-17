package kit

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/mobile"
)

var appear = &ui.Transition{Animation: ui.Animation{Duration: 180 * time.Millisecond, Ease: ui.EaseOut}, Opacity: true, Pose: true}

// raised is the face of what floats over the window.
func raised(radius float32) s.Attr {
	return s.Of(
		s.Background(Current().Colors.Raised), s.Radius(radius),
		s.BorderWidth(1), s.BorderColor(s.LightDark(s.RGBA(0, 0, 0, 0.08), s.RGBA(255, 255, 255, 0.12))),
		s.Shadow(s.BoxShadow{Y: 12, Blur: 44, Color: s.RGBA(0, 0, 0, 0.28)}),
	)
}

var scrim = s.Background(s.LightDark(s.RGBA(0, 0, 0, 0.18), s.RGBA(0, 0, 0, 0.4)))

// SheetOptions are how a Sheet looks.
type SheetOptions struct {
	Title string
	// Width is the sheet's on a desktop, 460 by default.
	Width float32
	// Detents are the heights it rests at on a phone, as fractions of the
	// window height. Defaults to half and nearly full, or nearly full
	// alone at accessibility text sizes.
	Detents []float32
	// Done labels the button that closes it, "Done" by default, which Return
	// presses too.
	Done   string
	OnDone func()
	// Ready holds while Done can be pressed, which is always without it.
	Ready func() bool
	// Cancel has another button, which closes the sheet without OnDone: for
	// one whose Done changes something.
	Cancel bool
}

func (o SheetOptions) notReady() bool { return o.Ready != nil && !o.Ready() }

// Sheet asks for something in a panel over the window while open is true:
// from the bottom on phones, in the middle on desktops.
func Sheet(open *ui.Signal[bool], o SheetOptions, content func()) {
	d := Current()
	if d.Parts.Sheet != nil {
		d.Parts.Sheet(open, o, content)
		return
	}
	if o.Done == "" {
		o.Done = say("done")
	}
	done := func() {
		if ui.Untrack(o.notReady) {
			return
		}
		open.Set(false)
		if o.OnDone != nil {
			o.OnDone()
		}
	}
	// What has the focus has Return first, as a button or a field with lines.
	returns := func(k ui.KeyEvent) bool {
		if k.Key != ui.KeyEnter || k.Mods != 0 {
			return false
		}
		done()
		return true
	}
	m := d.Metrics
	if d.Touch {
		touchSheet(open, o, done, returns, content)
		return
	}
	if o.Width == 0 {
		o.Width = 460
	}
	ui.DialogBase(open, func(backdrop, panel ui.Element) {
		backdrop.Style(scrim, s.Padding(24), ui.Animate(appear), s.Enter(s.Opacity(0)), s.Exit(s.Opacity(0)))
		panel.Label(o.Title).Style(raised(m.CardRadius+6), s.Width(o.Width), s.MaxWidth(s.Percent(100)), s.MaxHeight(s.Percent(100)), s.Overflow(s.Clip),
			ui.Animate(appear), s.Enter(s.Opacity(0), s.Scale(0.96)), s.Exit(s.Opacity(0)))
		panel.OnKey(returns)
		ui.Column().Style(s.Width(s.Fill), s.Padding(18, 20, 14), s.NoShrink(true)).Children(func() { Title(o.Title) })
		ui.ScrollView().Style(s.Width(s.Fill), s.MinHeight(0)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(2, 20, 12), s.Gap(16)).Children(content)
		})
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Gap(8), s.Padding(10, 20, 18), s.NoShrink(true)).Children(func() {
			if o.Cancel {
				Button(say("cancel"), func() { open.Set(false) })
			}
			ButtonWith(o.Done, ButtonOptions{Kind: Prominent}, done).Disabled(o.notReady)
		})
	})
}

// touchSheet is the Sheet of phones and tablets: from the bottom where the
// window is narrow, and a card in the middle where it is wide, as UIKit's
// form sheet.
func touchSheet(open *ui.Signal[bool], o SheetOptions, done func(), returns func(ui.KeyEvent) bool, content func()) {
	d := Current()
	m := d.Metrics
	autoHeight := len(o.Detents) == 0
	if autoHeight {
		o.Detents = []float32{0.5, 0.92}
	}
	if o.Width == 0 {
		o.Width = 540
	}
	c := ui.Current()
	head := func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8), s.NoShrink(true), s.Dynamic(func() s.Attr {
			if stackLabels(c) {
				return s.Direction(s.Vertical)
			}
			return s.Attr{}
		})).OnKey(returns).Children(func() {
			title := s.Dynamic(func() s.Attr {
				if stackLabels(c) {
					return s.Of(s.Width(s.Fill), s.TextAlign(s.Center))
				}
				return s.Of(s.Grow(1), s.MinWidth(0), s.SingleLine(true))
			})
			if o.Cancel {
				Button(say("cancel"), func() { open.Set(false) })
				Headline(o.Title).Style(title, s.TextAlign(s.Center))
			} else {
				Title(o.Title).Style(title)
			}
			ButtonWith(o.Done, ButtonOptions{Kind: Prominent}, done).Disabled(o.notReady)
		})
	}
	// The system draws its bar over all the window shows, a sheet too: the
	// tallest stops below it.
	safe, size := c.SafeArea(), c.Size()
	detents := func() []float32 {
		most := float32(0.92)
		if h := size.Get().Height; h > 0 {
			most = min(most, 1-(safe.Get().Top+6)/h)
		}
		if autoHeight && stackLabels(c) {
			return []float32{most}
		}
		var out []float32
		for _, at := range o.Detents {
			if at = min(at, most); len(out) == 0 || at != out[len(out)-1] {
				out = append(out, at)
			}
		}
		return out
	}
	ui.Show(Compact, func() {
		opts := mobile.SheetOptions{DetentsFunc: detents, Label: o.Title, Background: d.Colors.Raised}
		if !d.SolidSurfaces {
			opts.Background, opts.NoGrabber = s.Transparent, true
		}
		mobile.Sheet(open, opts, func() {
			// UIKit's sheet has a larger corner than the default mobile panel.
			if !d.SolidSurfaces {
				ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Top(0), s.Height(s.Percent(220)),
					s.Background(d.Colors.Raised), s.Radius(sheetRadius))
				ui.Box().Style(s.Width(36), s.Height(5), s.Radius(2.5), s.Background(s.Palette.TextMuted.Alpha(0.35)),
					s.AlignSelf(s.Center), s.NoShrink(true), s.Margin(6, 0, 7))
			}
			ui.ScrollView().Style(s.Width(s.Fill), s.MinHeight(0), s.Grow(1)).OnKey(returns).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Padding(4, m.Margin, m.Margin), s.Gap(m.Margin), s.NoShrink(true)).Children(func() {
					head()
					content()
				})
			})
		})
	}, func() {
		ui.DialogBase(open, func(backdrop, panel ui.Element) {
			backdrop.Style(scrim, s.Padding(24), ui.Animate(appear), s.Enter(s.Opacity(0)), s.Exit(s.Opacity(0)))
			radius := float32(sheetRadius)
			if d.SolidSurfaces {
				radius = m.CardRadius
			}
			panel.Label(o.Title).Style(
				s.Background(d.Colors.Raised), s.Radius(radius), s.Overflow(s.Clip),
				s.Shadow(s.BoxShadow{Y: 15, Blur: 75, Color: s.RGBA(0, 0, 0, 0.18)}),
				s.Width(o.Width), s.MaxWidth(s.Percent(100)), s.MinHeight(min(o.Width, 320)), s.MaxHeight(s.Percent(100)),
				ui.Animate(rise), s.Enter(s.Opacity(0), s.Y(60)), s.Exit(s.Opacity(0), s.Y(60)),
			)
			panel.OnKey(returns)
			ui.Column().Style(s.Width(s.Fill), s.Padding(m.Margin, m.Margin*1.25, 0), s.NoShrink(true)).Children(head)
			ui.ScrollView().Style(s.Width(s.Fill), s.MinHeight(0)).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Padding(m.Margin, m.Margin*1.25, m.Margin*1.5), s.Gap(m.Margin)).Children(content)
			})
		})
	})
}

// sheetRadius is the corner of iOS 27's sheets.
const sheetRadius = 34

var rise = &ui.Transition{Animation: ui.Animation{Spring: ui.SpringOptions{Duration: 420 * time.Millisecond}}, Opacity: true, Pose: true}

// SheetFor is a Sheet about what item holds, as the note to rename: it shows
// while that is not the zero value, which item is again once it closes. The
// options and the content are made each time.
func SheetFor[T comparable](item *ui.Signal[T], options func(v T) SheetOptions, content func(v T)) {
	showFor(item, func(open *ui.Signal[bool], v T) { Sheet(open, options(v), func() { content(v) }) })
}

// ConfirmFor is a Confirm about what item holds, as the note to delete. It
// shows as a SheetFor does.
func ConfirmFor[T comparable](item *ui.Signal[T], options func(v T) ConfirmOptions) {
	showFor(item, func(open *ui.Signal[bool], v T) { Confirm(open, options(v)) })
}

// showFor makes what show does anew each time item comes to hold something.
// It stays until the next, to be seen going.
func showFor[T comparable](item *ui.Signal[T], show func(open *ui.Signal[bool], v T)) {
	type shown struct {
		v    T
		time int
		open *ui.Signal[bool]
	}
	var none T
	now := ui.NewSignal(shown{})
	ui.Watch(item.Get, func(v, _ T) {
		last := now.Peek()
		if last.open != nil {
			last.open.Set(false)
		}
		if v != none {
			now.Set(shown{v, last.time + 1, ui.NewSignal(true)})
		}
	})
	ui.DynamicOn(now.Get, func(it shown) {
		if it.open == nil {
			return
		}
		show(it.open, it.v)
		ui.Watch(it.open.Get, func(open, _ bool) {
			if !open && now.Peek() == it && item.Peek() == it.v {
				item.Set(none)
			}
		})
	})
}

// ConfirmOptions are what a Confirm asks.
type ConfirmOptions struct {
	Title, Message string
	// Action is what its main button says and OnAction does.
	Action   string
	OnAction func()
	// Destructive shows that it deletes something: Return then does not
	// choose it.
	Destructive bool
	// Cancel is what the other button says, "Cancel" by default.
	Cancel string
}

// Confirm asks before something happens, while open is true.
func Confirm(open *ui.Signal[bool], o ConfirmOptions) {
	d := Current()
	if d.Parts.Confirm != nil {
		d.Parts.Confirm(open, o)
		return
	}
	if o.Cancel == "" {
		o.Cancel = say("cancel")
	}
	if d.Touch && !d.SolidSurfaces {
		alert(open, o)
		return
	}
	ui.DialogBase(open, func(backdrop, panel ui.Element) {
		backdrop.Style(scrim, s.Padding(24), ui.Animate(appear), s.Enter(s.Opacity(0)), s.Exit(s.Opacity(0)))
		// A press outside chooses nothing: the question stays, with Return's
		// button.
		backdrop.KeepFocus().OnClick(func() {})
		panel.Role(ui.RoleAlertDialog).Label(o.Title).Style(raised(d.Metrics.CardRadius+8), s.Width(280), s.MaxWidth(s.Percent(100)), s.Padding(16), s.Gap(6),
			ui.Animate(appear), s.Enter(s.Opacity(0), s.Scale(1.06)), s.Exit(s.Opacity(0)))
		Headline(o.Title)
		if o.Message != "" {
			Secondary(o.Message).Style(fontSize(d.Type.Callout))
		}
		kind := Prominent
		if o.Destructive {
			kind = Destructive
		}
		ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Padding(12, 0, 0, 0)).Children(func() {
			half := s.Of(s.Grow(1), s.Width(0))
			cancel := ButtonWith(o.Cancel, ButtonOptions{}, func() { open.Set(false) }).Style(half)
			act := ButtonWith(o.Action, ButtonOptions{Kind: kind}, func() {
				open.Set(false)
				if o.OnAction != nil {
					o.OnAction()
				}
			}).Style(half)
			if o.Destructive {
				cancel.AutoFocus()
			} else {
				act.AutoFocus()
			}
		})
	})
}

// alert is the Confirm of iOS 27: on glass, its text at the start, over two
// capsules 48 high.
func alert(open *ui.Signal[bool], o ConfirmOptions) {
	const high, pad = 48, 14
	ui.DialogBase(open, func(backdrop, panel ui.Element) {
		backdrop.Style(scrim, s.Padding(24), ui.Animate(appear), s.Enter(s.Opacity(0)), s.Exit(s.Opacity(0)))
		backdrop.KeepFocus().OnClick(func() {}) // chooses nothing, as on a desktop
		onGlass(panel, high/2+pad, false).Role(ui.RoleAlertDialog).Label(o.Title).Style(
			s.Width(300), s.MaxWidth(s.Percent(100)), s.Padding(pad),
			ui.Animate(pop), s.Enter(s.Opacity(0), s.Scale(1.15)), s.Exit(s.Opacity(0)),
		)
		ui.Column().Style(s.Width(s.Fill), s.Padding(8, 8, 24), s.Gap(10)).Children(func() {
			Headline(o.Title)
			if o.Message != "" {
				Body(o.Message)
			}
		})
		kind := Prominent
		if o.Destructive {
			kind = Destructive
		}
		c := ui.Current()
		ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Dynamic(func() s.Attr {
			if stackLabels(c) {
				return s.Direction(s.Vertical)
			}
			return s.Attr{}
		})).Children(func() {
			face := s.Of(s.MinHeight(high), s.Radius(high/2), s.Dynamic(func() s.Attr {
				if stackLabels(c) {
					return s.Width(s.Fill)
				}
				return s.Of(s.Grow(1), s.Width(0))
			}))
			cancel := ButtonWith(o.Cancel, ButtonOptions{}, func() { open.Set(false) }).Style(face)
			act := ButtonWith(o.Action, ButtonOptions{Kind: kind}, func() {
				open.Set(false)
				if o.OnAction != nil {
					o.OnAction()
				}
			}).Style(face)
			if o.Destructive {
				cancel.AutoFocus()
			} else {
				act.AutoFocus()
			}
		})
	})
}

var pop = &ui.Transition{Animation: ui.Animation{Spring: ui.SpringOptions{Duration: 350 * time.Millisecond}}, Opacity: true, Pose: true, ExitDuration: 160 * time.Millisecond, ExitEase: ui.EaseOut}

// Popover shows more about anchor beside it while open is true. A press
// outside it closes it.
func Popover(anchor ui.Element, open *ui.Signal[bool], content func()) {
	d := Current()
	ui.Popover(anchor, open, func(panel ui.Element) {
		panel.Style(raised(d.Metrics.CardRadius), s.Padding(d.Metrics.Margin*0.7), s.Gap(10))
		content()
	}, ui.Placement{Align: s.Center, Offset: 8, EdgeMargin: 10})
}
