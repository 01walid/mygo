//go:build !mygo_noinspector && !js

package e2e

import "testing"

// TestContentWindowInspector opens the inspector of native UI with the
// Toggle Developer Tools menu item, beside the content, and closes it.
func TestContentWindowInspector(t *testing.T) {
	t.Skip("1.0: needs the inspector of native UI")
}
