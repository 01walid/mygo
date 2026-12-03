package ui

import (
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/internal/platform"
	"github.com/egoist/mygo/internal/text"
	"github.com/egoist/mygo/style"
)

// textEdit is the editing of a TextInput or a TextArea: their text, kept a
// paragraph at a time, the caret and the selection, what an input method
// composes, the history of edits, and how keys, the pointer and input
// methods change them. A TextInput is one paragraph that never wraps and
// scrolls sideways; a TextArea wraps its paragraphs at its width and
// scrolls up and down.
//
// A paragraph keeps its layout until an edit changes its text, or a new
// width or font its lines: a key typed shapes the paragraph it is typed in
// alone.
type textEdit struct {
	e     *engine
	id    nodeID
	value *Signal[string]
	multi bool
	// traits are what an on-screen keyboard shows for it (keyboard.go).
	traits platform.TextTraits

	// text is the value as the editor last wrote or read it, runes its
	// runes, and paras its paragraphs, laid out in style ts at width
	// (inf for none).
	text  string
	runes []rune
	paras []editPara
	ts    text.Style
	width float32
	// laid tells that every paragraph has its layout at width in ts, and
	// height is their heights' sum.
	laid   bool
	height float32

	// caret and anchor are the ends of the selection, in runes.
	caret, anchor int
	// goalX is the x the caret keeps as Up and Down move it, while goal.
	goalX float32
	goal  bool
	// composing is the text an input method composes at the caret, with
	// its caret composeAt runes in.
	composing string
	composeAt int
	// imeBase is the start of the paragraph input methods last read.
	imeBase int

	// scrollX and scrollY are how far the text is scrolled; viewW and
	// viewH the size of the box it shows in, as last painted. reveal
	// scrolls the caret into view as the input paints next.
	scrollX, scrollY float32
	viewW, viewH     float32
	reveal           bool

	// unit is what the press selects by (1 runes, 2 words, 3
	// paragraphs with their newlines), and from and to what it selected
	// first, which dragging extends.
	unit     int
	from, to int

	hist        textHistory
	placeholder string
	submit      func()
	// keys takes the keys first, for a widget built on the input, as the
	// arrows and Enter of its suggestions.
	keys     func(KeyEvent) bool
	readOnly bool
	// search tells assistive technology that the input is for searching
	// (SearchField).
	search bool
	// password shows the text as bullets and keeps it from being copied
	// or read by assistive technology (TextInputElement.Password).
	password bool
	// complete is what the input's suggestions complete, for assistive
	// technology (TextInputElement.AutoComplete).
	complete platform.AccessAutoComplete
}

// editPara is a paragraph of a textEdit's text: its text, its first rune
// in the whole text and how many runes it has, its layout and where it is.
type editPara struct {
	s     string
	start int
	n     int
	l     *text.Layout
	b     *text.Boundaries
	y, h  float32
}

// newTextEdit returns the editor of the element id, editing value.
func newTextEdit(e *engine, id nodeID, value *Signal[string], multi bool) *textEdit {
	ed := &textEdit{e: e, id: id, value: value, multi: multi, width: -1}
	ed.setText(value.Peek())
	ed.caret = len(ed.runes)
	ed.anchor = ed.caret
	x := e.x(id)
	x.widget = ed
	x.onScroll = ed.scrollBy
	e.n(id).flags |= flagTextInput | flagFocusable | flagClickable
	x.onKey = ed.key
	x.onPointer = ed.pointer
	x.draw = ed.draw
	Effect(func() {
		s := value.Get()
		x.value = s
		if s == ed.text {
			return
		}
		// The app set the value. It joins the last edit in the history,
		// which undo takes back with it, as a text the app transforms or a
		// log it appends to; what was undone can no longer be redone.
		ed.composing = ""
		ed.setText(s)
		ed.hist.redo = ed.hist.redo[:0]
		ed.hist.last = editOther
		n := len(ed.runes)
		ed.caret, ed.anchor = min(ed.caret, n), min(ed.anchor, n)
		ed.changed()
	})
	return ed
}

