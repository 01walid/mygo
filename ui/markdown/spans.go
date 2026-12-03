package markdown

import (
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown/parser"
)

// para is what a paragraph, a heading or a cell shows: the spans of its
// text, which a RichText shows, links and all, with where each span's
// text is in the source, for copying.
type para struct {
	spans []ui.Span
	marks []runMark
	// objects are its math and links' icons drawn by the app, in order
	// (Options.InlineMath and LinkIcon).
	objects []mathObject
	runes   int
	// fading says its spans fade in: they are made anew as they do.
	fading bool
	// refs are the inlines of its mentions, references and code, and
	// resolved where each went, "" for those left text, as Options.Resolve
	// and CodeLink, which resolvers says were set, answered: it is made
	// anew when they answer otherwise.
	refs      []int
	resolved  []string
	resolvers uint8
	// colored are the destinations of its links and the colors
	// Options.LinkColor, which linkColor says was set, gave them.
	colored   []coloredLink
	linkColor bool
}

// runMark notes that the text of a paragraph from rune comes from the
// source's bytes [src, end): exact when it is those bytes, else written
// otherwise there, as an entity or an escape.
type runMark struct {
	rune, src, end int
	exact          bool
}

// mathObject is math within a paragraph that Options.InlineMath made an
// object of: its rune, the source of the math, delimiters included, and
// how it draws. A link's icon (Options.LinkIcon) is one with no source.
type mathObject struct {
	rune, src, end int
	draw           func(p *ui.Painter, r ui.Rect)
}

// spanStyle is the style inlines set as the builder descends: what
// differs from the paragraph's own style.
type spanStyle struct {
	weight              style.Weight
	italic, strike      bool
	underline           bool
	code                bool
	sub                 bool
	mark                bool
	color               Color
	size                float32
	font                string
	inLink, pendingLink bool
}

type spanBuilder struct {
	d     *parser.Document
	th    *Theme
	block int
	in    []parser.Inline
	p     *para
	fade  func(src int) float32 // the opacity of text at a source offset, while revealing
	style spanStyle
	// html is the stack of inline HTML tags open, as <b>.
	html []string
	// notes numbers footnotes by their definitions' order.
	notes func(label string) int
	// link makes the span of a link to dest, which in is: its Link, or
	// its OnClick.
	link func(sp *ui.Span, in *parser.Inline, dest string)
	// linkColor colors links (Options.LinkColor).
	linkColor func(dest string) Color
	// resolve makes mentions, references and code links (Options.Resolve
	// and CodeLink), and resolvers says which of those are set.
	resolve   func(in parser.Inline) (string, bool)
	resolvers uint8
	// base is the size of the paragraph's text, which sub text shrinks.
	base float32
	// math makes math within text objects (Options.InlineMath), and
	// linkIcon the objects at the start of links (Options.LinkIcon).
	math     func(tex string, size float32) (InlineObject, bool)
	linkIcon func(dest string, size float32) (InlineObject, bool)
	// noteClick makes what a click on the reference to the footnote of a
	// label does, and note is the label of the reference being added.
	noteClick func(label string) func()
	note      string
	// cur is the link being built: its inline and destination.
	cur     *parser.Inline
	curDest string
}

// coloredLink is the color Options.LinkColor gave a link to dest.
type coloredLink struct {
	dest  string
	color Color
}

// colorLink returns the color Options.LinkColor gives a link to dest,
// none for Theme.Link, and notes it, for the paragraph to follow its
// answers.
func (sb *spanBuilder) colorLink(dest string) Color {
	if sb.linkColor == nil || dest == "" {
		return Color{}
	}
	c := sb.linkColor(dest)
	sb.p.colored = append(sb.p.colored, coloredLink{dest, c})
	return c
}

// build makes the paragraph of block i, of base style s.
func (sb *spanBuilder) build(p *para, base spanStyle) {
	*p = para{resolvers: sb.resolvers, linkColor: sb.linkColor != nil}
	sb.p = p
	sb.in = sb.d.Inlines(sb.block)
	sb.html = sb.html[:0]
	sb.style = base
	sb.cur = nil
	sb.inlines(0, len(sb.in), base)
}

