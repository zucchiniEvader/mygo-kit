package kit

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// inset is the room a toolbar over the content takes at its top, while
// Navigation makes the content, and scrolled where the content tells how
// far it went under it.
var (
	inset    float32
	scrolled *ui.ScrollState
)

// Page scrolls what fn makes, in a column with the platform's margins.
func Page(fn func()) ui.Element {
	m := Current().Metrics
	el := ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinHeight(0))
	if inset > 0 {
		el.ScrollbarInsets(s.Pad(inset, 0, 0, 0)).TrackScroll(scrolled)
	}
	top := inset + m.Margin*0.6
	return el.Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Align(s.Center), s.Padding(top, m.Margin, m.Margin*2, m.Margin)).Children(func() {
			col := ui.Column().Style(s.Width(s.Fill), s.Gap(m.Margin*1.1))
			if m.FormWidth > 0 {
				col.Style(s.MaxWidth(m.FormWidth))
			}
			col.Children(fn)
		})
	})
}

// Frame holds what fills the room of a window and scrolls itself, as a
// List, a Table or a Tree, clear of the toolbar over it.
func Frame(fn func()) ui.Element {
	return ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Padding(inset, 10, 10)).Children(fn)
}

// Form is a Page of Sections, as settings are.
func Form(fn func()) ui.Element {
	return Page(fn).Style(s.Background(Current().Colors.Grouped))
}

// section is the card being made, whose rows part themselves with lines.
var section *ui.Element

// Section groups rows on a card, under a title where it has one.
func Section(title string, rows func()) ui.Element {
	return SectionWith(SectionOptions{Title: title}, rows)
}

// SectionOptions are what a Section says around its rows.
type SectionOptions struct{ Title, Footer string }

// SectionWith is Section with options.
func SectionWith(o SectionOptions, rows func()) ui.Element {
	d := Current()
	side := d.Metrics.FormRow * 0.3
	return ui.Column().Role(ui.RoleGroup).Label(o.Title).Style(s.Width(s.Fill), s.Gap(7)).Children(func() {
		if o.Title != "" {
			Headline(o.Title).Style(s.Padding(0, side))
		}
		card := ui.Column().Style(s.Width(s.Fill), s.Radius(d.Metrics.CardRadius), s.Background(d.Colors.Card), s.Overflow(s.Clip))
		outer := section
		section = &card
		card.Children(rows)
		section = outer
		if o.Footer != "" {
			Footnote(o.Footer).Style(s.Padding(0, side))
		}
	})
}

// RowOptions are what a row of a Section shows.
type RowOptions struct {
	Title, Subtitle string
	// Icon is an SF Symbol on a tile of IconColor, the accent's by default.
	Icon      string
	IconColor s.Color
	// Trailing makes what goes at its end.
	Trailing func()
	// Disclosure shows that a click goes somewhere.
	Disclosure bool
	OnClick    func()
}

// Row is a row of a Section: a title, and a control or a value.
func Row(title string, trailing func()) ui.Element {
	return RowWith(RowOptions{Title: title, Trailing: trailing})
}

// ValueRow is a Row saying a value.
func ValueRow[V ui.StringValue](title string, value V) ui.Element {
	return Row(title, func() { Secondary(value).Style(s.SingleLine(true)) })
}

// RowWith is Row with options.
func RowWith(o RowOptions) ui.Element {
	d := Current()
	side := d.Metrics.FormRow * 0.3
	el := CustomRow(func() {
		if o.Icon != "" {
			tile(o.Icon, o.IconColor)
		}
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(1)).Children(func() {
			ui.Text(o.Title)
			if o.Subtitle != "" {
				Footnote(o.Subtitle)
			}
		})
		if o.Trailing != nil {
			o.Trailing()
		}
		if o.Disclosure {
			Icon("chevron.right", d.Type.Body*0.75, s.Palette.TextMuted, Semibold)
		}
	}).Style(s.Gap(side * 0.8))
	if o.OnClick != nil {
		label := o.Title
		if o.Subtitle != "" {
			label += ", " + o.Subtitle
		}
		el.Role(ui.RoleButton).Label(label).Focusable().OnClick(o.OnClick).
			FocusRingOffset(-2).Style(s.Pressed(s.Background(d.Colors.FillPressed)))
	}
	return el
}

// CustomRow is a row of a Section that fn fills.
func CustomRow(fn func()) ui.Element {
	d := Current()
	side := d.Metrics.FormRow * 0.3
	card := section
	el := ui.Row().Style(
		s.Width(s.Fill), s.MinHeight(d.Metrics.FormRow), s.Padding(d.Metrics.FormRow*0.15, side), s.Align(s.Center), s.NoShrink(true),
	)
	return el.Draw(func(p *ui.Painter, r ui.Rect) {
		// A line parts it from the row above, whichever that is now.
		if card != nil && el.LayoutBounds().Y <= card.LayoutBounds().Y+0.5 {
			return
		}
		px := 1 / max(p.Scale(), 1)
		p.Fill(ui.Rect{X: r.X + side, Y: r.Y, W: r.W - side, H: px}, s.Palette.Border, 0)
	}).Children(fn)
}

func tile(icon string, color s.Color) ui.Element {
	if !color.IsSet() {
		color = s.Palette.Accent
	}
	size := Current().Type.Body * 1.7
	return ui.Box().Style(s.Width(size), s.Height(size), s.Radius(size*0.26), s.Background(color), s.NoShrink(true),
		s.Align(s.Center), s.Justify(s.Center)).Children(func() {
		Icon(icon, size*0.62, s.RGB(255, 255, 255), Medium)
	})
}