// setText makes s the editor's text, keeping the layouts of the
// paragraphs that did not change.
func (ed *textEdit) setText(s string) {
	if s == ed.text && ed.paras != nil {
		return
	}
	ed.text = s
	ed.runes = []rune(s)
	var parts []string
	if ed.multi {
		parts = strings.Split(s, "\n")
	} else {
		parts = []string{s}
	}
	old := ed.paras
	paras := make([]editPara, len(parts))
	i := 0
	for i < len(parts) && i < len(old) && old[i].s == parts[i] {
		paras[i] = old[i]
		i++
	}
	j := 0
	for j < len(parts)-i && j < len(old)-i && old[len(old)-1-j].s == parts[len(parts)-1-j] {
		paras[len(parts)-1-j] = old[len(old)-1-j]
		j++
	}
	for k := i; k < len(parts)-j; k++ {
		paras[k] = editPara{s: parts[k]}
	}
	start := 0
	for k := range paras {
		paras[k].start = start
		paras[k].n = utf8.RuneCountInString(paras[k].s)
		start += paras[k].n + 1
	}
	ed.paras = paras
	ed.laid = false
}

// params returns the parameters of a paragraph's layout.
func (ed *textEdit) params(s string) text.Params {
	p := text.Params{Text: s, Style: ed.ts, KeepSpaces: true}
	if ed.multi && ed.width < inf {
		p.Width = max(ed.width, 1)
	} else {
		p.NoWrap = true
	}
	return p
}

// layout lays the paragraphs out at width, in the style the element's
// text has, those that changed alone.
func (ed *textEdit) layout(width float32) {
	if !ed.multi {
		width = inf
	}
	ts := ed.e.textStyleOf(ed.id).ts
	if ts != ed.ts || width != ed.width {
		ed.ts, ed.width, ed.laid = ts, width, false
	}
	if ed.laid {
		return
	}
	cp := -1
	if ed.composing != "" {
		cp = ed.paraOf(ed.caret)
	}
	var y float32
	for k := range ed.paras {
		pa := &ed.paras[k]
		s := pa.s
		if k == cp {
			at := runeOffset(s, ed.caret-pa.start)
			s = s[:at] + ed.composing + s[at:]
		}
		if ed.password {
			// A bullet a rune: the caret's places are the text's.
			s = strings.Repeat("•", utf8.RuneCountInString(s))
		}
		p := ed.params(s)
		if pa.l == nil || pa.l.Params != p {
			if pa.l != nil && pa.l.Params.Text == s && pa.l.Params.Style == p.Style {
				// The same text in the same font: only its lines break
				// again.
				pa.l = ed.e.text.LayoutFrom(pa.l, p)
			} else {
				pa.l = ed.e.text.Layout(p)
			}
			ed.e.stats.Shaped++
		}
		pa.y, pa.h = y, pa.l.Height
		if len(pa.l.Lines) == 0 {
			_, _, pa.h = ed.e.text.Metrics(ts)
		}
		y += pa.h
	}
	ed.height = y
	ed.laid = true
}

// relayout lays the paragraphs out at the width they were last laid out
// at, before keys and the pointer find places in them.
func (ed *textEdit) relayout() {
	w := ed.width
	if w < 0 {
		w = inf
	}
	ed.layout(w)
}

// measureContent sizes the text: a line, or the paragraphs wrapped at
// maxW.
func (ed *textEdit) measureContent(maxW, maxH float32) (float32, float32) {
	ts := ed.e.textStyleOf(ed.id).ts
	_, _, lh := ed.e.text.Metrics(ts)
	lh = float32(int(lh + 0.999))
	if !ed.multi {
		return 0, lh
	}
	if maxW >= inf {
		// Unwrapped: a line a paragraph, which takes no shaping.
		return 0, lh * float32(len(ed.paras))
	}
	ed.layout(caretRoom(maxW))
	return 0, max(ed.height, lh)
}

