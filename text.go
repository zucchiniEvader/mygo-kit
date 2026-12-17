package kit

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Explicit sizes don't inherit the theme's scaled body size. Follow the
// window's preference directly, including changes while the view is alive.
func textScale(c *ui.Context) float32 {
	if scale := c.Preferences().TextScale; scale > 0 {
		return scale
	}
	return 1
}

func fontSize(size float32) s.Attr {
	c := ui.Current()
	return s.FontSize(func() float32 { return size * textScale(c) })
}

// Keep a control's usual height until the line and its padding need more.
func lineHeight(height, size float32) func() float32 {
	c := ui.Current()
	return func() float32 { return max(height, size*textScale(c)*1.2+8) }
}

// Bars stay one line, with the rest of the space reserved for controls.
func barFont(size float32) s.Attr {
	c := ui.Current()
	return s.FontSize(func() float32 { return min(size*textScale(c), size*1.35) })
}

func stackLabels(c *ui.Context) bool { return textScale(c) > 1.4 }

// text returns what v says, followed where it changes.
func text[V ui.StringValue](v V) func() string {
	switch v := any(v).(type) {
	case func() string:
		return v
	case *ui.Signal[string]:
		return v.Get
	case *ui.Memo[string]:
		return v.Get
	case string:
		return func() string { return v }
	}
	return func() string { return "" }
}

// LargeTitle names a screen.
func LargeTitle[V ui.StringValue](v V) ui.Element {
	return ui.Text(v).Style(fontSize(Current().Type.LargeTitle), s.FontWeight(s.Bold)).Role(ui.RoleHeading)
}

// Title names a part of a screen.
func Title[V ui.StringValue](v V) ui.Element {
	return ui.Text(v).Style(fontSize(Current().Type.Title), s.FontWeight(s.Bold)).Role(ui.RoleHeading)
}

// Headline names a group of content.
func Headline[V ui.StringValue](v V) ui.Element {
	return ui.Text(v).Style(fontSize(Current().Type.Headline), s.FontWeight(s.Semibold))
}

// Body is text to read.
func Body[V ui.StringValue](v V) ui.Element {
	// The theme already scales its body size. Inherit it directly so a
	// scrolling list doesn't need a separate preference binding per label.
	d := Current()
	el := ui.Text(v)
	if d.Type.Body != d.Light.FontSize || d.Type.Body != d.Dark.FontSize {
		el.Style(fontSize(d.Type.Body))
	}
	return el
}

// Secondary is Body that matters less.
func Secondary[V ui.StringValue](v V) ui.Element {
	return Body(v).Style(s.TextColor(s.Palette.TextMuted))
}

// Footnote explains what is above it.
func Footnote[V ui.StringValue](v V) ui.Element {
	return ui.Text(v).Style(fontSize(Current().Type.Footnote), s.TextColor(s.Palette.TextMuted))
}

// Code is code, or what a command printed.
func Code[V ui.StringValue](v V) ui.Element {
	return ui.Text(v).Style(s.Font("monospace"), fontSize(min(Current().Type.Callout, 14)))
}

// Caption labels a picture or a figure.
func Caption[V ui.StringValue](v V) ui.Element {
	return ui.Text(v).Style(fontSize(Current().Type.Caption), s.TextColor(s.Palette.TextMuted))
}
