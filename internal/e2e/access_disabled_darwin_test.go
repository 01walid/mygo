//go:build darwin && !ios

package e2e

import (
	"testing"
)

// TestAccessDisabled reads, as VoiceOver does, a button that is only
// unavailable (AccessDisabled, aria-disabled): AXEnabled false, yet
// focused when assistive technology asks, and not pressed, where a button
// Disabled takes neither.
func TestAccessDisabled(t *testing.T) {
	t.Skip("1.0: needs AccessDisabled (an element unavailable to assistive technology, which still takes the focus)")
}