// caretRoom returns the width paragraphs wrap at in a box w wide: the
// last column stays for the caret.
func caretRoom(w float32) float32 {
	if w > 1 {
		return w - 1
	}
	return w
}

// runeOffset returns the byte offset of rune i of s.
func runeOffset(s string, i int) int {
	for at := range s {
		if i == 0 {
			return at
		}
		i--
	}
	return len(s)
}

// paraOf returns the paragraph holding rune i.
func (ed *textEdit) paraOf(i int) int {
	k := sort.Search(len(ed.paras), func(k int) bool { return ed.paras[k].start > i }) - 1
	return max(k, 0)
}

// display returns where rune i of paragraph k is in its layout, which
// holds the composition.
func (ed *textEdit) display(k, i int) int {
	local := i - ed.paras[k].start
	if ed.composing != "" && k == ed.paraOf(ed.caret) && local > ed.caret-ed.paras[k].start {
		local += utf8.RuneCountInString(ed.composing)
	}
	return local
}

// caretXY returns where the caret before rune i is in the text: its x,
// the top of its line and the line's height.
func (ed *textEdit) caretXY(i int) (x, y, h float32) {
	k := ed.paraOf(i)
	pa := &ed.paras[k]
	local := ed.display(k, i)
	if ed.composing != "" && i == ed.caret {
		local += ed.composeAt
	}
	x, y, h = pa.l.Caret(local)
	if h == 0 {
		h = pa.h
	}
	return x, pa.y + y, h
}

// indexAt returns the rune closest to (x, y) in the text.
func (ed *textEdit) indexAt(x, y float32) int {
	if len(ed.paras) == 0 {
		return 0
	}
	k := sort.Search(len(ed.paras), func(k int) bool { return ed.paras[k].y > y }) - 1
	k = max(k, 0)
	pa := &ed.paras[k]
	local := pa.l.IndexAt(x, y-pa.y)
	if ed.composing != "" && k == ed.paraOf(ed.caret) {
		at := ed.caret - pa.start
		if n := utf8.RuneCountInString(ed.composing); local > at+n {
			local -= n
		} else if local > at {
			local = at
		}
	}
	return pa.start + max(0, min(local, pa.n))
}

// bounds returns the grapheme and word boundaries of paragraph k.
func (ed *textEdit) bounds(k int) *text.Boundaries {
	pa := &ed.paras[k]
	if pa.b == nil {
		pa.b = &text.Boundaries{}
		pa.b.Reset([]rune(pa.s))
	}
	return pa.b
}

func (ed *textEdit) prevGrapheme(i int) int {
	k := ed.paraOf(i)
	pa := &ed.paras[k]
	if i <= pa.start {
		return max(i-1, 0)
	}
	return pa.start + ed.bounds(k).PrevGrapheme(i-pa.start)
}

func (ed *textEdit) nextGrapheme(i int) int {
	k := ed.paraOf(i)
	pa := &ed.paras[k]
	if i >= pa.start+pa.n {
		return min(i+1, len(ed.runes))
	}
	return pa.start + ed.bounds(k).NextGrapheme(i-pa.start)
}

func (ed *textEdit) prevWord(i int) int {
	if ed.password {
		// A password is one word, as AppKit's secure fields treat it: its
		// words would tell what it holds.
		s, _ := ed.lineEdges(i)
		return s
	}
	k := ed.paraOf(i)
	if i <= ed.paras[k].start && k > 0 {
		k--
		i = ed.paras[k].start + ed.paras[k].n
	}
	pa := &ed.paras[k]
	return pa.start + ed.bounds(k).PrevWord(i-pa.start)
}

