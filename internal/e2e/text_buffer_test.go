//go:build !js

package e2e

import (
	"testing"
)

// TestContentWindowTextBufferInputMethod composes in the second
// paragraph of a text area editing a TextBuffer, which lays out only the
// paragraphs in view.
func TestContentWindowTextBufferInputMethod(t *testing.T) {
	t.Skip("1.0: needs ui.TextBuffer and TextAreaBuffer (a text area laying out only the paragraphs in view)")
}
