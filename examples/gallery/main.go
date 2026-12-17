// Gallery shows every component of the kit.
//
//	go run ./examples/gallery
//	KIT_DESIGN=ios go run ./examples/gallery     # iOS's look in a window
//	go tool mygo dev -platform ios examples/gallery
package main

import (
	"log"
	"os"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	kit "github.com/zucchiniEvader/mygo-kit"
	"github.com/zucchiniEvader/mygo-kit/examples/gallery/gallery"
)

func main() {
	mygo.App.SetName("Gallery")
	size := mygo.WindowOptions{Width: 980, Height: 720, MinWidth: 760, MinHeight: 480}
	if d := kit.Lookup(os.Getenv("KIT_DESIGN")); d != nil {
		kit.Use(d)
		if d.Touch {
			size = mygo.WindowOptions{Width: 402, Height: 800}
		}
	}
	d := kit.Current()
	if !d.Touch && d.StackBelow > 0 {
		size.MinWidth = 360
	}
	a := gallery.New()
	if id := os.Getenv("KIT_PAGE"); id != "" {
		a.Nav.Open(id)
	}

	mygo.App.WhenReady(func() {
		mygo.App.SetMenu(a.Menu())
		size.Title, size.TitleBarStyle, size.Content = "Gallery", mygo.TitleBarHiddenInset, ui.View(a.View)
		if !d.Touch && !d.SolidSurfaces {
			size.Vibrancy = mygo.VibrancySidebar // behind the sidebar, which draws no background
		}
		mygo.NewWindow(size)
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