func (ed *textEdit) nextWord(i int) int {
	if ed.password {
		_, e := ed.lineEdges(i)
		return e
	}
	k := ed.paraOf(i)
	if i >= ed.paras[k].start+ed.paras[k].n && k < len(ed.paras)-1 {
		k++
		i = ed.paras[k].start
	}
	pa := &ed.paras[k]
	return pa.start + ed.bounds(k).NextWord(i-pa.start)
}

// lineEdges returns the start and end of the line the caret before rune
// i is on, as it wraps.
func (ed *textEdit) lineEdges(i int) (int, int) {
	k := ed.paraOf(i)
	pa := &ed.paras[k]
	if pa.l == nil || ed.composing != "" {
		return pa.start, pa.start + pa.n
	}
	line := &pa.l.Lines[pa.l.LineAt(i-pa.start)]
	end := line.End
	if end < pa.n && end > line.Start {
		// Before the space a wrapped line ends with, not after it, which
		// would put the caret on the next line.
		if r := []rune(pa.s)[end-1]; r == ' ' || r == '\t' {
			end--
		}
	}
	return pa.start + line.Start, pa.start + end
}

// unitAt returns what a press at rune i selects by unit: the place, the
// word around it, or its paragraph.
func (ed *textEdit) unitAt(i, unit int) (int, int) {
	if unit == 2 && ed.password {
		unit = 3 // a password is one word
	}
	switch unit {
	case 2:
		k := ed.paraOf(i)
		pa := &ed.paras[k]
		if pa.n == 0 {
			return i, i
		}
		a, b := ed.bounds(k).WordAt(min(i-pa.start, pa.n-1))
		return pa.start + a, pa.start + b
	case 3:
		pa := &ed.paras[ed.paraOf(i)]
		end := pa.start + pa.n
		if end < len(ed.runes) {
			end++ // its newline
		}
		return pa.start, end
	}
	return i, i
}

// accessEdit does what assistive technology asks of the text: select a
// range of runes, replace it all, or type at the selection.
func (ed *textEdit) accessEdit(ev platform.SurfaceEvent) {
	switch ev.Action {
	case platform.AccessSelectText:
		n := len(ed.runes)
		ed.anchor, ed.caret = max(0, min(ev.From, n)), max(0, min(ev.To, n))
		ed.composing = ""
		ed.moved()
	case platform.AccessSetValue:
		ed.anchor, ed.caret = 0, len(ed.runes)
		ed.insert(ev.Text, false, 0, 0)
	case platform.AccessInsertText:
		ed.insert(ev.Text, false, 0, 0)
	}
}

func (ed *textEdit) sel() (int, int) {
	return min(ed.caret, ed.anchor), max(ed.caret, ed.anchor)
}

// changed repaints the input, lays it out again when it is a text area,
// and tells the input method, once the frame is made.
func (ed *textEdit) changed() {
	ed.laid = false
	ed.reveal = true
	bits := dirtyPaint | dirtyAccess
	if ed.multi {
		bits |= dirtyLayout
	}
	ed.e.mark(ed.id, bits)
}

// moved repaints the input after the caret moved.
func (ed *textEdit) moved() {
	ed.reveal = true
	ed.hist.last = editOther
	ed.e.mark(ed.id, dirtyPaint|dirtyAccess)
}

// editKind is what an edit did, which the history joins runs of.
type editKind uint8

const (
	editOther editKind = iota
	editTyping
	editDeleting
)

// textHistory is the edits a text input can take back.
type textHistory struct {
	undo, redo []textSnapshot
	// last is the kind of the last edit, at the caret after it: typing
	// on from there joins it.
	last editKind
	at   int
}

type textSnapshot struct {
	text          string
	caret, anchor int
}

// maxUndo is how many edits a text input can take back.
const maxUndo = 200

