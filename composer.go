package kit

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ComposerOptions are what is around the text of a Composer.
type ComposerOptions struct {
	// Label names the field for assistive technology, the kit's word for a message when empty.
	Label string
	// Placeholder says what to write while there is nothing.
	Placeholder func() string
	// OnSend runs with the button or the keys that submit, not while the
	// text is blank or Busy.
	OnSend func()
	// Busy, when set, says that an answer is coming, with a button calling
	// OnStop in the place of the one that sends.
	Busy   func() bool
	OnStop func()
	// Tools makes the controls below the text, before the button: what goes
	// with every message. Menu buttons are best Plain.
	Tools func()
	// Tray makes controls on an edge around the field, for what is chosen
	// before the first message. It shows while InTray holds, or always
	// without one.
	Tray   func()
	InTray func() bool
}

// Composer is where a message is written: a pane of glass whose text grows
// to eight lines, over a row of tools and the button that sends it. Enter
// sends and Shift+Enter starts a line, but for a touch screen's keyboard,
// whose Return starts a line. Put it over content that scrolls under it. The
// field is returned, to focus it.
func Composer(message *ui.Signal[string], o ComposerOptions) *ui.TextAreaElement {
	const edge, rim = 6, 4
	d := Current()
	radius := d.Metrics.Control/2 + edge // the round button lies in the corner
	if o.Label == "" {
		o.Label = say("message")
	}
	busy := func() bool { return o.Busy != nil && o.Busy() }
	blank := func() bool { return strings.TrimSpace(message.Get()) == "" }
	send := func() {
		if !ui.Untrack(busy) && !ui.Untrack(blank) {
			o.OnSend()
		}
	}
	inTray := func() bool { return o.Tray != nil && (o.InTray == nil || o.InTray()) }

	var area *ui.TextAreaElement
	ui.Column().Style(s.Width(s.Fill), s.NoShrink(true), s.Dynamic(func() s.Attr {
		if inTray() {
			return s.Of(s.Padding(rim), s.Radius(radius+rim), s.Background(s.Palette.Surface))
		}
		return s.Of(s.Padding(0), s.Radius(radius), s.Background(s.Transparent))
	})).Children(func() {
		ui.Show(inTray, func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(2), s.Padding(rim, edge, edge, edge)).Children(o.Tray)
		}, nil)
		OnGlass(ui.Column().Style(s.Width(s.Fill)), radius).Children(func() {
			area = ui.TextAreaBase(message).Lines(1, 8).OnSubmit(send)
			if !d.Touch {
				// An input method that composes keeps its Enter.
				area.OnTextKey(func(k ui.TextKey) bool {
					if k.Key != ui.KeyEnter || k.Mods != 0 {
						return false
					}
					send()
					return true // also where there is nothing to send yet
				})
			}
			if o.Placeholder != nil {
				area.Placeholder(o.Placeholder)
			}
			area.Label(o.Label).FocusRingColor(s.Transparent).
				Style(s.Width(s.Fill), s.Padding(13, 16, 7, 16), fontSize(d.Type.Body))
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(2), s.Padding(0, edge, edge, edge)).Children(func() {
				if o.Tools != nil {
					o.Tools()
				}
				ui.Box().Style(s.Grow(1))
				ui.Show(busy, func() { RoundButton("stop.fill", say("stop"), o.OnStop) }, func() {
					el := RoundButton("arrow.up", say("send"), send).Disabled(blank)
					if !d.Touch {
						el.Tooltip(sayWith("sendKeys", "keys", ui.ShortcutText(0, ui.KeyEnter)))
					}
				})
			})
		})
	})
	return area
}
