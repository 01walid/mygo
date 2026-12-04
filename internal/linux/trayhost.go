//go:build linux && !android && (amd64 || arm64)

package linux

import (
	"fmt"

	"github.com/egoist/mygo/internal/platform"
)

// Tray icons went through libayatana-appindicator3, which is GTK 3's and
// cannot load beside GTK 4: until the tray speaks StatusNotifierItem over
// D-Bus itself, NewTray reports that tray icons are unsupported.

// tray is a tray icon, which Backend.trays holds.
type tray struct {
	h platform.TrayHandler
}

// traysAppearanceChanged is linked by NewTray: portal settings changes
// reach every app, but only those with a tray need its image code.
var traysAppearanceChanged func()

func (b *Backend) NewTray(id string, h platform.TrayHandler) (platform.Tray, error) {
	return nil, fmt.Errorf("mygo: tray icons need a StatusNotifierItem of GTK 4's: %w", platform.ErrUnsupported)
}