// edit puts s in place of the runes from a to b, as an edit of kind k.
func (ed *textEdit) edit(a, b int, s string, k editKind) {
	if ed.readOnly {
		return
	}
	n := len(ed.runes)
	a, b = max(0, min(a, n)), max(0, min(b, n))
	if a > b {
		a, b = b, a
	}
	if a == b && s == "" {
		return
	}
	h := &ed.hist
	if k == editOther || k != h.last || ed.caret != h.at || ed.caret != ed.anchor {
		h.undo = append(h.undo, textSnapshot{ed.text, ed.caret, ed.anchor})
		if len(h.undo) > maxUndo {
			h.undo = h.undo[1:]
		}
	}
	h.redo = h.redo[:0]
	ab, bb := runeOffset(ed.text, a), runeOffset(ed.text, b)
	ed.write(ed.text[:ab]+s+ed.text[bb:], a+utf8.RuneCountInString(s))
	h.last, h.at = k, ed.caret
}

// replaceAll makes s the whole text, as an edit the user can undo, with
// the caret at its end: a suggestion chosen, a field cleared.
func (ed *textEdit) replaceAll(s string) {
	if ed.composing != "" {
		ed.composing = ""
		ed.changed()
	}
	if s == ed.text {
		ed.caret, ed.anchor = len(ed.runes), len(ed.runes)
		ed.moved()
		return
	}
	ed.edit(0, len(ed.runes), s, editOther)
}

// write makes s the text, with the caret at caret, and sets the value.
func (ed *textEdit) write(s string, caret int) {
	ed.goal = false
	ed.setText(s)
	ed.caret, ed.anchor = caret, caret
	ed.value.Set(s)
	ed.changed()
}

// takeBack undoes the last edit, or redoes the last undone.
func (ed *textEdit) takeBack(redo bool) {
	from, to := &ed.hist.undo, &ed.hist.redo
	if redo {
		from, to = to, from
	}
	if len(*from) == 0 || ed.readOnly {
		return
	}
	s := (*from)[len(*from)-1]
	*from = (*from)[:len(*from)-1]
	*to = append(*to, textSnapshot{ed.text, ed.caret, ed.anchor})
	ed.composing = ""
	ed.write(s.text, s.caret)
	ed.anchor = s.anchor
	ed.hist.last = editOther
}

// clean returns s as the input takes it: one line in a TextInput, and
// newlines as \n in a TextArea.
func (ed *textEdit) clean(s string) string {
	if strings.ContainsRune(s, '\r') {
		s = strings.ReplaceAll(strings.ReplaceAll(s, "\r\n", "\n"), "\r", "\n")
	}
	if !ed.multi && strings.ContainsRune(s, '\n') {
		s = strings.ReplaceAll(s, "\n", " ")
	}
	return s
}

// The textEditor methods: what input methods type and compose.

func (ed *textEdit) insert(s string, replace bool, from, to int) {
	ed.composing = ""
	replace = replace && !ed.password // it told the input method no text
	a, b := ed.sel()
	if replace {
		a, b = ed.imeBase+from, ed.imeBase+to
	}
	k := editOther
	if !replace && a == b && utf8.RuneCountInString(s) == 1 {
		k = editTyping
	}
	if s == "" && a == b {
		// A composition taken back: the text is as it was.
		ed.changed()
		return
	}
	ed.edit(a, b, ed.clean(s), k)
}

func (ed *textEdit) compose(s string, caret int, replace bool, from, to int) {
	if ed.readOnly {
		return
	}
	if replace && !ed.password {
		ed.edit(ed.imeBase+from, ed.imeBase+to, "", editOther)
	} else if a, b := ed.sel(); a != b {
		ed.edit(a, b, "", editOther)
	}
	ed.composing = ed.clean(s)
	ed.composeAt = max(0, min(caret, utf8.RuneCountInString(ed.composing)))
	ed.changed()
}

func (ed *textEdit) blur() {
	if ed.composing != "" {
		ed.composing = ""
		ed.changed()
	}
}

