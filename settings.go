package kit

import (
	"math"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Pane is a part of Settings.
type Pane struct {
	ID, Label, Icon string
	// Content makes the pane's Sections.
	Content func()
}

// Settings fills a settings window: its panes under a row of tabs, as
// AppKit's, or one after another in a form on phones.
func Settings(selected *ui.Signal[string], panes ...Pane) ui.Element {
	return settings(selected, panes, nil)
}

// settings is Settings, which tells fit how high all of the pane shown is.
func settings(selected *ui.Signal[string], panes []Pane, fit func(height float32)) ui.Element {
	d := Current()
	if d.Touch {
		return Form(func() {
			for _, p := range panes {
				p.Content()
			}
		})
	}
	return ui.Column().Style(fill, s.Background(d.Colors.Grouped)).Children(func() {
		title := func() string {
			for _, p := range panes {
				if p.ID == selected.Get() {
					return p.Label
				}
			}
			return ""
		}
		head := ui.Column().DragWindow().Style(s.Width(s.Fill), s.Align(s.Center), s.Padding(0, 12, 8), s.NoShrink(true)).Children(func() {
			ui.Row().Style(s.Height(34), s.Align(s.Center)).Children(func() {
				ui.Text(title).Style(s.FontSize(d.Type.Body), s.FontWeight(s.Semibold), s.SingleLine(true)).Role(ui.RoleHeading)
			})
			ui.Row().Role(ui.RoleTabList).Label(say("settings")).FocusGroup(ui.Horizontal).Style(s.Gap(4)).Children(func() {
				for _, p := range panes {
					chosen := func() bool { return selected.Get() == p.ID }
					ui.Column().Role(ui.RoleTab).Label(p.Label).AccessSelected(chosen).Focusable().
						OnClick(func() { selected.Set(p.ID) }).
						Style(s.Align(s.Center), s.Gap(3), s.MinWidth(64), s.Padding(6, 10), s.Radius(d.Metrics.ControlRadius+2),
							s.Hover(s.Background(d.Colors.Fill)),
							s.Dynamic(func() s.Attr {
								if chosen() {
									return s.Of(s.Background(d.Colors.Selected), s.TextColor(s.Palette.Accent))
								}
								return s.TextColor(s.Palette.TextMuted)
							})).Children(func() {
						Icon(p.Icon, 20, func() s.Color {
							if chosen() {
								return s.Palette.Accent
							}
							return s.Palette.TextMuted
						})
						ui.Text(p.Label).Style(s.FontSize(d.Type.Footnote), s.FontWeight(s.Medium))
					})
				}
			})
		})
		Divider()
		var size func(float32)
		if fit != nil {
			size = func(h float32) {
				if h > 0 {
					fit(head.LayoutBounds().H + 1 + h)
				}
			}
		}
		ui.DynamicOn(selected.Get, func(id string) {
			for _, p := range panes {
				if p.ID == id {
					page(p.Content, size).Style(s.Grow(1))
				}
			}
		})
	})
}

// SettingsWindow is the one window of an app's settings, as high as the pane
// it shows. Put AppMenu in the app's menu bar.
type SettingsWindow struct {
	Panes []Pane
	// Appearance is that of the app's windows, where the user chooses it.
	Appearance *ui.Signal[Appearance]
	// Width is 560 by default.
	Width int

	selected *ui.Signal[string]
	window   *mygo.Window
}

// Open shows the window, or brings it to the front.
func (w *SettingsWindow) Open() {
	if w.window != nil {
		w.window.Focus()
		return
	}
	w.window = mygo.NewWindow(mygo.WindowOptions{
		Title: say("settings"), Width: w.width(), Height: 320, UseContentSize: true,
		DisableResize: true, DisableMinimize: true, DisableMaximize: true, DisableFullScreen: true,
		TitleBarStyle: mygo.TitleBarHiddenInset, Content: ui.View(w.View),
	})
	w.window.OnClosed(func() { w.window = nil })
}

// OpenPane is Open at a pane.
func (w *SettingsWindow) OpenPane(id string) {
	w.at().Set(id)
	w.Open()
}

// MenuItem is the item that opens the window, for the File menu where an app
// has no menu of its own, as on Windows.
func (w *SettingsWindow) MenuItem() *mygo.MenuItem {
	return &mygo.MenuItem{Label: say("openSettings"), Accelerator: "CmdOrCtrl+,", Click: func(*mygo.MenuItem, *mygo.Window) { w.Open() }}
}

// AppMenu is the menu named after the app, in place of mygo.RoleAppMenu's
// own, with MenuItem where macOS has it. Other platforms leave it out.
func (w *SettingsWindow) AppMenu() *mygo.MenuItem {
	return &mygo.MenuItem{Role: mygo.RoleAppMenu, Submenu: []*mygo.MenuItem{
		{Role: mygo.RoleAbout}, mygo.Separator(),
		w.MenuItem(), mygo.Separator(),
		{Role: mygo.RoleServices}, mygo.Separator(),
		{Role: mygo.RoleHide}, {Role: mygo.RoleHideOthers}, {Role: mygo.RoleUnhide}, mygo.Separator(),
		{Role: mygo.RoleQuit},
	}}
}

func (w *SettingsWindow) width() int {
	if w.Width == 0 {
		return 560
	}
	return w.Width
}

// at is the pane shown, which stays chosen as the window closes.
func (w *SettingsWindow) at() *ui.Signal[string] {
	if w.selected == nil {
		first := ""
		if len(w.Panes) > 0 {
			first = w.Panes[0].ID
		}
		w.selected = ui.NewSignal(first)
	}
	return w.selected
}

// tallest is how high the window grows before its pane scrolls.
const tallest = 640

// View is what the window shows.
func (w *SettingsWindow) View() {
	SetupWith(w.Appearance)
	c := ui.Current()
	settings(w.at(), w.Panes, func(height float32) {
		if w.window != nil {
			z := c.Zoom()
			w.window.SetContentSize(int(float32(w.width())*z), int(math.Ceil(float64(min(height, tallest)*z))))
		}
	})
}

// AppearancePicker chooses between light, dark and the system's. Give the
// signal to SetupWith.
func AppearancePicker(value *ui.Signal[Appearance]) ui.Element {
	return Picker(say("appearance"), value,
		Option[Appearance]{Automatic, say("automatic")}, Option[Appearance]{Light, say("light")}, Option[Appearance]{Dark, say("dark")})
}

// LanguagePicker chooses among the languages the app ships, each by its own
// name, or the system's. MyGo remembers it.
func LanguagePicker() ui.Element {
	options := []Option[string]{{"", say("systemLanguage")}}
	for _, tag := range mygo.App.Languages() {
		options = append(options, Option[string]{tag, i18n.Autonym(tag)})
	}
	chosen := ""
	if mygo.App.IsReady() { // a test has no app, and would wait for it
		chosen = mygo.App.ChosenLocale()
	}
	value := ui.NewSignal(chosen)
	ui.Watch(value.Get, func(tag, _ string) {
		if tag != chosen {
			chosen = tag
			mygo.App.SetLocale(tag)
		}
	})
	return Picker(say("language"), value, options...)
}
