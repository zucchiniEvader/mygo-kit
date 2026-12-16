package kit

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var slide = &ui.Transition{Animation: ui.Animation{Duration: 180 * time.Millisecond, Ease: ui.EaseOut}, Colors: true, Pose: true}

// Toggle turns a setting on and off at once.
func Toggle(on *ui.Signal[bool], label string) ui.Element {
	d := Current()
	if d.Parts.Toggle != nil {
		return d.Parts.Toggle(on, label)
	}
	m := d.Metrics
	const inset = 2
	el := ui.SwitchBase(on).Label(label).Style(
		s.Width(m.SwitchW), s.Height(m.SwitchH), s.Radius(m.SwitchH/2), s.NoShrink(true),
		s.Background(func() s.Color {
			if on.Get() {
				return d.Colors.SwitchOn
			}
			return d.Colors.FillPressed
		}), ui.Animate(slide),
	)
	ui.Watch(on.Get, func(_, _ bool) { tick() })
	return el.Children(func() {
		h := m.SwitchH - 2*inset
		ui.Box().Style(
			s.Position(s.Absolute), s.Left(inset), s.Top(inset), s.Width(m.SwitchKnob), s.Height(h), s.Radius(h/2),
			s.Background(s.RGB(255, 255, 255)), s.Shadow(s.BoxShadow{Y: 1, Blur: 3, Color: s.RGBA(0, 0, 0, 0.2)}),
			s.Dynamic(func() s.Attr {
				if on.Get() {
					return s.X(m.SwitchW - m.SwitchKnob - 2*inset)
				}
				return s.X(0)
			}), ui.Animate(slide),
		)
	})
}

// Checkbox chooses something that applies later, or one of several.
func Checkbox(on *ui.Signal[bool], label string) ui.Element {
	d := Current()
	if !d.Touch {
		return ui.Checkbox(on, label)
	}
	return ui.CheckboxBase(on).Style(s.Gap(10), s.Align(s.Center), s.MinHeight(d.Metrics.Control)).Children(func() {
		ui.Show(on, func() {
			Icon("checkmark.circle.fill", 24, s.Palette.Accent)
		}, func() {
			Icon("circle", 24, s.Palette.TextMuted, LightWeight)
		})
		ui.Text(label)
	})
}

// Radios shows every option of a choice, of which one holds.
func Radios[T comparable](label string, value *ui.Signal[T], options ...Option[T]) ui.Element {
	d := Current()
	return ui.RadioGroup(func() {
		for _, o := range options {
			if !d.Touch {
				ui.Radio(value, o.Value, o.Label)
				continue
			}
			ui.RadioBase(value, o.Value).Style(s.Width(s.Fill), s.MinHeight(d.Metrics.SidebarRow), s.Align(s.Center)).Children(func() {
				ui.Text(o.Label).Style(s.Grow(1))
				ui.Show(func() bool { return value.Get() == o.Value }, func() {
					Icon("checkmark", 17, s.Palette.Accent, Semibold)
				})
			})
		}
	}).Label(label)
}

// Slider sets a value between lo and hi where its place matters more than
// its number.
func Slider(value *ui.Signal[float64], lo, hi float64, label string) ui.Element {
	d := Current()
	if d.Parts.Slider != nil {
		return d.Parts.Slider(value, lo, hi, label)
	}
	m := d.Metrics
	el := ui.SliderBase(value, lo, hi).Label(label).FocusRing(false).
		Style(s.Height(max(m.SliderKnobH+4, 20)), s.Width(180))
	el.Draw(func(p *ui.Painter, r ui.Rect) {
		at := float32(0)
		if hi > lo {
			at = float32(min(max((value.Peek()-lo)/(hi-lo), 0), 1))
		}
		y := r.Y + (r.H-m.SliderTrack)/2
		x := r.X + at*(r.W-m.SliderKnobW)
		p.Fill(ui.Rect{X: r.X, Y: y, W: r.W, H: m.SliderTrack}, d.Colors.FillPressed, m.SliderTrack/2)
		p.Fill(ui.Rect{X: r.X, Y: y, W: x - r.X + m.SliderKnobW/2, H: m.SliderTrack}, s.Palette.Accent, m.SliderTrack/2)
		knob := ui.Rect{X: x, Y: r.Y + (r.H-m.SliderKnobH)/2, W: m.SliderKnobW, H: m.SliderKnobH}
		p.Shadow(knob, m.SliderKnobH/2, 0, 1, 4, 0, s.RGBA(0, 0, 0, 0.25))
		p.Fill(knob, s.RGB(255, 255, 255), m.SliderKnobH/2)
		if el.FocusVisible() {
			p.FocusRing(knob, m.SliderKnobH/2)
		}
	})
	ui.Effect(func() { value.Get(); el.Repaint() })
	return el
}

