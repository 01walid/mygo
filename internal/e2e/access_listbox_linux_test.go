//go:build linux && !android && (amd64 || arm64)

package e2e

import (
	"testing"
)

// TestAccessListBox reads, as Orca does through ATK, a list box built by
// hand (RoleListBox, RoleOption) and a SelectBase's popup: list boxes of
// selectable list items, the option chosen or highlighted selected.
// Focusing an option of the select highlights it without choosing it,
// and pressing one chooses it (#1172). Options of a list box built only
// where it shows say which of all they are (posinset, setsize), and
// options and tabs showing their choice their own way are selected
// (AccessSelected, #1181).
func TestAccessListBox(t *testing.T) {
	t.Skip("1.0: needs SelectBase and the list box roles (RoleListBox, RoleOption, AccessSelected)")
}
