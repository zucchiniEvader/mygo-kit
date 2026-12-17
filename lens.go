package kit

import (
	"time"

	"github.com/egoist/mygo/plugins/glass"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// The springs of UIKit's controls, measured frame by frame on iOS 27: the
// thumb of UISegmentedControl passes its place by 0.6% of the way, that of
// UISwitch does not.
var (
	slideSpring  = ui.SpringOptions{Duration: 390 * time.Millisecond, Bounce: 0.15}
	switchSpring = ui.SpringOptions{Duration: 285 * time.Millisecond}
	liftSpring   = ui.SpringOptions{Duration: 320 * time.Millisecond, Bounce: 0.2}
)

// lens is the part of a control that moves: a solid shape which, on iOS,
// rises off its track as a drop of glass while a finger is on the control.
type lens struct {
	color, tint s.Color
	// radius is its corners', those of a capsule when 0.
	radius float32
	// lift goes from 0, at rest, to 1, risen; nil where nothing rises.
	lift *ui.Animated
	// grow is how much larger it is once risen, on each side.
	growX, growY float32
	shadow       s.BoxShadow
}

// newLens returns the lens of el, which rises while down holds. el repaints
// as it does, and as at moves.
func newLens(el ui.Element, down *ui.Signal[bool], at *ui.Animated, l lens) *lens {
	d := Current()
	if d.Touch && !d.SolidSurfaces {
		l.lift = ui.Spring(func() float32 {
			if down.Get() {
				return 1
			}
			return 0
		}, liftSpring)
	}
	// A slider with a solid thumb already repaints when its value changes.
	if at == nil && l.lift == nil {
		return &l
	}
	ui.Effect(func() {
		if at != nil {
			at.Get()
		}
		if l.lift != nil {
			l.lift.Get()
			if d.GlassTint != nil {
				l.tint = d.GlassTint()
			}
		}
		el.Repaint()
	})
	return &l
}

// paint paints the lens, at rest in r, over the track painted before it.
func (l *lens) paint(p *ui.Painter, r ui.Rect) {
	up := float32(0)
	if l.lift != nil {
		up = max(l.lift.Peek(), 0)
	}
	dx, dy := l.growX*up, l.growY*up
	r = ui.Rect{X: r.X - dx, Y: r.Y - dy, W: r.W + 2*dx, H: r.H + 2*dy}
	radius := r.H / 2
	if l.radius > 0 {
		radius = min(radius, l.radius+dy)
	}
	p.Shadow(r, radius, l.shadow.X, l.shadow.Y, l.shadow.Blur, l.shadow.Spread, l.shadow.Color)
	if up > 0.01 {
		glass.Paint(p, r, radius, glass.Glass{Style: glass.Clear, Tint: l.tint})
	}
	if solid := 1 - min(up, 1); solid > 0.01 {
		p.Fill(r, l.color.Alpha(solid), radius)
	}
}
