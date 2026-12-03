package main

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// The orders' styles.
var (
	ordersStyle = cardStyle.With(ui.Style{Overflow: s.Clip})
	headerStyle = ui.Style{
		Direction: s.Horizontal, Align: s.Center, Height: tableHeaderHeight, Padding: s.Pad(0, colOrder), NoShrink: true,
		Background: col(colTableHeaderBG), TextColor: col(colMuted), FontSize: 12, FontWeight: s.Semibold,
	}
	headerRule = bottomRule.With(ui.Style{Background: col(colRule)})
	// The column cells, by the widths between the spec's column offsets;
	// the amount takes the rest and ends 24 DIPs inside the row.
	cellOrder    = ui.Style{Width: colCustomer - colOrder, NoShrink: true, NoWrap: true}
	cellCustomer = ui.Style{Direction: s.Horizontal, Align: s.Center, Width: colStatus - colCustomer, Gap: 40 - avatar, NoShrink: true}
	cellStatus   = ui.Style{Direction: s.Horizontal, Align: s.Center, Width: colProgress - colStatus, NoShrink: true}
	cellProgress = ui.Style{Width: progressWidth, NoShrink: true}
	cellAmount   = ui.Style{Direction: s.Horizontal, Align: s.Center, Justify: s.End, Grow: 1, MinWidth: s.Px(0), Height: s.Fill}
	sortStyle    = ui.Style{Direction: s.Horizontal, Align: s.Center, Justify: s.End, Width: sortWidth, Height: s.Fill, NoShrink: true}
	sortedStyle  = sortStyle.With(ui.Style{TextColor: col(colPrimary)})
	noWrap       = ui.Style{NoWrap: true}

	rowStyle = ui.Style{
		Direction: s.Horizontal, Align: s.Center, Height: orderRowHeight, Padding: s.Pad(0, colOrder), NoShrink: true,
		Background: col(colCardBG), Hover: &ui.Style{Background: col(colRowHover)},
	}
	// listRowStyle fills the list's row across.
	listRowStyle = rowStyle.With(ui.Style{Grow: 1})
	rowRule      = bottomRule.With(ui.Style{Background: col(colRowRule)})
	numberStyle  = cellOrder.With(ui.Style{TextColor: col(colMuted)})
	amountText   = ui.Style{FontWeight: s.Semibold, NoWrap: true}
	trackStyle   = ui.Style{Width: progressWidth, Height: progressHeight, Radius: progressHeight / 2, Background: col(colTrack)}
	fillStyle    = ui.Style{Height: progressHeight, Radius: progressHeight / 2, Background: col(colPrimary)}

	avatarStyles = func() (st [len(avatarColors)]ui.Style) {
		for i, c := range avatarColors {
			st[i] = ui.Style{
				Width: avatar, Height: avatar, Radius: avatar / 2, Align: s.Center, Justify: s.Center, NoShrink: true,
				Background: col(c), TextColor: col(0xffffff), FontSize: 11, FontWeight: s.Semibold,
			}
		}
		return
	}()
	pillStyles = func() (st [4]ui.Style) {
		for _, k := range statusAll {
			bg, fg := k.colors()
			st[k] = ui.Style{
				Direction: s.Horizontal, Align: s.Center, Height: 22, Padding: s.Pad(0, 10), Radius: 11, NoShrink: true,
				Background: col(bg), TextColor: col(fg), FontSize: 12, FontWeight: s.Semibold, NoWrap: true,
			}
		}
		return
	}()
)

// avatarIndex is the index of an avatar color, for its style.
func avatarIndex(c uint32) int { return slices.Index(avatarColors[:], c) }

// ordersCard is the orders card of the overview: the header and one real
// row per order that passes the filters, a keyed For, so a filter or a sort
// keeps and moves the rows rather than making them anew.
func ordersCard(d *dashboard) {
	orders := ordersOf(d.rows)
	shown := ui.NewMemoFunc(func() []order {
		var st [4]bool
		for k, sh := range d.shown {
			st[k] = sh.Get()
		}
		q := d.search.Get()
		out := make([]order, 0, len(orders))
		for _, o := range orders {
			if visible(o, st, q) {
				out = append(out, o)
			}
		}
		return arranged(out, d.sorted.Get())
	}, slices.Equal)
	ui.Column().Style(ordersStyle).Children(func() {
		ordersHeader(d.sorted)
		ui.For(shown, func(o order) int { return o.number }, func(o order) {
			orderRow(o, rowStyle)
		})
	})
}