// add adds text, which comes from the source's [src, end) (exact when it
// is those bytes), in style s.
func (sb *spanBuilder) add(text string, src, end int, exact bool, s spanStyle) {
	if text == "" {
		return
	}
	if sb.fade != nil && exact {
		// Text revealed at different times fades in on its own: cut it
		// where its opacity changes.
		for len(text) > 0 {
			a := sb.fade(src)
			n := len(text)
			for k := 1; k < len(text); k++ {
				if sb.fade(src+k) != a {
					n = k
					break
				}
			}
			for n < len(text) && !utf8.RuneStart(text[n]) {
				n++
			}
			sb.addSpan(text[:n], src, src+n, exact, s, a)
			text, src = text[n:], src+n
		}
		return
	}
	a := float32(1)
	if sb.fade != nil {
		a = sb.fade(src)
	}
	sb.addSpan(text, src, end, exact, s, a)
}

// addAligned adds text that comes from the source's [src, end) written
// with escapes or entities: as many runs as are its bytes, and the rest,
// each escape or entity, of its own, so that copying maps its runes to
// the source's.
func (sb *spanBuilder) addAligned(text string, src, end int, s spanStyle) {
	source := sb.d.Source()[src:end]
	i, j := 0, 0 // in source and in text
	run := 0     // where the run of the same bytes started, in text
	flush := func() {
		if j > run {
			sb.add(text[run:j], src+i-(j-run), src+i, true, s)
		}
	}
	for i < len(source) && j < len(text) {
		switch {
		case source[i] == '\\' && i+1 < len(source) && isEscapable(source[i+1]) && source[i+1] == text[j]:
			flush()
			sb.add(text[j:j+1], src+i, src+i+2, false, s)
			i, j = i+2, j+1
		case source[i] == '&' && entityAt(source, i, text[j:]) > 0:
			n, lit := parser.Entity(source[i:])
			flush()
			sb.add(lit, src+i, src+i+n, false, s)
			i, j = i+n, j+len(lit)
		case source[i] == text[j]:
			i++
			j++
			continue
		default:
			goto rest
		}
		run = j
	}
	flush()
	run = j
rest:
	if j < len(text) {
		if j > run {
			flush()
		}
		sb.add(text[j:], src+i, end, false, s)
	}
}

// isEscapable reports whether a backslash escapes c, as CommonMark's
// ASCII punctuation.
func isEscapable(c byte) bool {
	return strings.IndexByte("!\"#$%&'()*+,-./:;<=>?@[\\]^_`{|}~", c) >= 0
}

// entityAt returns the length of the entity at i of source that text
// starts with, decoded, or 0.
func entityAt(source string, i int, text string) int {
	n, lit := parser.Entity(source[i:])
	if n == 0 || !strings.HasPrefix(text, lit) {
		return 0
	}
	return n
}

// addSpan adds a span of text, which comes from the source's [src, end)
// (exact when it is those bytes), in style s, alpha opaque.
func (sb *spanBuilder) addSpan(text string, src, end int, exact bool, s spanStyle, alpha float32) {
	th := sb.th
	st := ui.Style{FontWeight: s.weight, Italic: s.italic, Strikethrough: s.strike, Underline: s.underline}
	if s.size != 0 {
		st.FontSize = s.size
	}
	if s.font != "" {
		st.Font = s.font
	}
	if s.code {
		st.Font = th.CodeFont
		st.FontSize = sb.size(s) * th.InlineCodeSize
		st.Background = th.CodeBackground
		if !s.inLink {
			st.TextColor = th.Code
		}
	}
	if s.inLink && th.LinkWeight > st.FontWeight {
		st.FontWeight = th.LinkWeight
	}
	if s.sub {
		st.FontSize = sb.size(s) * 0.75
		if s.code {
			st.FontSize *= th.InlineCodeSize
		}
	}
	if s.mark {
		st.Background = th.Mark
	}
	if s.color.IsSet() {
		st.TextColor = s.color
	}
	if s.inLink && !st.TextColor.IsSet() {
		st.TextColor = th.Link
	}
	if alpha < 1 {
		if !st.TextColor.IsSet() {
			st.TextColor = th.Text
		}
		st.TextColor = st.TextColor.Alpha(alpha)
		if st.Background.IsSet() {
			st.Background = st.Background.Alpha(alpha)
		}
		sb.p.fading = true
	}
	sp := ui.Span{Text: text, Style: st}
	if s.inLink && !s.pendingLink && sb.cur != nil && sb.link != nil {
		sb.link(&sp, sb.cur, sb.curDest)
	}
	if sb.note != "" && sb.noteClick != nil {
		sp.OnClick = sb.noteClick(sb.note)
	}
	sb.p.spans = append(sb.p.spans, sp)
	sb.p.marks = append(sb.p.marks, runMark{rune: sb.p.runes, src: src, end: end, exact: exact})
	sb.p.runes += utf8.RuneCountInString(text)
}