func (ed *textEdit) inputState() platform.TextInputState {
	r := ed.e.absRect(ed.id)
	l, t, _, _ := ed.e.style(ed.id).edges()
	ed.relayout()
	cx, cy, ch := ed.caretXY(ed.caret)
	k := ed.paraOf(ed.caret)
	pa := &ed.paras[k]
	ed.imeBase = pa.start
	a, b := ed.sel()
	st := platform.TextInputState{
		Active: true,
		Caret:  rectF(Rect{r.X + l + cx - ed.scrollX, r.Y + t + cy - ed.scrollY, 1, ch}),
		Text:   pa.s,
		Start:  max(0, min(a-pa.start, pa.n)),
		End:    max(0, min(b-pa.start, pa.n)),
		Traits: ed.textTraits(),
	}
	if ed.password {
		// Input methods read none of a password, as the system's secure
		// fields tell them nothing.
		st.Text, st.Start, st.End = "", 0, 0
	}
	return st
}

// describe tells assistive technology what the editor is beyond its
// role: a password, whose text it does not read, read only, or
// completed by suggestions.
func (ed *textEdit) describe(n *platform.AccessNode) {
	if ed.password {
		n.States |= platform.AccessPassword
		n.Value = ""
	}
	if ed.readOnly {
		n.States |= platform.AccessReadOnly
	}
	if ed.multi {
		n.States |= platform.AccessMultiline
	}
	if ed.search {
		n.States |= platform.AccessSearch
	}
	n.Placeholder = ed.placeholder
	n.AutoComplete = ed.complete
}

// key handles a key pressed while the input has the focus.
func (ed *textEdit) key(k KeyEvent) bool {
	if ed.keys != nil && ed.keys(k) {
		return true
	}
	mac := platform.MacKeys
	shift := k.Mods&Shift != 0
	mods := k.Mods &^ Shift
	word := Ctrl
	if mac {
		word = Alt
	}
	n := len(ed.runes)
	a, b := ed.sel()
	vertical := false
	move := func(to int) {
		ed.caret = max(0, min(to, n))
		if !shift {
			ed.anchor = ed.caret
		}
		ed.goal = ed.goal && vertical
		ed.moved()
	}
	ed.relayout()
	switch {
	case k.Key == KeyLeft && mods == 0:
		if a != b && !shift {
			move(a)
		} else {
			move(ed.prevGrapheme(ed.caret))
		}
	case k.Key == KeyRight && mods == 0:
		if a != b && !shift {
			move(b)
		} else {
			move(ed.nextGrapheme(ed.caret))
		}
	case k.Key == KeyLeft && mods == word:
		move(ed.prevWord(ed.caret))
	case k.Key == KeyRight && mods == word:
		move(ed.nextWord(ed.caret))
	case k.Key == KeyHome && mods == 0, mac && k.Key == KeyLeft && mods == Super:
		s, _ := ed.lineEdges(ed.caret)
		move(s)
	case k.Key == KeyEnd && mods == 0, mac && k.Key == KeyRight && mods == Super:
		_, e := ed.lineEdges(ed.caret)
		move(e)
	case k.Key == KeyHome && mods == Ctrl, mac && k.Key == KeyUp && mods == Super:
		move(0)
	case k.Key == KeyEnd && mods == Ctrl, mac && k.Key == KeyDown && mods == Super:
		move(n)
	case ed.multi && mods == 0 && (k.Key == KeyUp || k.Key == KeyDown || k.Key == KeyPageUp || k.Key == KeyPageDown):
		vertical = true
		move(ed.vertical(k.Key))
	case k.Key == KeyBackspace && (mods == 0 || mods == word || mac && mods == Super):
		if a == b {
			switch mods {
			case 0:
				// A mark after a letter goes alone, as an accent typed
				// apart, or a vowel of Thai; the rest a grapheme at a time.
				if a > 0 && text.IsCombiningMark(ed.runes[a-1]) {
					a--
				} else {
					a = ed.prevGrapheme(a)
				}
			case word:
				a = ed.prevWord(a)
			default:
				a, _ = ed.lineEdges(a)
				if a == b {
					a = max(a-1, 0)
				}
			}
		}
		ed.edit(a, b, "", editDeleting)
	case k.Key == KeyDelete && (mods == 0 || mods == word):
		if a == b {
			if mods == 0 {
				b = ed.nextGrapheme(b)
			} else {
				b = ed.nextWord(b)
			}
		}
		ed.edit(a, b, "", editDeleting)
	case k.Key == KeyA && k.Mods == Cmd:
		ed.anchor, ed.caret = 0, n
		ed.moved()
	case (k.Key == KeyC || k.Key == KeyX) && k.Mods == Cmd:
		if a != b && !ed.password {
			if cb := ed.e.host.clipboard(); cb != nil {
				cb.WriteText(string(ed.runes[a:b]))
			}
			if k.Key == KeyX {
				ed.edit(a, b, "", editOther)
			}
		}
	case k.Key == KeyV && k.Mods == Cmd:
		if cb := ed.e.host.clipboard(); cb != nil {
			if s := cb.ReadText(); s != "" {
				ed.edit(a, b, ed.clean(s), editOther)
			}
		}
	case k.Key == KeyZ && mods == Cmd:
		ed.takeBack(shift)
	case !mac && k.Key == KeyY && k.Mods == Ctrl:
		ed.takeBack(true)
	case k.Key == KeyEnter && (mods == 0 && !ed.multi || mods == Cmd && ed.multi):
		if ed.submit == nil {
			return false
		}
		ed.submit()
	case k.Key == KeyEnter && mods == 0 && ed.multi:
		ed.edit(a, b, "\n", editOther)
	default:
		return false
	}
	return true
}

