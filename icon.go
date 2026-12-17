package kit

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/zucchiniEvader/mygo-kit/internal/symbol"
)

// Weight is how heavy an Icon's strokes are.
type Weight int

const (
	Regular Weight = iota
	LightWeight
	Medium
	Semibold
	Bold
)

// icons are drawn where the system has no SF Symbol: the ones the kit uses,
// and those given to RegisterIcon.
var icons = map[string]*ui.SVG{}

// HasIconFallback reports whether name can be drawn without SF Symbols.
func HasIconFallback(name string) bool { return icons[name] != nil }

// RegisterIcon gives the SF Symbol named name a drawing for systems
// without it: an SVG document whose strokes are currentColor.
func RegisterIcon(name, svg string) error {
	parsed, err := ui.ParseSVG([]byte(svg))
	if err == nil {
		icons[name] = parsed
	}
	return err
}

func init() {
	for name, shapes := range map[string]string{
		"ellipsis":                      `<path d="M3 8h.1M8 8h.1M13 8h.1" stroke-width="2.4"/>`,
		"checkmark":                     `<path d="M3 8.5l3.2 3.2L13 4.8"/>`,
		"checkmark.circle.fill":         `<circle cx="8" cy="8" r="6.2"/><path d="M5 8.2l2.1 2.1L11 6.2"/>`,
		"circle":                        `<circle cx="8" cy="8" r="6.2"/>`,
		"largecircle.fill.circle":       `<circle cx="8" cy="8" r="6.2"/><circle cx="8" cy="8" r="3" fill="currentColor"/>`,
		"square":                        `<rect x="2.2" y="2.2" width="11.6" height="11.6" rx="2"/>`,
		"checkmark.square.fill":         `<rect x="2.2" y="2.2" width="11.6" height="11.6" rx="2"/><path d="M5 8.2l2.1 2.1L11 6.2"/>`,
		"arrow.up":                      `<path d="M8 13V3M3.5 7.5L8 3l4.5 4.5"/>`,
		"stop.fill":                     `<rect x="3" y="3" width="10" height="10" rx="1.5" fill="currentColor"/>`,
		"chevron.down":                  `<path d="M3 6l5 5 5-5"/>`,
		"chevron.right":                 `<path d="M6 3l5 5-5 5"/>`,
		"chevron.left":                  `<path d="M10 3L5 8l5 5"/>`,
		"chevron.up.chevron.down":       `<path d="M5 6l3-3 3 3M5 10l3 3 3-3"/>`,
		"xmark":                         `<path d="M4 4l8 8M12 4l-8 8"/>`,
		"xmark.circle.fill":             `<circle cx="8" cy="8" r="6.2"/><path d="M5.8 5.8l4.4 4.4M10.2 5.8l-4.4 4.4"/>`,
		"plus":                          `<path d="M8 3v10M3 8h10"/>`,
		"minus":                         `<path d="M3 8h10"/>`,
		"magnifyingglass":               `<circle cx="7" cy="7" r="4.2"/><path d="M10.2 10.2L13.5 13.5"/>`,
		"sidebar.leading":               `<rect x="1.8" y="3" width="12.4" height="10" rx="2"/><path d="M6 3v10"/>`,
		"sidebar.trailing":              `<rect x="1.8" y="3" width="12.4" height="10" rx="2"/><path d="M10 3v10"/>`,
		"info.circle.fill":              `<circle cx="8" cy="8" r="6.2"/><path d="M8 7.2v4M8 4.8v.2"/>`,
		"exclamationmark.triangle.fill": `<path d="M8 2.5l6 10.8H2zM8 6.5v3.2M8 11.5v.2"/>`,
		"tray":                          `<path d="M2 9l2-6h8l2 6v4H2zM2 9h3.5l1 1.8h3l1-1.8H14"/>`,
	} {
		if err := RegisterIcon(name, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linecap="round" stroke-linejoin="round">`+shapes+`</svg>`); err != nil {
			panic(err)
		}
	}
}

// Icon shows the SF Symbol named name, size DIPs square, or the drawing
// RegisterIcon gave it where the system has none. color is a color, or a
// function giving one. It is hidden from assistive technology: name what
// it is in, as a button.
func Icon[C s.Color | func() s.Color](name string, size float32, color C, weight ...Weight) ui.Element {
	w := Regular
	if len(weight) > 0 {
		w = weight[0]
	}
	symbols := !Current().SVGOnly
	var col s.Color
	el := ui.Box().BaseStyle(s.Width(size), s.Height(size), s.NoShrink(true)).AccessHidden(true)
	switch c := any(color).(type) {
	case s.Color:
		col = c
	case func() s.Color:
		ui.Effect(func() { col = c(); el.Repaint() })
	}
	return el.Draw(func(p *ui.Painter, r ui.Rect) {
		px := int(math.Ceil(float64(size * max(p.Scale(), 1))))
		if symbols {
			if src, ok := symbol.Image(name, px, p.Theme().Resolve(col), int(w)); ok {
				p.Image(src, r, ui.Contain)
				return
			}
		}
		if svg := icons[name]; svg != nil {
			p.Icon(svg, r, col)
		}
	})
}