// size returns the size of text in style s.
func (sb *spanBuilder) size(s spanStyle) float32 {
	if s.size != 0 {
		return s.size
	}
	return sb.base
}

// addText adds the text of inline n, exact when it is its source's
// bytes, else aligned with them, as an escape or an entity is.
func (sb *spanBuilder) addText(n *parser.Inline, exact bool, s spanStyle) {
	if exact {
		sb.add(n.Text, n.Start, n.End, true, s)
	} else {
		sb.addAligned(n.Text, n.Start, n.End, s)
	}
}

// inLink builds what fn adds as the text of a link to dest, in.
func (sb *spanBuilder) inLink(in *parser.Inline, dest string, fn func()) {
	save, saveDest := sb.cur, sb.curDest
	link := *in
	sb.cur, sb.curDest = &link, dest
	fn()
	sb.cur, sb.curDest = save, saveDest
}

func (sb *spanBuilder) inlines(from, to int, s spanStyle) {
	in := sb.in
	for k := from; k < to; k = in[k].Next {
		n := &in[k]
		switch n.Kind {
		case parser.Text:
			exact := n.End-n.Start == len(n.Text) && sb.d.Source()[n.Start:n.End] == n.Text
			sb.addText(n, exact, sb.htmlStyle(s))
		case parser.SoftBreak:
			sb.add(" ", n.Start, n.End, false, s)
		case parser.LineBreak:
			sb.add("\n", n.Start, n.End, false, s)
		case parser.Mention, parser.Reference:
			exact := n.End-n.Start == len(n.Text) && sb.d.Source()[n.Start:n.End] == n.Text
			dest, ok := "", false
			if sb.resolve != nil {
				dest, ok = sb.resolve(*n)
				if !ok {
					dest = ""
				}
			}
			sb.p.refs = append(sb.p.refs, k)
			sb.p.resolved = append(sb.p.resolved, dest)
			if dest == "" || s.inLink {
				sb.addText(n, exact, sb.htmlStyle(s))
				continue
			}
			cs := sb.htmlStyle(s)
			cs.inLink, cs.color = true, sb.colorLink(dest)
			if n.Kind == parser.Mention {
				// As GitHub shows them.
				cs.weight = sb.th.StrongWeight
			}
			sb.inLink(n, dest, func() { sb.addText(n, exact, cs) })
		case parser.Code:
			cs := sb.htmlStyle(s)
			cs.code = true
			// The code's text is its source's bytes but for the spaces
			// stripped at its ends and line endings as spaces.
			a, z := codeStart(sb.d.Source(), n), n.End-(codeStart(sb.d.Source(), n)-n.Start)
			if z-a == len(n.Text)+2 && sb.d.Source()[a] == ' ' {
				a++
			}
			dest := ""
			if sb.resolve != nil && sb.resolvers&2 != 0 {
				if d, ok := sb.resolve(*n); ok {
					dest = d
				}
				sb.p.refs = append(sb.p.refs, k)
				sb.p.resolved = append(sb.p.resolved, dest)
			}
			if dest == "" || s.inLink {
				sb.add(n.Text, a, min(a+len(n.Text), z), z-a == len(n.Text), cs)
				continue
			}
			// A link of its own that keeps the code's look.
			cs.inLink = true
			if c := sb.colorLink(dest); c.IsSet() {
				cs.color = c
			}
			sb.inLink(n, dest, func() { sb.add(n.Text, a, min(a+len(n.Text), z), z-a == len(n.Text), cs) })
		case parser.Emphasis:
			cs := s
			cs.italic = true
			sb.inlines(k+1, n.Next, cs)
		case parser.Strong:
			cs := s
			cs.weight = sb.th.StrongWeight
			if !cs.color.IsSet() && !cs.inLink && sb.th.Strong != sb.th.Text {
				cs.color = sb.th.Strong
			}
			sb.inlines(k+1, n.Next, cs)
		case parser.Strikethrough:
			cs := s
			cs.strike = true
			sb.inlines(k+1, n.Next, cs)
		case parser.Link:
			if s.inLink {
				sb.inlines(k+1, n.Next, s)
				continue
			}
			cs := s
			cs.inLink, cs.pendingLink = true, n.Pending
			cs.color = Color{} // the link's
			if !n.Pending {
				// A link still being written has none yet.
				cs.color = sb.colorLink(n.Dest)
			}
			sb.inLink(n, n.Dest, func() {
				sb.addLinkIcon(n, cs)
				sb.inlines(k+1, n.Next, cs)
			})
		case parser.Image:
			// Images within text show their description; a paragraph of
			// images alone shows the images (see imagesOnly).
			cs := s
			cs.color = sb.th.Muted
			alt := parser.PlainText(in[k+1 : n.Next])
			if alt == "" {
				alt = "image"
			}
			sb.add("["+alt+"]", n.Start, n.End, false, cs)
		case parser.HTML:
			if !sb.inlineHTML(n) {
				sb.add(n.Text, n.Start, n.End, true, s)
			}
		case parser.Math:
			if sb.mathObject(n, sb.htmlStyle(s)) {
				continue
			}
			// Math within text shows as its TeX, as code.
			cs := s
			cs.font = sb.th.CodeFont
			cs.color = sb.th.Muted
			if !cs.italic {
				cs.size = sb.th.em(sb.th.CodeSize)
			}
			sb.add(n.Text, mathStart(sb.d.Source(), n), n.End, false, cs)
		case parser.FootnoteRef:
			cs := s
			cs.sub = true
			cs.color = sb.th.Link
			num := 0
			if sb.notes != nil {
				num = sb.notes(n.Text)
			}
			label := n.Text
			if num > 0 {
				label = itoa(num)
			}
			// A click scrolls to the footnote.
			sb.note = n.Text
			sb.add("["+label+"]", n.Start, n.End, false, cs)
			sb.note = ""
		}
	}
}