// vertical returns where Up, Down, Page Up or Page Down move the caret
// to, keeping its x.
func (ed *textEdit) vertical(key Key) int {
	x, y, h := ed.caretXY(ed.caret)
	if !ed.goal {
		ed.goalX, ed.goal = x, true
	}
	page := max(ed.viewH-h, h)
	var to float32
	switch key {
	case KeyUp:
		to = y - 1
	case KeyDown:
		to = y + h + 1
	case KeyPageUp:
		to = y - page
	default:
		to = y + h + page
	}
	if to < 0 {
		return 0
	}
	if to >= ed.height {
		return len(ed.runes)
	}
	return ed.indexAt(ed.goalX, to)
}

// pointer places the caret, and selects, as the pointer presses and drags
// on the input: a double press selects words, a triple press paragraphs.
func (ed *textEdit) pointer(ev PointerEvent) {
	if ev.Kind != PointerPress && ev.Kind != PointerMove {
		return
	}
	l, t, _, _ := ed.e.style(ed.id).edges()
	ed.relayout()
	x, y := ev.X-l+ed.scrollX, ev.Y-t+ed.scrollY
	if !ed.multi {
		y = 1
	}
	if ed.composing != "" {
		ed.insert(ed.composing, false, 0, 0)
		ed.relayout()
	}
	i := ed.indexAt(x, y)
	ed.goal = false
	if ev.Kind == PointerPress {
		ed.unit = max(1, min(ev.Clicks, 3))
		if ev.Mods&Shift != 0 && ed.unit == 1 {
			ed.caret = i
			ed.from, ed.to = ed.anchor, ed.anchor
		} else {
			ed.from, ed.to = ed.unitAt(i, ed.unit)
			ed.anchor, ed.caret = ed.from, ed.to
		}
		ed.moved()
		return
	}
	a, b := ed.unitAt(i, ed.unit)
	if a < ed.from {
		ed.anchor, ed.caret = ed.to, a
	} else {
		ed.anchor, ed.caret = ed.from, max(b, ed.to)
	}
	ed.moved()
}