// Stepper changes a number by step, between lo and hi. Show the number
// beside it.
func Stepper(value *ui.Signal[float64], lo, hi, step float64, label string) ui.Element {
	d := Current()
	if !d.Touch {
		return ui.Stepper(value, lo, hi, step).Label(label)
	}
	half := func(icon, name string, by float64, end func(v float64) bool) {
		ui.ButtonBase().Label(name+" "+label).Disabled(func() bool { return end(value.Get()) }).
			Style(s.Width(47), s.Height(32), s.Pressed(s.Background(d.Colors.FillPressed))).
			OnClick(func() { value.Set(min(max(value.Peek()+by, lo), hi)); tick() }).
			Children(func() { Icon(icon, 15, s.Palette.Text, Medium) })
	}
	return ui.Row().Role(ui.RoleGroup).Label(label).
		Style(s.Radius(16), s.Background(d.Colors.Fill), s.Overflow(s.Clip), s.NoShrink(true), s.Align(s.Center)).
		Children(func() {
			half("minus", "Decrease", -step, func(v float64) bool { return v <= lo })
			ui.Box().Style(s.Width(1), s.Height(18), s.Background(s.Palette.Border))
			half("plus", "Increase", step, func(v float64) bool { return v >= hi })
		})
}

// field is the face of what takes text.
func field() s.Attr {
	d := Current()
	st := s.Of(
		s.Width(s.Fill), s.Radius(d.Metrics.FieldRadius), s.Background(d.Colors.Field),
		s.BorderWidth(1), s.BorderColor(d.Colors.FieldBorder),
	)
	if d.Touch {
		return st
	}
	// AppKit rings the field taking the keys, however it got them.
	return s.Of(st, s.Focused(s.BorderColor(s.Palette.Accent), s.Shadow(s.BoxShadow{Spread: 2.5, Color: s.Palette.Focus})))
}

func line(t *ui.TextInputElement, placeholder string) *ui.TextInputElement {
	m := Current().Metrics
	t.Placeholder(placeholder).Label(placeholder).FocusRing(false).
		Style(field(), s.Height(m.Field), s.Padding(0, m.Field*0.3))
	return t
}

// TextField takes a line of text. The placeholder names it too, until
// Label says otherwise.
func TextField(value *ui.Signal[string], placeholder string) *ui.TextInputElement {
	return line(ui.TextInput(value), placeholder)
}

// SecureField is a TextField that hides what is typed.
func SecureField(value *ui.Signal[string], placeholder string) *ui.TextInputElement {
	return line(ui.TextInput(value).Password(true), placeholder)
}

// SearchField takes what to look for.
func SearchField(query *ui.Signal[string], placeholder string) *ui.TextInputElement {
	m := Current().Metrics
	t := ui.SearchField(query).Placeholder(placeholder)
	t.Label(placeholder).FocusRing(false).Style(field(), s.Height(m.Field), s.Radius(min(m.ControlRadius, m.Field/2)))
	return t
}

// TextArea takes lines of text, growing from min lines to max.
func TextArea(value *ui.Signal[string], placeholder string, min, max int) *ui.TextAreaElement {
	t := ui.TextArea(value).Placeholder(placeholder).Lines(min, max)
	pad := Current().Metrics.Field * 0.3
	t.Label(placeholder).FocusRing(false).Style(field(), s.Padding(pad*0.75, pad))
	return t
}
