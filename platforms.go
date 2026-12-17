package kit

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func init() {
	for _, d := range []*Design{macOS(), iOS(), windows(), android()} {
		Register(d)
	}
}

// theme changes a copy of base, whose accent's shades follow accent.
func theme(base *ui.Theme, accent string, change func(t *ui.Theme)) *ui.Theme {
	t := *base
	change(&t)
	return t.WithAccent(s.Hex(accent))
}

func gray(a float32) s.Color { return s.RGBA(127, 127, 127, a) }

// macOS is macOS 26 and later, its colors AppKit's semantic ones.
func macOS() *Design {
	return &Design{
		Name: "darwin", EmphasizeSelection: true,
		Light: theme(ui.LightTheme(), "#0088ff", func(t *ui.Theme) {
			t.Background, t.Surface = s.Hex("#ffffff"), s.Hex("#f5f5f5")
			t.SurfaceHover, t.SurfacePressed = s.Hex("#ececec"), s.Hex("#e0e0e0")
			t.Border = s.RGBA(0, 0, 0, 0.1)
			t.Text, t.TextMuted = s.RGBA(0, 0, 0, 0.85), s.RGBA(0, 0, 0, 0.5)
			t.Danger, t.Warning, t.Success = s.Hex("#d70015"), s.Hex("#ff8d28"), s.Hex("#34c759")
			t.InactiveAccent, t.Radius = s.Hex("#a0a0a0"), 7
		}),
		Dark: theme(ui.DarkTheme(), "#0091ff", func(t *ui.Theme) {
			t.Background, t.Surface = s.Hex("#1e1e1e"), s.Hex("#2c2c2c")
			t.SurfaceHover, t.SurfacePressed = s.Hex("#383838"), s.Hex("#444444")
			t.Border = s.RGBA(255, 255, 255, 0.1)
			t.Text, t.TextMuted = s.RGBA(255, 255, 255, 0.85), s.RGBA(255, 255, 255, 0.55)
			t.Danger, t.Warning, t.Success = s.Hex("#ff6961"), s.Hex("#ff9230"), s.Hex("#30d158")
			t.InactiveAccent, t.Radius = s.Hex("#6a6a6a"), 7
		}),
		Colors: Colors{
			Grouped: s.Palette.Background, Card: gray(0.08),
			Raised: s.LightDark(s.Hex("#ffffff"), s.Hex("#2c2c2e")),
			Fill:   gray(0.14), FillHover: gray(0.2), FillPressed: gray(0.3),
			Selected: gray(0.2), SwitchOn: s.Palette.Accent, SwitchOff: gray(0.3),
			Field:       s.LightDark(s.Hex("#ffffff"), s.RGBA(255, 255, 255, 0.06)),
			FieldBorder: s.LightDark(s.RGBA(0, 0, 0, 0.14), s.RGBA(255, 255, 255, 0.14)),
			Thumb:       s.LightDark(s.Hex("#ffffff"), s.RGBA(255, 255, 255, 0.22)),
		},
		Metrics: Metrics{
			Control: 24, ControlLarge: 36, ControlRadius: 7, Field: 24, FieldRadius: 7, SearchRadius: 100,
			IconButton: 28, Icon: 15, SidebarRow: 28, FormRow: 40, RowRadius: 7, CardRadius: 12,
			Toolbar: 52, Margin: 20, FormWidth: 640,
			SwitchW: 54, SwitchH: 24, SwitchKnob: 32,
			SliderTrack: 4, SliderKnobW: 24, SliderKnobH: 16,
		},
		Type: Type{LargeTitle: 26, Title: 17, Headline: 13, Body: 13, Callout: 12, Footnote: 11, Caption: 10},
	}
}