// linkIconJoiner, a word joiner, keeps a link's icon on the line of its
// first word: lines break around an object. It copies as nothing, as the
// icon does.
const linkIconJoiner = '\u2060'

// objectSize returns the size of the text around an object in style s.
func (sb *spanBuilder) objectSize(s spanStyle) float32 {
	size := sb.size(s)
	if s.sub {
		size *= 0.75
	}
	return size
}

// addObject adds o as an object of the text, from the source's [src,
// end), in style s: a link's when s is in one.
func (sb *spanBuilder) addObject(o InlineObject, src, end int, s spanStyle, size float32) {
	p := sb.p
	p.objects = append(p.objects, mathObject{rune: p.runes, src: src, end: end, draw: o.Draw})
	sp := ui.Span{Text: "\uFFFC", Style: ui.Style{FontSize: size},
		ObjectWidth: o.Width, ObjectHeight: max(o.Height, 0), ObjectDescent: max(o.Depth, 0)}
	if s.inLink && !s.pendingLink && sb.cur != nil && sb.link != nil {
		sb.link(&sp, sb.cur, sb.curDest)
	}
	if sb.fade != nil && sb.fade(src) < 1 {
		// Its paragraph is made anew as it fades in, which it does not.
		p.fading = true
	}
	p.spans = append(p.spans, sp)
	p.marks = append(p.marks, runMark{rune: p.runes, src: src, end: end})
	p.runes++
}

// addLinkIcon adds the object Options.LinkIcon makes for link n, in style
// s, at its start. It comes from no source, so that it copies as nothing.
func (sb *spanBuilder) addLinkIcon(n *parser.Inline, s spanStyle) {
	if sb.linkIcon == nil || n.Pending {
		return
	}
	size := sb.objectSize(s)
	o, ok := sb.linkIcon(n.Dest, size)
	if !ok || !(o.Width > 0) {
		return
	}
	sb.addObject(o, n.Start, n.Start, s, size)
	sb.addSpan(string(linkIconJoiner), n.Start, n.Start, false, s, 1)
}

