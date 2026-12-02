//go:build linux && !android && (amd64 || arm64)

package e2e

import (
	"testing"
)

// TestAccessDisabled reads, as Orca does through ATK, a button that is
// only unavailable (AccessDisabled, aria-disabled): not enabled, yet
// focusable, and focused when assistive technology asks, where a button
// Disabled is neither.
func TestAccessDisabled(t *testing.T) {
	t.Skip("1.0: needs AccessDisabled (an element unavailable to assistive technology, which still takes the focus)")
}
