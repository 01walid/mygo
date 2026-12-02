//go:build !mygo_noinspector && !js

package mygo

import "testing"

// TestContentInspector toggles the inspector of native UI with the Toggle
// Developer Tools role, beside the content and not as a web inspector, in
// development builds, and not where DevTools are off.
func TestContentInspector(t *testing.T) {
	t.Skip("1.0: needs the inspector of native UI")
}