// iOS is iOS 26 and later. Its colors are UIKit's semantic ones, and its
// measures those of its controls, as iOS 27 has them.
func iOS() *Design {
	return &Design{
		Name:  "ios",
		Touch: true,
		Light: theme(ui.LightTheme(), "#0088ff", func(t *ui.Theme) {
			t.Background, t.Surface = s.Hex("#ffffff"), s.Hex("#f2f2f7")
			t.SurfaceHover, t.SurfacePressed = s.Hex("#e9e9ee"), s.Hex("#d1d1d6")
			t.Border = s.RGBA(60, 60, 67, 0.12)
			t.Text, t.TextMuted = s.Hex("#000000"), s.RGBA(60, 60, 67, 0.6)
			t.Danger, t.Warning, t.Success = s.Hex("#ff383c"), s.Hex("#ff8d28"), s.Hex("#34c759")
			t.Radius, t.FontSize = 12, 17
		}),
		Dark: theme(ui.DarkTheme(), "#0091ff", func(t *ui.Theme) {
			t.Background, t.Surface = s.Hex("#000000"), s.Hex("#1c1c1e")
			t.SurfaceHover, t.SurfacePressed = s.Hex("#2c2c2e"), s.Hex("#3a3a3c")
			t.Border = s.RGBA(84, 84, 88, 0.5)
			t.Text, t.TextMuted = s.Hex("#ffffff"), s.RGBA(235, 235, 245, 0.6)
			t.Danger, t.Warning, t.Success = s.Hex("#ff4245"), s.Hex("#ff9230"), s.Hex("#30d158")
			t.Radius, t.FontSize = 12, 17
		}),
		Colors: Colors{
			Grouped: s.LightDark(s.Hex("#f2f2f7"), s.Hex("#000000")),
			// Lets what is under it through, to stand out on a sheet too.
			Card:   s.LightDark(s.Hex("#ffffff"), s.RGBA(118, 118, 128, 0.24)),
			Raised: s.LightDark(s.Hex("#f2f2f7"), s.Hex("#1c1c1e")),
			Fill:   s.RGBA(120, 120, 128, 0.16), FillHover: s.RGBA(120, 120, 128, 0.16), FillPressed: s.RGBA(120, 120, 128, 0.32),
			Selected: gray(0.2), SwitchOn: s.LightDark(s.Hex("#34c759"), s.Hex("#30d158")),
			SwitchOff: s.LightDark(s.RGBA(60, 60, 67, 0.3), s.RGBA(120, 120, 128, 0.36)),
			Field:     s.RGBA(120, 120, 128, 0.12), FieldBorder: s.Transparent,
			Thumb: s.LightDark(s.Hex("#ffffff"), s.Hex("#636366")),
		},
		Metrics: Metrics{
			Control: 34 + 1.0/3, ControlLarge: 50, ControlRadius: 25, Field: 44, FieldRadius: 14,
			IconButton: 44, Icon: 20, SidebarRow: 44, FormRow: 52, RowRadius: 12, CardRadius: 26,
			Toolbar: 54, Margin: 16,
			SwitchW: 63, SwitchH: 28, SwitchKnob: 37,
			SliderTrack: 6, SliderKnobW: 37, SliderKnobH: 24, SliderHeight: 34,
		},
		Type: Type{LargeTitle: 34, Title: 22, Headline: 17, Body: 17, Callout: 16, Footnote: 13, Caption: 12},
	}
}

// windows and android are where those platforms start: their measures and
// colors, on the kit's components. Give them Parts to go further.

func windows() *Design {
	d := macOS()
	d.Name = "windows"
	d.StackBelow, d.SolidSurfaces, d.SVGOnly = 641, true, true
	d.Light = theme(d.Light, "#005fb8", func(t *ui.Theme) {
		t.Background, t.Surface, t.Radius, t.FontSize = s.Hex("#f9f9f9"), s.Hex("#f3f3f3"), 4, 14
	})
	d.Dark = theme(d.Dark, "#60cdff", func(t *ui.Theme) {
		t.Background, t.Surface, t.Radius, t.FontSize = s.Hex("#202020"), s.Hex("#2b2b2b"), 4, 14
	})
	m := &d.Metrics
	m.Control, m.ControlLarge, m.ControlRadius, m.Field, m.FieldRadius = 32, 40, 4, 32, 4
	m.SearchRadius = 0
	m.IconButton, m.SidebarRow, m.FormRow, m.RowRadius, m.CardRadius, m.Toolbar = 32, 36, 48, 4, 8, 48
	d.EmphasizeSelection = false
	m.SwitchW, m.SwitchH, m.SwitchKnob = 40, 20, 14
	m.SliderKnobW, m.SliderKnobH = 20, 20
	d.Type = Type{LargeTitle: 28, Title: 20, Headline: 14, Body: 14, Callout: 13, Footnote: 12, Caption: 11}
	return d
}

func android() *Design {
	d := iOS()
	d.Name = "android"
	d.SolidSurfaces, d.SVGOnly = true, true
	d.Parts.Menu = func(el ui.Element, build func(*ui.Menu), context bool) ui.Element {
		if context {
			return el.PopoverMenu(build)
		}
		return el.PopoverMenuButton(build)
	}
	d.Light = theme(d.Light, "#6750a4", func(t *ui.Theme) {
		t.Background, t.Surface, t.FontSize = s.Hex("#fef7ff"), s.Hex("#f3edf7"), 16
	})
	d.Dark = theme(d.Dark, "#d0bcff", func(t *ui.Theme) {
		t.Background, t.Surface, t.FontSize = s.Hex("#141218"), s.Hex("#211f26"), 16
	})
	d.Colors.Grouped = s.Palette.Background
	d.Colors.Card = s.Palette.Surface
	d.Colors.Raised = s.LightDark(s.Hex("#ece6f0"), s.Hex("#2b2930"))
	d.Colors.SwitchOn = s.Palette.Accent
	m := &d.Metrics
	m.Control, m.ControlLarge, m.Field, m.FieldRadius = 40, 56, 56, 8
	m.IconButton, m.SidebarRow, m.FormRow, m.CardRadius, m.Toolbar = 48, 56, 56, 16, 64
	m.SliderHeight = 48
	m.SwitchW, m.SwitchH, m.SwitchKnob = 52, 32, 24
	m.SliderTrack, m.SliderKnobW, m.SliderKnobH = 4, 20, 20
	d.Type = Type{LargeTitle: 32, Title: 22, Headline: 16, Body: 16, Callout: 14, Footnote: 12, Caption: 11}
	return d
}
