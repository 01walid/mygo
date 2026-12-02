package mobile

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// RowOptions are what a ListRow shows.
type RowOptions struct {
	Title, Subtitle string
	// Leading and Trailing make what goes at its ends.
	Leading, Trailing func()
	// Disclosure shows that it goes somewhere: a chevron on Cupertino.
	Disclosure bool
}

// ListRow shows a row of a list, of a height a finger can tap:
// UITableViewCell's on Cupertino and Material's list item on Material,
// with its look of being pressed. OnClick hears its taps.
func ListRow(c *ui.Context, o RowOptions) ui.Element {
	minH := float32(44)
	if Current() == Material {
		minH = 56
	}
	label := o.Title
	if o.Subtitle != "" {
		label += ", " + o.Subtitle // screen readers read the row as one
	}
	row := ui.Row(c).BaseStyle(ui.Style{Direction: style.Horizontal, Align: style.Center, Width: style.Fill, MinHeight: style.Px(minH),
		Padding: style.Pad(10, 16), Gap: 12, Pressed: pressStyle()}).Role(ui.RoleButton).Label(label)
	row.Children(func() {
		if o.Leading != nil {
			o.Leading()
		}
		ui.Column(c).Style(ui.Style{Grow: 1, Gap: 2}).Children(func() {
			ui.Text(c, o.Title)
			if o.Subtitle != "" {
				ui.Text(c, o.Subtitle).Style(ui.Style{FontSize: 14, TextColor: style.Palette.TextMuted})
			}
		})
		if o.Trailing != nil {
			o.Trailing()
		}
		if o.Disclosure && Current() == Cupertino {
			ui.Text(c, "›").Style(ui.Style{FontSize: 20, TextColor: style.Palette.TextMuted})
		}
	})
	return press(c, row)
}

// Section shows rows together under a header: UITableView's inset grouped
// style on Cupertino, with a line between them; on Material, a heading
// over the list.
func Section(c *ui.Context, header string, rows func()) ui.Element {
	cupertino := Current() == Cupertino
	col := ui.Column(c).BaseStyle(ui.Style{Width: style.Fill, Gap: 6})
	if cupertino {
		col.Style(ui.Style{Padding: style.Pad(0, 16)})
	}
	col.Children(func() {
		if header != "" {
			st := ui.Style{FontSize: 13, TextColor: style.Palette.TextMuted}
			if !cupertino {
				st.Padding = style.Pad(0, 16)
			}
			ui.Text(c, header).Style(st)
		}
		body := ui.Column(c).BaseStyle(ui.Style{Width: style.Fill})
		if cupertino {
			body.Style(ui.Style{Background: style.Palette.Surface, Radius: 10, Overflow: style.Clip})
		}
		body.Children(rows)
	})
	return col
}
