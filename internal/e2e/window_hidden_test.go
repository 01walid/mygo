//go:build !js

package e2e

import (
	"testing"
)

// TestWindowHiddenBuildsAsItHides checks the promise of
// Context.WindowHidden: a view that asks builds once as its window hides,
// out of sight, and again as it shows. A frame waiting for the display
// would never come: a minimized or hidden window's display link stops on
// macOS, and Windows sends a minimized window no WM_PAINT. Linux and
// Windows tell only that a window is minimized, and Xvfb has no window
// manager to minimize one.
func TestWindowHiddenBuildsAsItHides(t *testing.T) {
	t.Skip("1.0: needs Context.WindowHidden")
}
