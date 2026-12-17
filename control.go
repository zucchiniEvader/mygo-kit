package kit

import (
	"cmp"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var slide = &ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut}, Colors: true}

// Toggle turns a setting on and off at once.
func Toggle(on *ui.Signal[bool], label string) ui.Element {
	d := Current()
	if d.Parts.Toggle != nil {
		return d.Parts.Toggle(on, label)
	}
	m := d.Metrics
	// A knob is at most 2 from the track's edges, and never higher than wide.
	h := min(m.SwitchH-4, m.SwitchKnob)
	inset := (m.SwitchH - h) / 2
	el := ui.SwitchBase(on).Label(label).Style(
		s.Width(m.SwitchW), s.Height(m.SwitchH), s.Radius(m.SwitchH/2), s.NoShrink(true),
		s.Background(func() s.Color {
			if on.Get() {
				return d.Colors.SwitchOn
			}
			return d.Colors.SwitchOff
		}), ui.Animate(slide), controlBorder(),
	)
	ui.Watch(on.Get, func(_, _ bool) { tick() })
	down := ui.NewSignal(false)
	el.OnPress(func(on bool) { down.Set(on) })
	at := ui.Spring(func() float32 {
		if on.Get() {
			return 1
		}
		return 0
	}, switchSpring)
	knob := newLens(el, down, at, lens{
		color: s.RGB(255, 255, 255), growX: 10.5, growY: 7, shadow: s.BoxShadow{Y: 1, Blur: 3, Color: s.RGBA(0, 0, 0, 0.12)},
	})
	return el.Draw(func(p *ui.Painter, r ui.Rect) {
		x := r.X + inset + at.Peek()*(r.W-m.SwitchKnob-2*inset)
		knob.paint(p, ui.Rect{X: x, Y: r.Y + inset, W: m.SwitchKnob, H: h})
	})
}

// Checkbox chooses something that applies later, or one of several.
func Checkbox(on *ui.Signal[bool], label string) ui.Element {
	d := Current()
	if !d.Touch {
		return ui.Checkbox(on, label)
	}
	return ui.CheckboxBase(on).Label(label).Style(s.NoShrink(false), s.MinWidth(0), s.MaxWidth(s.Percent(100)), s.Gap(10), s.Align(s.Center), s.MinHeight(d.Metrics.Control)).Children(func() {
		ui.Show(on, func() {
			Icon("checkmark.circle.fill", 24, s.Palette.Accent)
		}, func() {
			Icon("circle", 24, s.Palette.TextMuted, LightWeight)
		})
		ui.Text(label).Style(s.MinWidth(0))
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
				ui.Text(o.Label).Style(s.Grow(1), s.MinWidth(0))
				ui.Show(func() bool { return value.Get() == o.Value }, func() {
					Icon("checkmark", 17, s.Palette.Accent, Semibold)
				})
			})
		}
	}).Label(label)
}

// Choice is a row of Choices.
type Choice[T comparable] struct {
	Value T
	Label string
	// Note is a word or two at the end of the row, as Recommended.
	Note string
}

// Choices are Radios whose options are rows, for those of more than a word
// or two: what one says wraps, and a press anywhere on it chooses it.
func Choices[T comparable](label string, value *ui.Signal[T], choices ...Choice[T]) ui.Element {
	return ui.RadioGroup(func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
			for _, c := range choices {
				choiceRow(ui.RadioBase(value, c.Value), "largecircle.fill.circle", "circle",
					func() bool { return value.Get() == c.Value }, c.Label, c.Note)
			}
		})
	}).Label(label).Style(s.Width(s.Fill))
}

// CheckRow is a Checkbox that is a row as those of Choices, for a choice of
// any number. note may be empty.
func CheckRow(on *ui.Signal[bool], label, note string) ui.Element {
	return choiceRow(ui.CheckboxBase(on), "checkmark.square.fill", "square", on.Get, label, note)
}

