//go:build darwin && !ios

package e2e

import (
	"testing"
)

// TestAccessPasswordWrite sets a password field's value and types into
// it through accessibility, as a password manager fills it: the text
// reaches the app, but no assistive app reads it back, as none reads
// NSSecureTextField's.
func TestAccessPasswordWrite(t *testing.T) {
	t.Skip("1.0: needs password fields (TextInput.Password)")
}