// ordersHeader is the column titles; a click on AMOUNT flips sorted, and
// the title is PRIMARY while the orders are sorted.
func ordersHeader(sorted *ui.Signal[bool]) {
	ui.Row().Style(headerStyle).Children(func() {
		ui.Text(columns[0]).Style(cellOrder)
		ui.Text(columns[1]).Style(cellCustomer.With(noWrap))
		ui.Text(columns[2]).Style(cellStatus.With(noWrap))
		ui.Text(columns[3]).Style(cellProgress.With(noWrap))
		ui.Row().Style(cellAmount).Children(func() {
			ui.ButtonBase().Label(columns[sortColumn]).Style(func() ui.Style {
				if sorted.Get() {
					return sortedStyle
				}
				return sortStyle
			}).OnClick(func() { sorted.Set(!sorted.Peek()) }).Children(func() {
				ui.Text(columns[sortColumn]).Style(noWrap)
			})
		})
		ui.Box().Style(headerRule)
	})
}

// orderRow is one order: the number, the customer with the avatar, the
// status pill, the progress bar and the amount, over the row's bottom rule.
func orderRow(o order, st ui.Style) {
	ui.Row().Style(st).Children(func() {
		ui.Text(o.numberText()).Style(numberStyle)
		ui.Row().Style(cellCustomer).Children(func() {
			ui.Box().Style(avatarStyles[avatarIndex(o.avatar)]).Children(func() { ui.Text(o.initials) })
			ui.Text(o.customer).Style(noWrap)
		})
		ui.Row().Style(cellStatus).Children(func() {
			ui.Row().Style(pillStyles[o.status]).Children(func() { ui.Text(o.status.label()) })
		})
		ui.Box().Style(cellProgress).Children(func() {
			ui.Box().Style(trackStyle).Children(func() {
				ui.Box().Style(fillStyle.With(ui.Style{Width: s.Px(progressWidth * float32(o.progress) / 100)}))
			})
		})
		ui.Row().Style(cellAmount).Children(func() { ui.Text(o.amount()).Style(amountText) })
		ui.Box().Style(rowRule)
	})
}

// The message cards' styles.
var (
	feedStyle    = ui.Style{Padding: s.Pad(contentPadding), Gap: messageGap}
	messageStyle = cardStyle.With(ui.Style{Direction: s.Horizontal, Align: s.Start, Padding: s.Pad(messagePadY, messagePadX), Gap: messageTextX - messagePadX - messageAvatar})
	msgAvatars   = func() (st [len(avatarColors)]ui.Style) {
		for i, c := range avatarColors {
			st[i] = ui.Style{
				Width: messageAvatar, Height: messageAvatar, Radius: messageAvatar / 2, Align: s.Center, Justify: s.Center, NoShrink: true,
				Background: col(c), TextColor: col(0xffffff), FontSize: 13, FontWeight: s.Semibold,
			}
		}
		return
	}()
	msgText   = ui.Style{Grow: 1, MinWidth: s.Px(0)}
	msgHead   = ui.Style{Direction: s.Horizontal, Align: s.Start, Gap: 8}
	msgAuthor = ui.Style{FontWeight: s.Semibold, LineHeight: messageLine / fontSize, NoWrap: true}
	msgTime   = ui.Style{FontSize: 13, LineHeight: messageLine / 13.0, TextColor: col(colMuted), NoWrap: true}
	msgBody   = ui.Style{LineHeight: messageLine / fontSize}
)

// messagesPage is the feed of rows message cards. The messages never
// change, so a plain loop makes them, once.
func messagesPage(rows int) {
	ui.Column().Style(feedStyle).Children(func() {
		for _, m := range messagesOf(rows) {
			messageCard(m)
		}
	})
}

// messageCard is one message: the avatar, the author and the time, and the
// body, which wraps at the card's padding.
func messageCard(m message) {
	ui.Row().Style(messageStyle).Children(func() {
		ui.Box().Style(msgAvatars[avatarIndex(m.avatar)]).Children(func() { ui.Text(m.initials) })
		ui.Column().Style(msgText).Children(func() {
			ui.Row().Style(msgHead).Children(func() {
				ui.Text(m.author).Style(msgAuthor)
				ui.Text(m.time).Style(msgTime)
			})
			ui.Text(m.body).Style(msgBody)
		})
	})
}
