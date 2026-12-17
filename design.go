// Package kit is a set of components that look and behave as the
// platform's own on MyGo's native UI. Each platform is a Design.
//
//	func view() {
//		kit.Setup()
//		kit.Form(func() {
//			kit.Section("Sync", func() {
//				kit.Row("iCloud", func() { kit.Toggle(app.sync, "iCloud") })
//			})
//		})
//	}
package kit

import (
	"runtime"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Design is how a platform looks: its colors, its measures and, where
// those are not enough, components of its own. Components never ask which
// system they run on, only what the Design says, so that a new platform is
// a Design given to Register and no change of a component.
type Design struct {
	// Name is the platform's, as runtime.GOOS gives it.
	Name string
	// Light and Dark are the themes of MyGo's own widgets.
	Light, Dark *ui.Theme
	Colors      Colors
	Metrics     Metrics
	Type        Type
	// Touch sets the default input conventions, independently of the
	// width at which navigation changes and the material of floating bars.
	Touch bool
	// StackBelow switches from a split view to a stack below this width.
	// Zero uses 600 on touch designs and keeps a split view on desktop.
	StackBelow float32
	// SolidSurfaces replaces glass, including the lenses of moving controls.
	SolidSurfaces bool
	// SVGOnly uses registered artwork even on a host with SF Symbols.
	SVGOnly bool
	// EmphasizeSelection gives selected sidebar labels semibold weight.
	EmphasizeSelection bool
	// GlassTint optionally supplies a reactive tint for in-scene glass.
	GlassTint func() s.Color
	// ShowBorders requests extra control outlines in addition to the
	// system's accessibility preferences. It can read a signal.
	ShowBorders func() bool
	// Parts replace components whose shape, not only whose measures,
	// differs. A nil one is the kit's.
	Parts Parts
}

// Colors are what a Theme has no name for.
type Colors struct {
	// Grouped is behind a Form, Card behind its sections.
	Grouped, Card s.Color
	// Raised is what floats over the window: sheets, questions, popovers.
	Raised s.Color
	// Fill, FillHover and FillPressed are the faces of quiet controls. They
	// let what is under them through, a material as a pane.
	Fill, FillHover, FillPressed s.Color
	// Selected is a row the pointer chose.
	Selected s.Color
	// SwitchOn and SwitchOff are the tracks of a switch.
	SwitchOn, SwitchOff s.Color
	// Field is the face of a text field, FieldBorder its edge.
	Field, FieldBorder s.Color
	// Thumb is the raised part of a segmented control.
	Thumb s.Color
}

// Metrics are sizes in DIPs.
type Metrics struct {
	Control, ControlLarge float32 // heights of buttons and pickers
	ControlRadius         float32
	Field, FieldRadius    float32
	SearchRadius          float32 // of a SearchField, 0 for ControlRadius; more than it has room for makes it a capsule
	IconButton, Icon      float32
	SidebarRow, FormRow   float32 // least heights of rows
	RowRadius, CardRadius float32
	Toolbar               float32
	Margin                float32 // between content and the window's edges
	FormWidth             float32 // how wide a Form grows, 0 for no limit

	SwitchW, SwitchH, SwitchKnob          float32
	SliderTrack, SliderKnobW, SliderKnobH float32
	SliderHeight                          float32 // minimum layout height, independent of the thumb

}

// Type are the sizes of text.
type Type struct {
	LargeTitle, Title, Headline, Body, Callout, Footnote, Caption float32
}

// Parts are components a Design draws itself. Each has the behavior of the
// kit's function of its name.
type Parts struct {
	// Navigation makes the full window, Menu a trigger or context menu,
	// and Surface styles a floating element, returning that element.
	Navigation func(*Navigation)
	Menu       func(el ui.Element, build func(*ui.Menu), context bool) ui.Element
	Surface    func(el ui.Element, radius float32, interactive bool) ui.Element
	Button     func(label func() string, o ButtonOptions, onClick func()) ui.Element
	Toggle     func(on *ui.Signal[bool], label string) ui.Element
	Slider     func(value *ui.Signal[float64], lo, hi float64, label string) ui.Element
	Segments   func(selected *ui.Signal[int], labels []string, label string) ui.Element
	Sheet      func(open *ui.Signal[bool], o SheetOptions, content func())
	Confirm    func(open *ui.Signal[bool], o ConfirmOptions)
}

var (
	designs = map[string]*Design{}
	current *Design
)

// Register adds a platform, or takes the place of one the kit has.
func Register(d *Design) {
	if current != nil && current.Name == d.Name {
		current = d
	}
	designs[d.Name] = d
}

// Lookup returns the Design of a platform, or nil.
func Lookup(name string) *Design { return designs[name] }

// Current returns the Design components are made with: the system's,
// unless Use said otherwise.
func Current() *Design {
	if current == nil {
		current = designs[runtime.GOOS]
		if current == nil {
			current = designs["darwin"]
		}
	}
	return current
}

// Use has the components made from now on follow d, as a gallery showing
// one platform on another does. Call it on the main thread, before the
// view; nil goes back to the system's.
func Use(d *Design) {
	current = d
}

// Appearance is whether a window is light or dark.
type Appearance int

const (
	Automatic Appearance = iota // as the system
	Light
	Dark
)

// Setup readies the window whose view calls it, before its components: its
// theme, which follows the system's accent and accessibility settings, its
// material, its tips and its notices.
func Setup() { SetupWith(nil) }

// SetupWith is Setup with an appearance the user chooses, for the whole app:
// give its windows the same signal.
func SetupWith(appearance *ui.Signal[Appearance]) {
	c := ui.Current()
	d := Current()
	observeBorders(c)
	if appearance != nil && mygo.App.IsReady() { // a test has no app, and would wait for it
		// The system's too, or its materials, menus and bars would stay
		// light behind dark content.
		ui.Effect(func() {
			mygo.Theme.SetSource([...]mygo.ThemeSource{mygo.ThemeSystem, mygo.ThemeLight, mygo.ThemeDark}[appearance.Get()])
		})
	}
	ui.Effect(func() {
		p := c.Preferences()
		light, dark := d.Light.WithPreferences(p), d.Dark.WithPreferences(p)
		a := Automatic
		if appearance != nil {
			a = appearance.Get()
		}
		switch a {
		case Light:
			dark = light
		case Dark:
			light = dark
		}
		c.SetThemes(light, dark)
		// AppKit's tips. They name their own colors, for those in a list whose
		// theme says how its rows are chosen.
		c.SetTooltipStyle(s.Of(s.Background(s.LightDark(s.Hex("#ffffff"), s.Hex("#3a3a3c"))), s.TextColor(s.Palette.Text),
			s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(6), s.FontSize(d.Type.Footnote*textScale(c)), s.Padding(4, 8)))
	})
	notices()
	vibrant := c.Vibrancy()
	c.Root().Style(s.Background(func() s.Color {
		if !d.SolidSurfaces && vibrant.Get() {
			return s.Transparent
		}
		return d.Colors.Grouped // as far as the edges a phone's bars cover
	}))
}

// Compact reports whether the window has room for one column only. It
// tracks the window's width.
func Compact() bool {
	return ui.Current().Size().Get().Width < 600
}
