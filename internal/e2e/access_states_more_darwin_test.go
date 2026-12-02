//go:build darwin && !ios

package e2e

import (
	"slices"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/internal/platform"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TestAccessRoleDescriptionPopupSelected reads, as VoiceOver does, a
// carousel's role description, a button opening a list box, and a
// grid's day chosen without painting it.
func TestAccessRoleDescriptionPopupSelected(t *testing.T) {
	var frames atomic.Int32
	view := func(c *ui.Context) {
		ui.Column(c).Style(ui.Style{Width: style.Fill, Height: style.Fill, Padding: style.Pad(20), Gap: 10}).Draw(countFrames(&frames)).Children(func() {
			ui.Column(c).Role(ui.RoleGroup).Label("Highlights").Access(func(n *platform.AccessNode) { n.RoleDescription = "carousel" })
			ui.Button(c, "Fruit").Access(func(n *platform.AccessNode) { n.HasPopup = platform.PopupListBox })
			ui.Column(c).Role(ui.RoleTable).Label("November").Children(func() {
				ui.Row(c).Role(ui.RoleRow).Style(ui.Style{Gap: 8}).Children(func() {
					ui.Text(c, "Day").Role(ui.RoleColumnHeader).Access(func(n *platform.AccessNode) { n.States |= platform.AccessSortDescending })
					ui.Text(c, "Note").Role(ui.RoleColumnHeader)
				})
				ui.Row(c).Role(ui.RoleRow).Style(ui.Style{Gap: 8}).Children(func() {
					ui.Text(c, "1").Role(ui.RoleCell).Access(chosenCell(false))
					ui.Text(c, "2").Role(ui.RoleCell).Access(chosenCell(true))
				})
			})
		})
	}
	w := newWindow(t, mygo.WindowOptions{Title: "States", Width: 400, Height: 300, Content: ui.View(view)})
	eventually(t, "a frame", func() bool { return frames.Load() > 0 })
	// The headers' roles through the newer API, which VoiceOver reads,
	// as through the older one below.
	for label, want := range map[string]string{"Day": "AXButton/AXSortButton", "Note": "AXCell"} {
		eventually(t, label+"'s role", func() bool {
			nodes, _ := accessibility(w)
			return slices.ContainsFunc(nodes, func(n accessNode) bool {
				return n.label == label && n.role == want
			})
		})
	}
	// VoiceOver asks for the attributes an element names, and reads a
	// table's choice by its rows, as NSTableView's: the row of the chosen
	// cell is chosen, and the cells say which column they are in, under
	// which header. It reads no cell's AXSelected, so the chosen cell
	// says it after its name. The header sorting the rows is a sort
	// button, as NSTableHeaderView's.
	// The ranges and arrays read as descriptions, which hold want.
	for _, c := range []struct{ label, attr, want string }{
		{"Highlights", "AXRoleDescription", "carousel"},
		{"Fruit", "AXPopupValue", "listbox"},
		{"2, selected", "AXSelected", "1"},
		{"1", "AXSelected", "0"},
		{"1", "AXColumnIndexRange", "{0, 1}"},
		{"2, selected", "AXColumnIndexRange", "{1, 1}"},
		{"2, selected", "AXRowIndexRange", "{1, 1}"},
		{"1", "AXColumnHeaderUIElements", "MyGoAccessibilityElement"},
		{"November", "AXSelectedCells", "MyGoAccessibilityElement"},
		{"November", "AXSelectedRows", "MyGoAccessibilityElement"},
		{"November", "AXColumnHeaderUIElements", "MyGoAccessibilityElement"},
		{"Day", "AXRole", "AXButton"},
		{"Day", "AXSubrole", "AXSortButton"},
		{"Day", "AXSortDirection", "AXDescendingSortDirection"},
		{"Note", "AXRole", "AXCell"},
		{"Note", "AXSortDirection", "AXUnknownSortDirection"},
	} {
		eventually(t, c.label+"'s "+c.attr, func() bool {
			v, _, named, ok := axAttribute(w, c.label, c.attr)
			partial := strings.HasSuffix(c.attr, "Range") || strings.HasSuffix(c.attr, "s")
			return ok && (named || c.attr == "AXRole" || c.attr == "AXSubrole") && (v == c.want || partial && strings.Contains(v, c.want))
		})
	}
}
