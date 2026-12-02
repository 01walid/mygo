package updater

import (
	"strconv"
	"unicode"

	"github.com/egoist/mygo/plugins/updater/internal/markdown"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// notes makes release notes, in the manner of the page of package
// updater. Their text is selectable, and links open in the browser.
func notes(c *ui.Context, blocks []markdown.Block) {
	n := &notesStyle{rtl: notesRightToLeft(blocks), small: rem(c, 12)}
	ui.Column(c).Children(func() { n.blocks(c, blocks, false, 0) })
}

// notesStyle is how release notes look. Like the page's notes, whose dir
// is auto, they are laid out from the right when the language they are
// written in is written from right to left, whatever the window's.
type notesStyle struct {
	rtl   bool
	small float32
}

// rightToLeft reports whether the first strongly directional letter of
// blocks is of a script written from right to left, as text does.
func notesRightToLeft(blocks []markdown.Block) bool {
	var rtl, found bool
	var inlines func([]markdown.Inline)
	text := func(s string) {
		for _, r := range s {
			if found {
				return
			}
			switch {
			case unicode.In(r, unicode.Hebrew, unicode.Arabic, unicode.Syriac, unicode.Thaana, unicode.Nko, unicode.Samaritan, unicode.Mandaic, unicode.Adlam):
				rtl, found = true, true
			case unicode.IsLetter(r):
				found = true
			}
		}
	}
	inlines = func(ins []markdown.Inline) {
		for _, in := range ins {
			text(in.Text)
			inlines(in.Children)
		}
	}
	var walk func([]markdown.Block)
	walk = func(bs []markdown.Block) {
		for _, b := range bs {
			inlines(b.Inlines)
			text(b.Text)
			for _, item := range b.Items {
				walk(item)
			}
			walk(b.Blocks)
		}
	}
	walk(blocks)
	return rtl
}

// blocks makes blocks, apart by the room between paragraphs, or by none
// in the items of a list (tight). depth counts the lists around them.
func (n *notesStyle) blocks(c *ui.Context, blocks []markdown.Block, tight bool, depth int) {
	for i, b := range blocks {
		var gap float32
		switch {
		case i == 0 || tight:
		case b.Kind == markdown.Heading:
			gap = 12
		case blocks[i-1].Kind == markdown.Heading:
			gap = 4
		default:
			gap = 8
		}
		ui.Box(c).Style(ui.Style{Padding: style.Pad(gap, 0, 0, 0)}).Children(func() { n.block(c, b, depth) })
	}
}

// headingSizes are the sizes of headings of levels 1, 2 and the others,
// in parts of 13 DIPs.
var headingSizes = [...]float32{16, 14, 13}

func (n *notesStyle) block(c *ui.Context, b markdown.Block, depth int) {
	switch b.Kind {
	case markdown.Heading:
		size := headingSizes[min(b.Level, len(headingSizes))-1]
		n.paragraph(c, b.Inlines, ui.Style{FontSize: rem(c, size), FontWeight: style.Bold})
	case markdown.List:
		ui.Column(c).Children(func() {
			for i, item := range b.Items {
				ui.Row(c).Style(ui.Style{Align: style.Start}).Children(func() {
					marker := bullet(depth)
					if b.Ordered {
						marker = strconv.Itoa(i+1) + "."
					}
					// The marker ends next to the item.
					ui.Text(c, marker).Style(ui.Style{Width: style.Px(20), NoShrink: true, TextAlign: style.End, Padding: style.Pad(0, 6, 0, 0)})
					ui.Column(c).Style(ui.Style{Grow: 1}).Children(func() { n.blocks(c, item, true, depth+1) })
				})
			}
		})
	case markdown.Quote:
		ui.Row(c).Style(ui.Style{Align: style.Stretch, Gap: 10, TextColor: style.Palette.TextMuted}).Children(func() {
			ui.Box(c).Style(ui.Style{Width: style.Px(3), Background: style.Palette.Border})
			ui.Column(c).Style(ui.Style{Grow: 1}).Children(func() { n.blocks(c, b.Blocks, false, depth) })
		})
	case markdown.Code:
		ui.Box(c).Style(ui.Style{Background: track, Radius: 3, Overflow: style.Clip}).Children(func() {
			ui.Text(c, b.Text).Style(ui.Style{Font: "monospace", FontSize: n.small, NoWrap: true, Padding: style.Pad(6, 8)}).Selectable()
		})
	case markdown.Rule:
		ui.Divider(c)
	default:
		n.paragraph(c, b.Inlines, ui.Style{})
	}
}

// paragraph makes the text of a paragraph or heading, which the user may
// select.
func (n *notesStyle) paragraph(c *ui.Context, inlines []markdown.Inline, st ui.Style) {
	align := style.Start
	if n.rtl {
		align = style.End
	}
	ui.RichText(c, n.spans(nil, inlines, ui.Style{})).Style(st.With(ui.Style{TextAlign: align})).Selectable()
}

// bullet returns the marker of the items of a list in depth lists, as
// browsers draw them.
func bullet(depth int) string {
	switch depth {
	case 0:
		return "•"
	case 1:
		return "◦"
	}
	return "▪"
}

// spans appends the runs of inlines, in st, to out: links open in the
// browser.
func (n *notesStyle) spans(out []ui.Span, inlines []markdown.Inline, st ui.Style) []ui.Span {
	return n.spansIn(out, inlines, st, "")
}

func (n *notesStyle) spansIn(out []ui.Span, inlines []markdown.Inline, st ui.Style, link string) []ui.Span {
	for _, in := range inlines {
		switch in.Kind {
		case markdown.Text:
			out = append(out, ui.Span{Text: in.Text, Style: st, Link: link})
		case markdown.CodeSpan:
			out = append(out, ui.Span{Text: in.Text, Style: st.With(ui.Style{Font: "monospace", FontSize: n.small, Background: track}), Link: link})
		case markdown.Emphasis:
			out = n.spansIn(out, in.Children, st.With(ui.Style{Italic: true}), link)
		case markdown.Strong:
			out = n.spansIn(out, in.Children, st.With(ui.Style{FontWeight: style.Bold}), link)
		case markdown.Link:
			out = n.spansIn(out, in.Children, st, in.URL)
		}
	}
	return out
}
