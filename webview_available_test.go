//go:build !js

package mygo

import (
	"testing"
)

func TestWebViewAvailable(t *testing.T) {
	if !WebViewAvailable() {
		t.Error("WebViewAvailable = false with a webview the fake has")
	}
	onMain(func() { fb.NoWebView = true })
	t.Cleanup(func() { onMain(func() { fb.NoWebView = false }) })
	if WebViewAvailable() {
		t.Error("WebViewAvailable = true with NoWebView set")
	}
}
