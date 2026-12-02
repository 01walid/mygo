//go:build linux && !android && (amd64 || arm64)

package e2e

import (
	"math"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/internal/linux"
)

const gtk4Frame = `decoration { border-radius: 12px; box-shadow: 0 3px 9px 1px rgba(0, 0, 0, .28); }
.maximized decoration, .fullscreen decoration, .tiled decoration { border-radius: 0; }
.csd.popup decoration, tooltip.csd decoration { border-radius: 5px; }
headerbar { min-height: 46px; padding: 0 6px; background-color: #f9fafb;
            background-image: none; border-width: 0; box-shadow: none; }
button.titlebutton { min-width: 24px; min-height: 24px; margin: 0 3px; padding: 0;
                     border: none; border-radius: 9999px; background-color: transparent; }`

func titleBarStyle() (s linux.TitleBarStyle) {
	mygo.RunOnMain(func() { s = linux.TestTitleBarStyle() })
	return s
}

func titleButtonSizes(w *mygo.Window) (sizes [][2]int) {
	mygo.RunOnMain(func() { sizes = linux.TestTitleButtonSizes(w.NativeHandle()) })
	return sizes
}

func sameColor(a, b [4]float64) bool {
	for i := range a {
		if math.Abs(a[i]-b[i]) > 1e-6 {
			return false
		}
	}
	return true
}

func gtkCSSBeforeRun() (applied func() bool) {
	err := mygo.Theme.SetGTKCSS(`button.titlebutton { min-width: 32px; min-height: 32px; padding: 0; border: none; }`)
	return func() bool { return err == nil && linux.TestTitleBarStyle().Button == [2]int{32, 32} }
}
