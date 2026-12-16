//go:build ios

// Package symbol draws Apple's SF Symbols on iOS, as MyGo's sfsymbols
// plugin does on macOS, whose AppKit calls iOS has not.
package symbol

import (
	"image"
	"math"
	"runtime"
	"structs"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type cgRect struct {
	_          structs.HostLayout
	X, Y, W, H float64
}

type cgSize struct {
	_    structs.HostLayout
	W, H float64
}

var lib struct {
	once              sync.Once
	ok                bool
	space             func() uintptr
	releaseSpace      func(uintptr)
	bitmap            func(data unsafe.Pointer, w, h, bits, row, space uintptr, info uint32) uintptr
	releaseCtx        func(uintptr)
	push              func(uintptr)
	pop               func()
	translate, scale  func(ctx uintptr, x, y float64)
	size              func(objc.ID, objc.SEL) cgSize
	drawIn            func(objc.ID, objc.SEL, cgRect)
	poolPush, poolPop uintptr
}

func load() bool {
	lib.once.Do(func() {
		open := func(path string) uintptr {
			h, err := purego.Dlopen(path, purego.RTLD_NOW|purego.RTLD_GLOBAL)
			if err != nil {
				return 0
			}
			return h
		}
		uikit := open("/System/Library/Frameworks/UIKit.framework/UIKit")
		cg := open("/System/Library/Frameworks/CoreGraphics.framework/CoreGraphics")
		rt := open("/usr/lib/libobjc.A.dylib")
		if uikit == 0 || cg == 0 || rt == 0 {
			return
		}
		purego.RegisterLibFunc(&lib.space, cg, "CGColorSpaceCreateDeviceRGB")
		purego.RegisterLibFunc(&lib.releaseSpace, cg, "CGColorSpaceRelease")
		purego.RegisterLibFunc(&lib.bitmap, cg, "CGBitmapContextCreate")
		purego.RegisterLibFunc(&lib.releaseCtx, cg, "CGContextRelease")
		purego.RegisterLibFunc(&lib.translate, cg, "CGContextTranslateCTM")
		purego.RegisterLibFunc(&lib.scale, cg, "CGContextScaleCTM")
		purego.RegisterLibFunc(&lib.push, uikit, "UIGraphicsPushContext")
		purego.RegisterLibFunc(&lib.pop, uikit, "UIGraphicsPopContext")
		var err error
		if lib.poolPush, err = purego.Dlsym(rt, "objc_autoreleasePoolPush"); err != nil {
			return
		}
		if lib.poolPop, err = purego.Dlsym(rt, "objc_autoreleasePoolPop"); err != nil {
			return
		}
		send, err := purego.Dlsym(rt, "objc_msgSend")
		if err != nil {
			return
		}
		purego.RegisterFunc(&lib.size, send)
		purego.RegisterFunc(&lib.drawIn, send)
		lib.ok = true
	})
	return lib.ok
}

type key struct {
	name       string
	px, weight int
	r, g, b, a uint8
}

// limit bounds the cache, which starts over once full: an animated color
// does not grow it without end.
const limit = 512

var (
	mu      sync.Mutex
	cache   = map[key]*ui.Bitmap{}
	missing = map[string]bool{}
)

// weights are UIImageSymbolWeight's of Regular, Light, Medium, Semibold
// and Bold.
var weights = [...]int{4, 3, 5, 6, 7}

// Image returns the symbol named name, px pixels square in col, or false
// where the system has none.
func Image(name string, px int, col s.Color, weight int) (ui.ImageSource, bool) {
	px = min(max(px, 8), 512)
	k := key{name, px, weight, col.R, col.G, col.B, col.A}
	mu.Lock()
	defer mu.Unlock()
	if b, ok := cache[k]; ok {
		return b, true
	}
	if missing[name] || !load() {
		return nil, false
	}
	cover := rasterize(name, px, weights[weight])
	if cover == nil {
		missing[name] = true
		return nil, false
	}
	out := image.NewRGBA(image.Rect(0, 0, px, px))
	for i := range px * px {
		a := uint16(cover[i*4+3]) * uint16(col.A) / 255
		out.Pix[i*4] = uint8(uint16(col.R) * a / 255)
		out.Pix[i*4+1] = uint8(uint16(col.G) * a / 255)
		out.Pix[i*4+2] = uint8(uint16(col.B) * a / 255)
		out.Pix[i*4+3] = uint8(a)
	}
	if len(cache) >= limit {
		clear(cache)
	}
	b := ui.NewBitmap(out)
	cache[k] = b
	return b, true
}

// rasterize draws the symbol into px×px premultiplied RGBA, centered.
func rasterize(name string, px, weight int) []byte {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	pool, _, _ := purego.SyscallN(lib.poolPush)
	defer purego.SyscallN(lib.poolPop, pool)

	sel := objc.RegisterName
	class := func(n string) objc.ID { return objc.ID(objc.GetClass(n)) }
	cs := append([]byte(name), 0)
	str := objc.Send[objc.ID](class("NSString"), sel("stringWithUTF8String:"), unsafe.Pointer(&cs[0]))
	runtime.KeepAlive(cs)
	cfg := objc.Send[objc.ID](class("UIImageSymbolConfiguration"), sel("configurationWithPointSize:weight:"), float64(px), weight)
	img := objc.Send[objc.ID](class("UIImage"), sel("systemImageNamed:withConfiguration:"), str, cfg)
	if img == 0 {
		return nil
	}
	size := lib.size(img, sel("size"))
	if size.W <= 0 || size.H <= 0 {
		return nil
	}

	pix := make([]byte, px*px*4)
	space := lib.space()
	const premultipliedLast, byteOrder32Big = 1, 4 << 12
	ctx := lib.bitmap(unsafe.Pointer(&pix[0]), uintptr(px), uintptr(px), 8, uintptr(px*4), space, premultipliedLast|byteOrder32Big)
	lib.releaseSpace(space)
	if ctx == 0 {
		return nil
	}
	// UIKit draws from the top down, CoreGraphics from the bottom up.
	lib.translate(ctx, 0, float64(px))
	lib.scale(ctx, 1, -1)
	lib.push(ctx)
	k := 0.94 * float64(px) / math.Max(size.W, size.H)
	w, h := size.W*k, size.H*k
	lib.drawIn(img, sel("drawInRect:"), cgRect{X: (float64(px) - w) / 2, Y: (float64(px) - h) / 2, W: w, H: h})
	lib.pop()
	lib.releaseCtx(ctx)
	return pix
}
