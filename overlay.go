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
	// window's: half and nearly all by default.
	Detents []float32
	// Done labels the button that closes it, "Done" by default.
	Done   string
	OnDone func()
}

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
		open.Set(false)
		if o.OnDone != nil {
			o.OnDone()
		}
	}
	m := d.Metrics
	if d.Touch {
		if len(o.Detents) == 0 {
			o.Detents = []float32{0.5, 0.92}
		}
		mobile.Sheet(open, mobile.SheetOptions{Detents: o.Detents, Label: o.Title, Background: d.Colors.Raised}, func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(4, m.Margin, m.Margin), s.Gap(m.Margin)).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
					Title(o.Title).Style(s.Grow(1), s.MinWidth(0))
					ButtonWith(o.Done, ButtonOptions{Kind: Prominent}, done)
				})
				content()
			})
		})
		return
	}
	if o.Width == 0 {
		o.Width = 460
	}
	ui.DialogBase(open, func(backdrop, panel ui.Element) {
		backdrop.Style(scrim, s.Padding(24), ui.Animate(appear), s.Enter(s.Opacity(0)), s.Exit(s.Opacity(0)))
		panel.Label(o.Title).Style(raised(m.CardRadius+6), s.Width(o.Width), s.MaxWidth(s.Percent(100)), s.MaxHeight(s.Percent(100)), s.Overflow(s.Clip),
			ui.Animate(appear), s.Enter(s.Opacity(0), s.Scale(0.96)), s.Exit(s.Opacity(0)))
		ui.Column().Style(s.Width(s.Fill), s.Padding(18, 20, 14), s.NoShrink(true)).Children(func() { Title(o.Title) })
		ui.ScrollView().Style(s.Width(s.Fill), s.MinHeight(0)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(2, 20, 12), s.Gap(16)).Children(content)
		})
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Padding(10, 20, 18), s.NoShrink(true)).Children(func() {
			ButtonWith(o.Done, ButtonOptions{Kind: Prominent}, done)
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
	w, pad := float32(280), float32(16)
	if d.Touch {
		w, pad = 300, 20
	}
	ui.DialogBase(open, func(backdrop, panel ui.Element) {
		backdrop.Style(scrim, s.Padding(24), ui.Animate(appear), s.Enter(s.Opacity(0)), s.Exit(s.Opacity(0)))
		// A press outside chooses nothing: the question stays, with Return's
		// button.
		backdrop.KeepFocus().OnClick(func() {})
		panel.Role(ui.RoleAlertDialog).Label(o.Title).Style(raised(d.Metrics.CardRadius+8), s.Width(w), s.MaxWidth(s.Percent(100)), s.Padding(pad), s.Gap(6),
			ui.Animate(appear), s.Enter(s.Opacity(0), s.Scale(1.06)), s.Exit(s.Opacity(0)))
		Headline(o.Title)
		if o.Message != "" {
			Secondary(o.Message).Style(s.FontSize(d.Type.Callout))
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

// Popover shows more about anchor beside it while open is true. A press
// outside it closes it.
func Popover(anchor ui.Element, open *ui.Signal[bool], content func()) {
	d := Current()
	ui.Popover(anchor, open, func(panel ui.Element) {
		panel.Style(raised(d.Metrics.CardRadius), s.Padding(d.Metrics.Margin*0.7), s.Gap(10))
		content()
	}, ui.Placement{Align: s.Center, Offset: 8, EdgeMargin: 10})
}
