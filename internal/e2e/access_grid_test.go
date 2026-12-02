//go:build !js

package e2e

import (
	"fmt"

	"github.com/egoist/mygo/internal/platform"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// gridCell makes a cell of a grid of the app's own named name, telling
// assistive technology more with set if given.
func gridCell(c *ui.Context, name string, set func(n *platform.AccessNode)) ui.Element {
	el := ui.Box(c).Role(ui.RoleCell).Label(name).Style(ui.Style{Padding: style.Pad(2)}).Children(func() { ui.Text(c, name) })
	if set != nil {
		el.Access(set)
	}
	return el
}

// gridRow makes a row of a grid of the app's own, named label as screen
// readers name a row by its cells, telling assistive technology more with
// set.
func gridRow(c *ui.Context, label string, set func(n *platform.AccessNode), cells func()) ui.Element {
	return ui.Row(c).Role(ui.RoleRow).Label(label).Access(set).Children(cells)
}

// spreadsheet shows a spreadsheet of 10,000 rows built only where it shows, as
// a grid of the app's own whose size, rows' and cells' places and spans
// it tells through Access: a row of headers, two rows of which the second
// is chosen, their second cells in the third column, and a row whose
// first cell covers two columns.
func spreadsheet(c *ui.Context) ui.Element {
	return ui.Column(c).Role(ui.RoleGrid).Label("Sheet").Access(func(n *platform.AccessNode) {
		n.RowCount, n.ColCount = 10001, 3
		n.States |= platform.AccessMultiselectable
	}).Children(func() {
		ui.Row(c).Role(ui.RoleRow).Access(func(n *platform.AccessNode) { n.RowIndex = 1 }).Children(func() {
			for _, col := range []string{"A", "B", "C"} {
				ui.Box(c).Role(ui.RoleColumnHeader).Label(col).Style(ui.Style{Padding: style.Pad(2)}).Children(func() { ui.Text(c, col) })
			}
		})
		for r := 4120; r < 4122; r++ {
			gridRow(c, fmt.Sprintf("A%d C%d", r, r), func(n *platform.AccessNode) {
				n.RowIndex = r + 1
				n.States |= platform.AccessSelectable
				if r == 4121 {
					n.States |= platform.AccessChecked
				}
			}, func() {
				gridCell(c, fmt.Sprintf("A%d", r), nil)
				gridCell(c, fmt.Sprintf("C%d", r), func(n *platform.AccessNode) { n.ColIndex = 3 })
			})
		}
		gridRow(c, "Total Sum", func(n *platform.AccessNode) { n.RowIndex = 10001 }, func() {
			gridCell(c, "Total", func(n *platform.AccessNode) { n.ColSpan = 2 })
			gridCell(c, "Sum", nil)
		})
	})
}

// chosenCell returns an Access function telling that a cell of a table
// is one its table chooses among others, chosen or not, as ARIA's
// gridcells with aria-selected.
func chosenCell(chosen bool) func(n *platform.AccessNode) {
	return func(n *platform.AccessNode) {
		n.States |= platform.AccessSelectable
		if chosen {
			n.States |= platform.AccessChecked
		}
	}
}
