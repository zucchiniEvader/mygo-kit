package kit

import (
	"math"
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ButtonKind is how much a button stands out.
type ButtonKind int

const (
	Bordered    ButtonKind = iota // the usual one
	Prominent                     // what the user most likely wants; one a view
	Destructive                   // deletes or cannot be undone
	Plain                         // text alone, as within a row
)

// ButtonOptions are how a button looks.
type ButtonOptions struct {
	Kind ButtonKind
	// Icon is the SF Symbol before the label.
	Icon string
	// Large makes it a screen's main action, Fill as wide as its parent.
	Large, Fill bool
}

// Button is a button that says what it does.
func Button[V ui.StringValue](label V, onClick func()) ui.Element {
	return ButtonWith(label, ButtonOptions{}, onClick)
}

// ButtonWith is Button with options.
func ButtonWith[V ui.StringValue](label V, o ButtonOptions, onClick func()) ui.Element {
	d := Current()
	say := text(label)
	if d.Parts.Button != nil {
		return d.Parts.Button(say, o, onClick)
	}
	h, pad := d.Metrics.Control, d.Metrics.Control*0.45
	if o.Large {
		h, pad = d.Metrics.ControlLarge, d.Metrics.ControlLarge*0.45
	}
	face := s.Of(s.Background(d.Colors.Fill), s.Hover(s.Background(d.Colors.FillHover)), s.Pressed(s.Background(d.Colors.FillPressed)))
	ink, weight := s.Palette.Text, s.Medium
	switch o.Kind {
	case Prominent:
		face = s.Of(s.Background(s.Palette.Accent), s.Hover(s.Background(s.Palette.AccentHover)), s.Pressed(s.Background(s.Palette.AccentPressed)))
		ink = s.Palette.AccentText
	case Destructive:
		ink = s.Palette.Danger
	case Plain:
		pad = 4
		face = s.Pressed(s.Opacity(0.5))
		ink, weight = s.Palette.Accent, s.Regular
	}
	el := ui.ButtonBase().Style(
		s.Height(h), s.Padding(0, pad), s.Gap(6), s.Radius(min(d.Metrics.ControlRadius, h/2)), s.NoShrink(true),
		s.TextColor(ink), s.FontWeight(weight), face,
	).OnClick(onClick).Children(func() {
		if o.Icon != "" {
			Icon(o.Icon, d.Metrics.Icon, ink, Medium)
		}
		ui.Text(say).Style(s.SingleLine(true))
	})
	if o.Fill {
		el.Style(s.Width(s.Fill))
	}
	return el
}

// IconButton is a button of a symbol alone. label names it for assistive
// technology and its tooltip.
func IconButton(icon, label string, onClick func()) ui.Element {
	d := Current()
	ink := s.Palette.TextMuted
	if d.Touch {
		ink = s.Palette.Text
	}
	return iconButton(icon, label, d.Metrics.IconButton, d.Metrics.Icon, Regular, ink, onClick)
}

// SmallIconButton is an IconButton beside small text, as in the header of a
// list.
func SmallIconButton(icon, label string, onClick func()) ui.Element {
	m := Current().Metrics
	return iconButton(icon, label, m.IconButton*0.8, m.Icon*0.72, Semibold, s.Palette.TextMuted, onClick)
}

func iconButton(icon, label string, size, glyph float32, weight Weight, ink s.Color, onClick func()) ui.Element {
	d := Current()
	return ui.ButtonBase().Label(label).Tooltip(label).OnClick(onClick).Style(
		s.Width(size), s.Height(size), s.Radius(min(d.Metrics.ControlRadius, size/2)), s.NoShrink(true),
		s.Hover(s.Background(d.Colors.FillHover)), s.Pressed(s.Background(d.Colors.FillPressed)),
	).Children(func() { Icon(icon, glyph, ink, weight) })
}

// RoundButton is a button of a symbol alone that stands out, as the one
// that sends a message. label names it as an IconButton's does.
func RoundButton(icon, label string, onClick func()) ui.Element {
	d := Current()
	size, glyph := d.Metrics.Control, d.Metrics.Icon*0.87
	if strings.HasSuffix(icon, ".fill") {
		glyph *= 0.85 // solid, it weighs more than strokes do
	}
	return ui.ButtonBase().Label(label).Tooltip(label).OnClick(onClick).Style(
		s.Width(size), s.Height(size), s.Radius(size/2), s.NoShrink(true),
		s.Background(s.Palette.Accent), s.Hover(s.Background(s.Palette.AccentHover)), s.Pressed(s.Background(s.Palette.AccentPressed)),
		s.Disabled(s.Background(gray(0.5))),
	).Children(func() { Icon(icon, float32(math.Round(float64(glyph))), s.Palette.AccentText, Bold) })
}

// tick is the light tap phones give as a control changes.
func tick() {
	if Current().Touch {
		mygo.Haptics.Light()
	}
}

// MenuButton opens a menu, as WithMenu does, which menu fills.
func MenuButton[V ui.StringValue](label V, menu func(m *ui.Menu)) ui.Element {
	return MenuButtonWith(label, ButtonOptions{}, menu)
}

// MenuButtonWith is MenuButton with options. A Plain one has no face, as in
// a ToolGroup.
func MenuButtonWith[V ui.StringValue](label V, o ButtonOptions, menu func(m *ui.Menu)) ui.Element {
	d := Current()
	el := popUp(text(label), o, s.Palette.Text, menu)
	if o.Kind != Plain {
		el.Style(s.Background(d.Colors.Fill))
	}
	return el
}

func popUp(say func() string, o ButtonOptions, ink s.Color, menu func(m *ui.Menu)) ui.Element {
	d := Current()
	h := d.Metrics.Control
	if o.Large {
		h = d.Metrics.ControlLarge
	}
	el := WithMenu(ui.ButtonBase(), menu).Style(
		s.Height(h), s.Padding(0, 10), s.Gap(5), s.Radius(min(d.Metrics.ControlRadius, h/2)), s.TextColor(ink),
		s.Hover(s.Background(d.Colors.FillHover)), s.Pressed(s.Background(d.Colors.FillPressed)),
	).Children(func() {
		if o.Icon != "" {
			Icon(o.Icon, d.Metrics.Icon, s.Palette.Accent)
		}
		name := ui.Text(say).Style(s.SingleLine(true), s.MinWidth(0))
		if o.Fill {
			name.Style(s.Grow(1))
		}
		Icon("chevron.up.chevron.down", d.Metrics.Icon*0.65, s.Palette.TextMuted, Semibold)
	})
	if o.Fill {
		el.Style(s.Width(s.Fill))
	}
	return el
}

// Option is a choice of a Picker, Radios or Segments.
type Option[T comparable] struct {
	Value T
	Label string
}

func labelOf[T comparable](options []Option[T], v T) string {
	for _, o := range options {
		if o.Value == v {
			return o.Label
		}
	}
	return ""
}

// Picker shows the value chosen, and the options in the system's menu. It
// is for a choice of several, where Segments has no room.
func Picker[T comparable](label string, value *ui.Signal[T], options ...Option[T]) ui.Element {
	d := Current()
	say := func() string { return labelOf(options, value.Get()) }
	el := popUp(say, ButtonOptions{}, s.Palette.Text, func(m *ui.Menu) {
		for _, o := range options {
			m.Item(o.Label).Checked(o.Value == value.Peek()).OnClick(func() { value.Set(o.Value) })
		}
	}).Label(func() string { return label + ": " + say() })
	if d.Touch {
		return el.Style(s.TextColor(s.Palette.TextMuted)) // a row's value
	}
	return el.Style(s.Background(d.Colors.Fill))
}

// Segments switches between a few views or values, all in sight.
func Segments[T comparable](label string, value *ui.Signal[T], options ...Option[T]) ui.Element {
	d := Current()
	index := func(v T) int {
		for i, o := range options {
			if o.Value == v {
				return i
			}
		}
		return -1
	}
	at := ui.NewSignal(index(value.Peek()))
	ui.Watch(value.Get, func(v, _ T) { at.Set(index(v)) })
	ui.Watch(at.Get, func(i, _ int) {
		if i >= 0 && i < len(options) {
			value.Set(options[i].Value)
		}
	})
	labels := make([]string, len(options))
	for i, o := range options {
		labels[i] = o.Label
	}
	if d.Parts.Segments != nil {
		return d.Parts.Segments(at, labels, label)
	}
	return slidingSegments(at, labels, label)
}

// slidingSegments is a segmented control whose thumb slides to the segment
// chosen, and follows a finger that moves over them.
func slidingSegments(at *ui.Signal[int], labels []string, label string) ui.Element {
	d := Current()
	const inset, pad = 2, 14
	h, size := d.Metrics.Control, d.Type.Body
	if d.Touch {
		h, size = 32, d.Type.Footnote+1
	}
	r := min(d.Metrics.ControlRadius, h/2)
	parts := ui.SegmentedBase(at)
	group := parts.Group
	group.Label(label).Style(s.Height(h), s.Padding(inset), s.Radius(r), s.Background(d.Colors.Fill), s.NoShrink(true))

	down := ui.NewSignal(false)
	place := ui.Spring(func() float32 { return float32(at.Get()) }, slideSpring)
	thumb := newLens(group, down, place, lens{
		color: d.Colors.Thumb, radius: max(r-inset, 1), growX: 5, growY: 5, shadow: s.BoxShadow{Y: 2, Blur: 8, Color: s.RGBA(0, 0, 0, 0.1)},
	})
	segments := make([]ui.Element, len(labels))
	// The segment pressed hears the pointer until it lifts, wherever it goes.
	held := false
	follow := func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			held = ev.Button == 0
		case ui.PointerMove:
			for i, seg := range segments {
				if b := seg.LayoutBounds(); held && ev.Window.X >= b.X && ev.Window.X < b.X+b.W && i != at.Peek() {
					at.Set(i)
				}
			}
		default:
			held = false
		}
		down.Set(held)
	}
	sizes := make([]ui.Reader[ui.Size], len(labels))
	group.Children(func() {
		for i, l := range labels {
			seg := parts.Segment().Label(l)
			segments[i] = seg.OnPointer(follow).Style(
				s.NoShrink(true), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Radius(max(r-inset, 0)),
			).Children(func() {
				text := ui.Text(l).Style(s.SingleLine(true), s.NoShrink(true), s.FontSize(size), s.FontWeight(s.Medium))
				if d.Touch {
					text.Style(s.Dynamic(func() s.Attr {
						if at.Get() == i {
							return s.FontWeight(s.Semibold)
						}
						return s.FontWeight(s.Medium)
					}))
				}
				sizes[i] = text.Size()
			})
			if !d.Touch {
				seg.Style(s.Padding(0, pad))
			}
		}
	})
	if d.Touch {
		// UIKit's are all as wide as the widest, or share the width given.
		widest := ui.NewMemo(func() float32 {
			w := float32(0)
			for i, v := range sizes {
				l := v.Get().Width
				if i != at.Get() {
					l *= 1.03 // as wide as it is once chosen, and bolder
				}
				w = max(w, l)
			}
			return float32(math.Ceil(float64(w))) + 2*pad
		})
		for _, seg := range segments {
			seg.Style(s.MinWidth(widest.Get), s.Width(0), s.Grow(1))
		}
	}
	return group.Draw(func(p *ui.Painter, r ui.Rect) {
		if at.Peek() < 0 || len(segments) == 0 {
			return
		}
		// Between two segments it is as wide as the way it has gone, and
		// past the ends a little outside them.
		v := place.Peek()
		i := min(max(int(v), 0), max(len(segments)-2, 0))
		a := segments[i].LayoutBounds()
		b := a
		if i+1 < len(segments) {
			b = segments[i+1].LayoutBounds()
		}
		k, from := v-float32(i), group.LayoutBounds()
		thumb.paint(p, ui.Rect{X: r.X + a.X - from.X + (b.X-a.X)*k, Y: r.Y + inset, W: a.W + (b.W-a.W)*k, H: r.H - 2*inset})
	})
}
