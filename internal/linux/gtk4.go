//go:build linux && !android && (amd64 || arm64)

package linux

import (
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
)

// What GTK 4's widgets have in common, for the backend.

// gdkSurface returns the GdkSurface of a window, 0 before it is realized.
func (w *window) gdkSurface() ptr { return widgetSurface(w.win) }

// widgetSurface returns the GdkSurface of the native a widget is in (its
// window, or a popover), 0 before it is realized.
func widgetSurface(widget ptr) ptr {
	if widget == 0 {
		return 0
	}
	n := gtkWidgetGetNative(widget)
	if n == 0 {
		return 0
	}
	return gtkNativeGetSurface(n)
}

// handlers are Go functions connected to signals by connectFunc, by key.
var handlers = &funcs{m: map[ptr]func(instance ptr){}}

type funcs struct {
	mu   sync.Mutex
	next ptr
	m    map[ptr]func(instance ptr)
}

func (f *funcs) add(fn func(instance ptr)) ptr {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.next++
	f.m[f.next] = fn
	return f.next
}

func (f *funcs) get(key ptr) func(instance ptr) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.m[key]
}

// drop forgets a function, which its signal may no longer call.
func (f *funcs) drop(key ptr) {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.m, key)
}

var cbFunc, cbIntFunc ptr

// intHandlers are Go functions connected to signals by connectInt.
var intHandlers = &funcs{m: map[ptr]func(instance ptr){}}

// connectInt connects fn to a signal whose handlers take the instance, an
// int and the user data, as GtkDialog's response, and returns the key
// that intHandlers.drop forgets it by.
func connectInt(instance ptr, signal string, fn func(int32)) ptr {
	key := intHandlers.add(func(v ptr) { fn(int32(uint32(v))) })
	connect(instance, signal, cbIntFunc, key)
	return key
}

// connectFunc connects fn to a signal whose handlers take the instance and
// the user data alone, as destroy and closed, and returns the key that
// handlers.drop forgets it by. The handler returns FALSE, for signals
// that return a gboolean.
func connectFunc(instance ptr, signal string, fn func(instance ptr)) ptr {
	key := handlers.add(fn)
	connect(instance, signal, cbFunc, key)
	return key
}

func initGTK4Callbacks() {
	cbIntFunc = purego.NewCallback(func(instance, v, data ptr) ptr {
		if fn := intHandlers.get(data); fn != nil {
			fn(v)
		}
		return 0
	})
	cbFunc = purego.NewCallback(func(instance, data ptr) ptr {
		if fn := handlers.get(data); fn != nil {
			fn(instance)
		}
		return 0
	})
}

// listModel returns the items of a GListModel, each with the reference
// g_list_model_get_item gives, which release drops.
func listModel(m ptr) (items []ptr, release func()) {
	n := gListModelGetNItems(m)
	items = make([]ptr, 0, n)
	for i := range n {
		items = append(items, gListModelGetItem(m, i))
	}
	return items, func() {
		for _, it := range items {
			gObjectUnref(it)
		}
	}
}

// serverDecorates reports whether GTK lets the Wayland compositor decorate
// the windows it does not decorate itself, as tiling compositors would
// (gdk_wayland_display_prefers_ssd, which GTK 4 keeps to itself): GTK
// decorates a window that asks for decorations itself unless so, which its
// csd style class tells once it is realized.
func serverDecorates() bool {
	probe := gtkWindowNew()
	defer gtkWindowDestroy(probe)
	gtkWidgetRealize(probe)
	return !gtkWidgetHasCSSClass(probe, cs("csd"))
}

// bytesOf returns a GBytes copying data.
func bytesOf(data []byte) ptr {
	if len(data) == 0 {
		return gBytesNew(nil, 0)
	}
	return gBytesNew(unsafe.Pointer(&data[0]), uintptr(len(data)))
}

// textureFromPNG decodes an image GDK reads (PNG, JPEG, TIFF) into a
// GdkTexture, 0 if it cannot.
func textureFromPNG(png []byte) ptr {
	if len(png) == 0 {
		return 0
	}
	b := bytesOf(png)
	defer gBytesUnref(b)
	var gerr ptr
	t := gdkTextureNewFromBytes(b, &gerr)
	if gerr != 0 {
		gErrorFree(gerr)
		return 0
	}
	return t
}

// pngFromTexture encodes a GdkTexture as PNG.
func pngFromTexture(t ptr) []byte {
	b := gdkTextureSaveToPNGBytes(t)
	if b == 0 {
		return nil
	}
	defer gBytesUnref(b)
	var n uintptr
	data := gBytesGetData(b, &n)
	if n == 0 {
		return nil
	}
	return append([]byte(nil), unsafe.Slice((*byte)(data), n)...)
}
