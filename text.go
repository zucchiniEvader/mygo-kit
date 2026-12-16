package kit

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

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
	return ui.Text(v).Style(s.FontSize(Current().Type.LargeTitle), s.FontWeight(s.Bold)).Role(ui.RoleHeading)
}

// Title names a part of a screen.
func Title[V ui.StringValue](v V) ui.Element {
	return ui.Text(v).Style(s.FontSize(Current().Type.Title), s.FontWeight(s.Bold)).Role(ui.RoleHeading)
}

// Headline names a group of content.
func Headline[V ui.StringValue](v V) ui.Element {
	return ui.Text(v).Style(s.FontSize(Current().Type.Headline), s.FontWeight(s.Semibold))
}

// Body is text to read.
func Body[V ui.StringValue](v V) ui.Element {
	return ui.Text(v).Style(s.FontSize(Current().Type.Body))
}

// Secondary is Body that matters less.
func Secondary[V ui.StringValue](v V) ui.Element {
	return ui.Text(v).Style(s.FontSize(Current().Type.Body), s.TextColor(s.Palette.TextMuted))
}

// Footnote explains what is above it.
func Footnote[V ui.StringValue](v V) ui.Element {
	return ui.Text(v).Style(s.FontSize(Current().Type.Footnote), s.TextColor(s.Palette.TextMuted))
}

// Code is code, or what a command printed.
func Code[V ui.StringValue](v V) ui.Element {
	return ui.Text(v).Style(s.Font("monospace"), s.FontSize(min(Current().Type.Callout, 14)))
}

// Caption labels a picture or a figure.
func Caption[V ui.StringValue](v V) ui.Element {
	return ui.Text(v).Style(s.FontSize(Current().Type.Caption), s.TextColor(s.Palette.TextMuted))
}
