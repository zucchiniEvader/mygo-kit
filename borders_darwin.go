package kit

import (
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

// Both symbols arrived in Accessibility on iOS and macOS 26.1. Load
// them optionally so applications still launch on older systems.
var borderSettings = sync.OnceValues(func() (func() bool, objc.ID) {
	lib, err := purego.Dlopen("/System/Library/Frameworks/Accessibility.framework/Accessibility", purego.RTLD_LAZY|purego.RTLD_LOCAL)
	if err != nil {
		return nil, 0
	}
	fn, err := purego.Dlsym(lib, "AXShowBordersEnabled")
	if err != nil {
		return nil, 0
	}
	addr, err := purego.Dlsym(lib, "AXShowBordersEnabledStatusDidChangeNotification")
	if err != nil {
		return nil, 0
	}
	var read func() bool
	purego.RegisterFunc(&read, fn)
	// The exported variable contains an NSNotificationName (NSString *).
	return read, *(*objc.ID)(*(*unsafe.Pointer)(unsafe.Pointer(&addr)))
})

func systemBorders(changed func(bool)) (bool, func()) {
	read, name := borderSettings()
	if read == nil || name == 0 {
		return false, nil
	}
	sel := objc.RegisterName
	center := objc.Send[objc.ID](objc.ID(objc.GetClass("NSNotificationCenter")), sel("defaultCenter"))
	queue := objc.Send[objc.ID](objc.ID(objc.GetClass("NSOperationQueue")), sel("mainQueue"))
	block := objc.NewBlock(func(_ objc.Block, _ objc.ID) { changed(read()) })
	token := objc.Send[objc.ID](center, sel("addObserverForName:object:queue:usingBlock:"), name, objc.ID(0), queue, block)
	block.Release()
	return read(), func() { objc.Send[objc.ID](center, sel("removeObserver:"), token) }
}