func choiceRow(row ui.Element, on, off string, chosen func() bool, label, note string) ui.Element {
	d := Current()
	face := d.Colors.Card
	if d.Touch {
		// They are on a card already: another under those not chosen would
		// look as the chosen one does.
		face = s.Transparent
	}
	return row.Label(label).Style(
		s.Width(s.Fill), s.MinHeight(d.Metrics.SidebarRow), s.Align(s.Center), s.Gap(10), s.Padding(8, 10), s.Radius(d.Metrics.RowRadius+1),
		s.Background(face), s.Hover(s.Background(d.Colors.Fill)), s.Checked(s.Background(d.Colors.Selected)),
	).Children(func() {
		ui.Show(chosen, func() { Icon(on, d.Metrics.Icon, s.Palette.Accent) }, func() { Icon(off, d.Metrics.Icon, s.Palette.TextMuted) })
		if note == "" {
			ui.Text(label).Style(s.Grow(1), s.MinWidth(0))
			return
		}
		c := ui.Current()
		ui.Row().Style(s.MinWidth(0), s.Grow(1), s.Dynamic(func() s.Attr {
			if textScale(c) > 1.3 || c.Size().Get().Width < 360 {
				return s.Of(s.Direction(s.Vertical), s.Align(s.Start), s.Gap(4))
			}
			return s.Of(s.Align(s.Center), s.Gap(10))
		})).Children(func() {
			ui.Text(label).Style(s.Grow(1), s.MinWidth(0))
			ui.Text(note).Style(fontSize(d.Type.Callout), s.TextColor(s.Palette.TextMuted), s.MaxWidth(s.Percent(100)))
		})
	})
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
		Style(s.Height(max(m.SliderKnobH+4, 20, m.SliderHeight)), s.Width(180))
	down := ui.NewSignal(false)
	el.OnPress(func(on bool) { down.Set(on) })
	thumb := newLens(el, down, nil, lens{
		color: s.RGB(255, 255, 255), growX: 10.5, growY: 7, shadow: s.BoxShadow{Y: 1, Blur: 6, Color: s.RGBA(0, 0, 0, 0.2)},
	})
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
		thumb.paint(p, knob)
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
	half := func(icon, word string, by float64, end func(v float64) bool) {
		ui.ButtonBase().Label(sayWith(word, "label", label)).Disabled(func() bool { return end(value.Get()) }).
			Style(s.Width(46.5), s.Height(32), s.Pressed(s.Background(d.Colors.FillPressed))).
			OnClick(func() { value.Set(min(max(value.Peek()+by, lo), hi)); tick() }).
			Children(func() { Icon(icon, 15, s.Palette.Text, Medium) })
	}
	return ui.Row().Role(ui.RoleGroup).Label(label).
		Style(s.Radius(16), s.Background(d.Colors.Fill), controlBorder(), s.Overflow(s.Clip), s.NoShrink(true), s.Align(s.Center)).
		Children(func() {
			half("minus", "decrease", -step, func(v float64) bool { return v <= lo })
			ui.Box().Style(s.Width(1), s.Height(18), s.Background(s.Palette.Border))
			half("plus", "increase", step, func(v float64) bool { return v >= hi })
		})
}

// field is the face of what takes text, filled.
func field() s.Attr {
	d := Current()
	st := s.Of(
		s.Width(s.Fill), s.Radius(d.Metrics.FieldRadius), s.Background(d.Colors.Field),
		s.BorderWidth(1), s.BorderColor(d.Colors.FieldBorder), controlBorder(),
	)
	// AppKit rings the field taking the keys, however it got them.
	return s.Of(st, s.Focused(s.BorderColor(s.Palette.Accent), s.Shadow(s.BoxShadow{Spread: 2.5, Color: s.Palette.Focus})))
}

// unlit takes away the border, which MyGo lights with the focus: in UIKit
// only the caret shows which field has the keys.
var unlit = s.Of(s.BorderWidth(0), s.CaretColor(s.Palette.Accent), s.PlaceholderColor(s.LightDark(s.RGBA(60, 60, 67, 0.3), s.RGBA(235, 235, 245, 0.3))))