// mathObject adds math n, within text of style s, as the object
// Options.InlineMath makes of it, and reports whether it made one.
func (sb *spanBuilder) mathObject(n *parser.Inline, s spanStyle) bool {
	if sb.math == nil {
		return false
	}
	size := sb.objectSize(s)
	o, ok := sb.math(n.Text, size)
	if !ok || !(o.Width > 0) {
		return false
	}
	sb.addObject(o, n.Start, n.End, s, size)
	return true
}

// codeStart returns where a code span's text starts in the source.
func codeStart(src string, n *parser.Inline) int {
	i := n.Start
	for i < n.End && src[i] == '`' {
		i++
	}
	return i
}

func mathStart(src string, n *parser.Inline) int {
	i := n.Start
	for i < n.End && (src[i] == '$' || src[i] == '\\' || src[i] == '(' || src[i] == '[') && i-n.Start < 2 {
		i++
	}
	return i
}

func itoa(n int) string {
	if n < 10 && n >= 0 {
		return string(rune('0' + n))
	}
	var b [20]byte
	i := len(b)
	neg := n < 0
	if neg {
		n = -n
	}
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		b[i] = '-'
	}
	return string(b[i:])
}

// inlineHTML applies the inline HTML tags of formatting language models
// write, <b>, <i>, <code>, <br> and the like, and reports whether n's tag
// was one: others show as text.
func (sb *spanBuilder) inlineHTML(n *parser.Inline) bool {
	tag := n.Text
	t := strings.ToLower(strings.Trim(tag, "<>/ \t\n"))
	if i := strings.IndexAny(t, " \t\n"); i >= 0 {
		t = t[:i]
	}
	closing := strings.HasPrefix(tag, "</")
	switch t {
	case "br":
		sb.addSpan("\n", n.Start, n.End, false, sb.style, 1)
		return true
	case "b", "strong", "i", "em", "u", "ins", "s", "del", "strike", "code", "kbd", "samp", "mark", "sub", "sup", "small":
	default:
		return false
	}
	if closing {
		for i := len(sb.html) - 1; i >= 0; i-- {
			if sb.html[i] == t {
				sb.html = append(sb.html[:i], sb.html[i+1:]...)
				break
			}
		}
	} else if !strings.HasSuffix(tag, "/>") {
		sb.html = append(sb.html, t)
	}
	return true
}

// htmlStyle returns s with the inline HTML tags open applied.
func (sb *spanBuilder) htmlStyle(s spanStyle) spanStyle {
	for _, t := range sb.html {
		switch t {
		case "b", "strong":
			s.weight = sb.th.StrongWeight
		case "i", "em":
			s.italic = true
		case "u", "ins":
			s.underline = true
		case "s", "del", "strike":
			s.strike = true
		case "code", "kbd", "samp":
			s.code = true
		case "mark":
			s.mark = true
		case "sub", "sup", "small":
			s.sub = true
		}
	}
	return s
}

// imagesOnly reports whether the inlines are images, and the spaces
// between them, alone: a paragraph showing them as images.
func imagesOnly(in []parser.Inline) bool {
	n := 0
	for k := 0; k < len(in); k = in[k].Next {
		switch in[k].Kind {
		case parser.Image:
			n++
		case parser.SoftBreak, parser.LineBreak:
		case parser.Text:
			if strings.TrimSpace(in[k].Text) != "" {
				return false
			}
		default:
			return false
		}
	}
	return n > 0
}

// sourceAt returns the source offset of rune r of the paragraph's text:
// for the end of a selection (end), that of the text before it, so that
// what follows, as an emphasis's opening *, stays out.
func (p *para) sourceAt(src string, r int, end bool) int {
	if len(p.marks) == 0 {
		return 0
	}
	lo, hi := 0, len(p.marks)
	for lo < hi {
		m := (lo + hi) / 2
		if p.marks[m].rune <= r {
			lo = m + 1
		} else {
			hi = m
		}
	}
	k := max(lo-1, 0)
	m := p.marks[k]
	if r <= m.rune {
		if end && k > 0 {
			return p.marks[k-1].end
		}
		return m.src
	}
	if !m.exact {
		return m.end
	}
	off := m.src
	for n := m.rune; n < r && off < m.end; n++ {
		_, w := utf8.DecodeRuneInString(src[off:])
		off += w
	}
	return off
}