// scrollBy scrolls a text area's text.
func (ed *textEdit) scrollBy(dx, dy float32) bool {
	if !ed.multi {
		return false
	}
	y := max(0, min(ed.scrollY+dy, ed.height-ed.viewH))
	if y == ed.scrollY {
		return false
	}
	ed.scrollY = y
	ed.e.mark(ed.id, dirtyPaint)
	return true
}

// draw paints the text, the selection, the composition and the caret.
func (ed *textEdit) draw(p *Painter, r Rect) {
	e := ed.e
	st := e.style(ed.id)
	l, t, rr, b := st.edges()
	x0, y0 := r.X+l, r.Y+t
	w, h := max(r.W-l-rr, 0), max(r.H-t-b, 0)
	ed.viewW, ed.viewH = w, h
	ed.layout(caretRoom(w))
	focused := e.focused == ed.id
	cx, cy, ch := ed.caretXY(ed.caret)
	if ed.multi {
		if ed.reveal {
			if cy < ed.scrollY {
				ed.scrollY = cy
			} else if cy+ch > ed.scrollY+h {
				ed.scrollY = cy + ch - h
			}
		}
		ed.scrollY = max(0, min(ed.scrollY, ed.height-h))
	} else {
		// The caret stays in view, and the text fills the input as it can.
		tw := float32(0)
		if len(ed.paras) > 0 {
			tw = ed.paras[0].l.Width + 1
		}
		ed.scrollX = max(0, min(ed.scrollX, tw-w))
		if cx-ed.scrollX > w-1 {
			ed.scrollX = cx - w + 1
		} else if cx < ed.scrollX {
			ed.scrollX = cx
		}
	}
	ed.reveal = false
	bw := st.BorderWidth
	color := e.textStyleOf(ed.id).color
	p.Clip(Rect{r.X + bw, r.Y + bw, max(r.W-2*bw, 0), max(r.H-2*bw, 0)}, max(st.Radius-bw, 0), func() {
		ox, oy := x0-ed.scrollX, y0-ed.scrollY
		if ed.text == "" && ed.composing == "" && ed.placeholder != "" {
			pl := e.text.Layout(ed.params(ed.placeholder))
			p.Text(pl, ox, oy, style.Palette.TextMuted)
		}
		a, b := ed.sel()
		first := sort.Search(len(ed.paras), func(k int) bool { return ed.paras[k].y+ed.paras[k].h > ed.scrollY })
		for k := first; k < len(ed.paras); k++ {
			pa := &ed.paras[k]
			if pa.y > ed.scrollY+h {
				break
			}
			py := oy + pa.y
			if focused && a != b && b >= pa.start && a <= pa.start+pa.n {
				la, lb := max(a-pa.start, 0), min(b-pa.start, pa.n)
				for _, s := range pa.l.SelectionOn(la, lb, b > pa.start+pa.n) {
					p.Fill(Rect{ox + s.X, py + s.Y, s.W, s.H}, style.Palette.Selection, 0)
				}
			}
			p.Text(pa.l, ox, py, color)
			if ed.composing != "" && k == ed.paraOf(ed.caret) {
				at := ed.caret - pa.start
				for _, s := range pa.l.Selection(at, at+utf8.RuneCountInString(ed.composing)) {
					p.Fill(Rect{ox + s.X, py + s.Y + s.H - 1.5, s.W, 1}, color, 0)
				}
			}
		}
		if focused && !ed.readOnly && (a == b || ed.composing != "") {
			p.Fill(Rect{ox + cx, oy + cy, 1, max(ch, 1)}, style.Palette.Text, 0)
		}
	})
	if ed.multi && ed.height > h+0.5 && h > 0 {
		const sw, inset = 6, 2
		th := max(h*h/ed.height, 24)
		ty := r.Y + t + (h-th)*ed.scrollY/(ed.height-h)
		p.Fill(Rect{r.X + r.W - sw - inset, ty, sw, th}, p.Theme().Scrollbar, sw/2)
	}
}