// faceOf is the face of a field of a form. UIKit draws none in a row: the
// card of the Section is the field's. One by itself is such a card.
func faceOf(height, pad float32) s.Attr {
	d := Current()
	if !d.Touch || d.SolidSurfaces {
		return s.Of(field(), s.MinHeight(height), s.Padding(pad*0.75, pad))
	}
	face := s.Of(s.Width(s.Fill), s.Radius(0), s.Background(s.Transparent), s.MinHeight(d.Metrics.FormRow*0.7), s.Padding(6, 0), unlit)
	if section != nil {
		return face
	}
	return s.Of(face, s.Radius(d.Metrics.CardRadius), s.Background(d.Colors.Card), s.MinHeight(max(height, d.Metrics.FormRow)), s.Padding(14, d.Metrics.FormRow*0.3), controlBorder())
}

func line(t *ui.TextInputElement, placeholder string) *ui.TextInputElement {
	m := Current().Metrics
	t.Placeholder(placeholder).Label(placeholder).FocusRing(false).Style(faceOf(m.Field, m.Field*0.3))
	if !Current().Touch || Current().SolidSurfaces {
		t.Style(s.Height(lineHeight(m.Field, Current().Type.Body)), s.Padding(0, m.Field*0.3))
	}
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

// SearchField takes what to look for. On iOS it is of Liquid Glass, as
// UISearchBar's, but for one in a Section.
func SearchField(query *ui.Signal[string], placeholder string) *ui.TextInputElement {
	d := Current()
	m := d.Metrics
	if d.Touch && !d.SolidSurfaces {
		return glassSearch(query, placeholder)
	}
	t := ui.SearchField(query).Placeholder(placeholder)
	t.Label(placeholder).FocusRing(false).Style(field(), s.MinHeight(m.Field), s.Padding(0, 26, 0, 28), s.Height(lineHeight(m.Field, d.Type.Body)), s.Radius(cmp.Or(m.SearchRadius, m.ControlRadius)))
	return t
}

func glassSearch(query *ui.Signal[string], placeholder string) *ui.TextInputElement {
	d := Current()
	h := d.Metrics.Field
	t := ui.TextInputBase(query).Placeholder(placeholder).Search().ReturnKey(ui.ReturnSearch)
	t.Label(placeholder).FocusRing(false).Style(s.Width(s.Fill), s.Height(lineHeight(h, d.Type.Body)), s.Padding(0, 40), s.Radius(h/2), s.CaretColor(s.Palette.Accent))
	if section != nil {
		t.Style(s.Background(d.Colors.Field), controlBorder())
	} else {
		onGlass(t.Element, h/2, true)
	}
	// Escape empties it, and an empty one leaves Escape to what holds it.
	t.OnKey(func(k ui.KeyEvent) bool {
		if k.Key != ui.KeyEscape || k.Mods != 0 || query.Peek() == "" {
			return false
		}
		query.Set("")
		return true
	})
	mark := s.Of(s.Position(s.Absolute), s.Top(0), s.Bottom(0), s.Justify(s.Center))
	t.Children(func() {
		ui.Column().Style(mark, s.Left(12)).Children(func() { Icon("magnifyingglass", 20, s.Palette.Text) })
		ui.Show(func() bool { return query.Get() != "" }, func() {
			ui.Column().Style(mark, s.Right(0), s.Width(h), s.Align(s.Center)).Role(ui.RoleButton).Label(say("clear")).
				OnClick(func() { query.Set("") }).
				Children(func() { Icon("xmark.circle.fill", 17, s.Palette.TextMuted) })
		}, nil)
	})
	return t
}

// TextArea takes lines of text, growing from min lines to max.
func TextArea(value *ui.Signal[string], placeholder string, min, max int) *ui.TextAreaElement {
	t := ui.TextArea(value).Placeholder(placeholder).Lines(min, max)
	t.Label(placeholder).FocusRing(false).Style(faceOf(0, Current().Metrics.Field*0.3))
	return t
}
