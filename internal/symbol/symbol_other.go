//go:build !ios

// Package symbol draws Apple's SF Symbols: with MyGo's sfsymbols plugin on
// macOS, and none on other systems, which draw the kit's own icons.
package symbol

import (
	"github.com/egoist/mygo/plugins/sfsymbols"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var weights = [...]sfsymbols.Weight{0, sfsymbols.Light, sfsymbols.Medium, sfsymbols.Semibold, sfsymbols.Bold}

// Image returns the symbol named name, px pixels square in col, or false
// where the system has none.
func Image(name string, px int, col s.Color, weight int) (ui.ImageSource, bool) {
	return sfsymbols.Image(name, px, col, sfsymbols.Options{Weight: weights[weight]})
}
