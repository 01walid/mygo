package ui

import (
	"strconv"

	"github.com/egoist/mygo/internal/platform"
	"github.com/egoist/mygo/style"
)

// SplitLimits bounds the sizes of a Split's panes, in DIPs, whichever the
// split's unit: the width of each pane in Split and SplitPercent, its
// height in SplitVertical and SplitVerticalPercent. A zero field sets no
// limit, and a minimum under the 40 DIPs every pane keeps changes nothing.
type SplitLimits struct {
	// FirstMin and FirstMax bound the first pane, on the left or on top.
	FirstMin, FirstMax float32
	// SecondMin and SecondMax bound the second pane.
	SecondMin, SecondMax float32
}

// swapped returns l with its panes' limits swapped.
func (l SplitLimits) swapped() SplitLimits {
	return SplitLimits{FirstMin: l.SecondMin, FirstMax: l.SecondMax, SecondMin: l.FirstMin, SecondMax: l.FirstMax}
}

// fit clamps v, the size of the pane the split's size measures, to leave
// minPane on either side of the divider, gap long, in total, the room
// (0 for limits that don't depend on it), and to keep both panes within
// l, that pane's first: a minimum wins over a maximum and over the room.
func (l SplitLimits) fit(v, total, gap, minPane float32) float32 {
	firstMin, secondMin := max(l.FirstMin, minPane), max(l.SecondMin, minPane)
	if l.FirstMax > 0 {
		v = min(v, max(l.FirstMax, firstMin))
	}
	if total > 0 {
		room := total - gap
		if l.SecondMax > 0 {
			// It takes the room the other can't, up to its own maximum.
			at := room - max(l.SecondMax, secondMin)
			if l.FirstMax > 0 {
				at = min(at, max(l.FirstMax, firstMin))
			}
			v = max(v, at)
		}
		v = min(v, room-secondMin)
	}
	return max(v, firstMin)
}

// SplitElement is a Split: its methods set how it shares the room.
type SplitElement struct {
	Element
	s *splitState
}

// splitState is a split's: its panes, divider and handle, the size, and
// what its methods set.
type splitState struct {
	e                     *engine
	box, a, div, b, grip  nodeID
	size                  *Signal[float32]
	vertical, percent     bool
	second                bool
	gap                   float32
	gapSet                bool
	lim                   SplitLimits
	reset                 float32
	resetSet              bool
	dragFrom, dragPointer float32
	dragging              bool
	hovered               *Signal[bool]
	// room is the room the panes shared as the divider last painted, for
	// which assistive technology last read its range.
	room float32
}

// The room every pane keeps, the handle's thickness, and how far an
// arrow moves the divider.
const (
	splitMinPane = 40
	splitGrip    = 6
	splitStep    = 10
)

// Split lays out first and second side by side, with a divider between
// them that the user drags to resize them, or moves with the arrows once
// it has the keyboard focus: size is the width of first, which the
// divider keeps 40 DIPs from either edge. With less room than that, first
// gives way, keeping size for when there is room again. Reset makes a
// double click on the divider put first back at a size the app chooses,
// and Second makes size the width of second instead, as a panel at the
// end of a window takes. Gap spaces the panes apart without drawing the
// divider's line, and Limits gives either pane a minimum and a maximum
// size. Dragging the divider lays out the two panes, and what in them
// follows their size.
//
//	ui.Split(app.sidebarWidth, app.files, app.editor).Style(ui.Style{Width: s.Fill, Height: s.Fill})
func Split(size *Signal[float32], first, second func()) *SplitElement {
	return split(cur(), size, first, second, false, false)
}

// SplitVertical is Split with first above second, size its height.
func SplitVertical(size *Signal[float32], first, second func()) *SplitElement {
	return split(cur(), size, first, second, true, false)
}

// SplitPercent is Split with size the percentage of the room first takes,
// from 0 to 100, so that both panes grow and shrink with the room, in
// proportion.
func SplitPercent(size *Signal[float32], first, second func()) *SplitElement {
	return split(cur(), size, first, second, false, true)
}

// SplitVerticalPercent is SplitPercent with first above second.
func SplitVerticalPercent(size *Signal[float32], first, second func()) *SplitElement {
	return split(cur(), size, first, second, true, true)
}

// Reset makes a double click on the divider put the pane the size
// measures at v, in the split's own unit: DIPs, or a percentage for
// SplitPercent and SplitVerticalPercent.
func (sp *SplitElement) Reset(v float32) *SplitElement {
	sp.s.reset, sp.s.resetSet = v, true
	return sp
}

// Second makes the size the size of the second pane rather than the
// first's, as a chat's list of members or an inspector at the end of a
// window: the first pane then takes the rest of the room.
func (sp *SplitElement) Second() *SplitElement {
	sp.s.second = true
	sp.s.layout()
	return sp
}

// Gap spaces the two panes apart by v DIPs without drawing the 1 DIP line
// between them, as two cards side by side: Gap(0) puts them flush with no
// line, and a positive v leaves that room between them, where the handle
// the pointer drags sits.
func (sp *SplitElement) Gap(v float32) *SplitElement {
	sp.s.gap, sp.s.gapSet = max(v, 0), true
	sp.s.layout()
	return sp
}

// Limits gives the panes a minimum and a maximum size, in DIPs: the
// divider stops where a pane would leave its limits, as it stops 40 DIPs
// from either edge, both as the user drags it and as the arrows move it,
// and the panes keep within them as the room changes.
func (sp *SplitElement) Limits(l SplitLimits) *SplitElement {
	l.FirstMin, l.FirstMax = max(l.FirstMin, 0), max(l.FirstMax, 0)
	l.SecondMin, l.SecondMax = max(l.SecondMin, 0), max(l.SecondMax, 0)
	sp.s.lim = l
	sp.s.layout()
	return sp
}

func split(c *Context, size *Signal[float32], first, second func(), vertical, percent bool) *SplitElement {
	e := c.e
	dir := style.Horizontal
	if vertical {
		dir = style.Vertical
	}
	s := &splitState{e: e, size: size, vertical: vertical, percent: percent, gap: 1, hovered: NewSignal(false)}
	el := c.add(kindBox).baseStyle(Style{Direction: dir, Align: style.Stretch, MinWidth: style.Px(0), MinHeight: style.Px(0)})
	s.box = el.id
	el.Children(func() {
		s.a = c.add(kindBox).baseStyle(Style{Overflow: style.Clip}).Children(first).id
		div := c.add(kindBox).Focusable().Role(RoleSplitter).Label("Divider")
		s.div = div.id
		s.b = c.add(kindBox).baseStyle(Style{Overflow: style.Clip}).Children(second).id
		cursor := style.CursorResizeEW
		if vertical {
			cursor = style.CursorResizeNS
		}
		grip := c.add(kindBox).baseStyle(Style{Position: style.Absolute, Cursor: cursor})
		s.grip = grip.id
		grip.OnHover(func(in bool) { s.hovered.Set(in) })
		grip.OnPointer(s.pointer)
		div.OnKey(s.key)
		div.Access(s.access)
		div.Draw(func(p *Painter, r Rect) {
			if room := s.total(); room != s.room {
				// The range assistive technology reads is the room's, and
				// a pane by percentage keeps its least in it.
				s.room = room
				e.mark(s.div, dirtyAccess)
				if percent {
					s.layout()
				}
			}
			if !s.gapSet || s.gap > 0 && s.lineShown() {
				c := style.Palette.Border
				if s.dragging || s.hovered.Peek() {
					c = style.Palette.Accent
				}
				if !s.gapSet {
					p.Fill(r, c, 0)
				} else {
					// The line along the middle of the gap, while held.
					line := Rect{r.X + (r.W-1)/2, r.Y, 1, r.H}
					if vertical {
						line = Rect{r.X, r.Y + (r.H-1)/2, r.W, 1}
					}
					p.Fill(line, c, 0)
				}
			}
			// The handle follows the divider where the layout put it.
			s.placeGrip(r)
		})
		Effect(func() { s.hovered.Get(); div.Repaint() })
	})
	Effect(func() {
		size.Get()
		s.layout()
	})
	return &SplitElement{Element: el, s: s}
}

// access tells assistive technology where the divider is from the start,
// so that increasing it moves it toward the end, within the room the
// panes share as last laid out.
func (s *splitState) access(n *platform.AccessNode) {
	l, total, gap := s.limits(), s.total(), s.gap
	at, lo, hi := s.shown(), l.fit(0, total, gap, splitMinPane), l.fit(total, total, gap, splitMinPane)
	if s.second {
		room := total - gap
		at, lo, hi = room-at, room-hi, room-lo
	}
	n.Min, n.Max, n.Now = float64(lo), float64(hi), float64(at)
	n.Value = strconv.FormatFloat(float64(at), 'f', 0, 64)
}

// lineShown reports whether the divider of a split with a gap shows its
// line: while the pointer holds or rests on it.
func (s *splitState) lineShown() bool { return s.dragging || s.hovered.Peek() }

// limits returns the split's limits with the pane its size measures
// first.
func (s *splitState) limits() SplitLimits {
	if s.second {
		return s.lim.swapped()
	}
	return s.lim
}

// total returns the room the panes share, as last laid out.
func (s *splitState) total() float32 {
	n := s.e.n(s.box)
	l, t, r, b := s.e.style(s.box).edges()
	if s.vertical {
		return n.h - t - b
	}
	return n.w - l - r
}

// along returns a style sizing a pane along the split.
func (s *splitState) along(size, lo, hi style.Length) Style {
	if s.vertical {
		return Style{Height: size, MinHeight: lo, MaxHeight: hi}
	}
	return Style{Width: size, MinWidth: lo, MaxWidth: hi}
}

// px returns a length of v DIPs, 0 for none when v is 0 and zero is
// false.
func px(v float32) style.Length {
	if v <= 0 {
		return 0
	}
	return style.Px(v)
}

// layout sizes the panes from the size: the pane it measures at that size
// or share, the other with the rest, both within their limits, so that
// the layout shares the room as the divider is dragged and as the room
// changes.
func (s *splitState) layout() {
	e := s.e
	sized, rest := s.a, s.b
	if s.second {
		sized, rest = s.b, s.a
	}
	l := s.limits()
	firstMin, secondMin := max(l.FirstMin, splitMinPane), max(l.SecondMin, splitMinPane)
	v := s.size.Peek()
	var a, b Style
	switch {
	case s.percent:
		// The panes grow in proportion, from nothing: a minimum would be
		// where they grow from. Where the share would leave a pane less
		// than it keeps in the room as last laid out, the panes share it
		// as the divider shows (the divider's painting lays them out
		// again as the room changes).
		share := min(max(v, 0), 100) / 100
		if total := s.total(); total > s.gap && e.n(s.div).laid {
			if at := s.shown(); at != share*(total-s.gap) {
				share = at / (total - s.gap)
			}
		}
		a = s.along(style.Px(0), 0, px(l.FirstMax))
		a.Grow = max(share, 1e-6)
		b = s.along(style.Px(0), 0, px(l.SecondMax))
		b.Grow = max(1-share, 1e-6)
	case l.SecondMax > 0 && l.FirstMax == 0:
		// The other pane keeps to its maximum, this one taking the rest.
		a = s.along(style.Px(max(v, firstMin)), style.Px(firstMin), 0)
		a.Grow, a.NoShrink = 1, true
		b = s.along(style.Px(l.SecondMax), style.Px(secondMin), style.Px(max(l.SecondMax, secondMin)))
	default:
		// At its size, giving way to the other's minimum down to its own.
		if l.FirstMax > 0 {
			v = min(v, max(l.FirstMax, firstMin))
		}
		a = s.along(style.Px(max(v, firstMin)), style.Px(firstMin), px(l.FirstMax))
		b = s.along(style.Px(secondMin), style.Px(secondMin), px(l.SecondMax))
		b.Grow, b.NoShrink = 1, true
	}
	e.setStyle(sized, e.styles.intern(Style{Overflow: style.Clip}.With(a)))
	e.setStyle(rest, e.styles.intern(Style{Overflow: style.Clip}.With(b)))
	gap := s.gap
	d := s.along(style.Px(gap), 0, 0)
	d.NoShrink = true
	if gap == 0 {
		d = s.along(style.Px(0), 0, 0)
	}
	e.setStyle(s.div, e.styles.intern(d))
	e.mark(s.div, dirtyAccess)
	// The handle goes where the divider will be, in the room as last laid
	// out; the divider's painting corrects it when the room changed.
	if total := s.total(); total > 0 && e.n(s.div).laid {
		pos := s.shown()
		if s.second {
			pos = total - gap - pos
		}
		if !s.vertical && e.rtlAt(s.box) {
			// Right to left, the first pane is on the right.
			pos = total - gap - pos
		}
		s.placeGripAt(pos)
	}
}

// shown returns the size of the pane the size measures, in DIPs, as the
// room shows it.
func (s *splitState) shown() float32 {
	total := s.total()
	v := s.size.Peek()
	if s.percent {
		if total <= s.gap {
			return 0
		}
		v = min(max(v, 0), 100) / 100 * (total - s.gap)
	}
	if total <= 0 {
		return v
	}
	return s.limits().fit(v, total, s.gap, splitMinPane)
}

// set sets the size of the pane the size measures to v DIPs, within the
// room and the limits.
func (s *splitState) set(v float32) {
	total := s.total()
	v = s.limits().fit(v, total, s.gap, splitMinPane)
	if s.percent {
		if total <= s.gap {
			return
		}
		v = v * 100 / (total - s.gap)
	}
	s.size.Set(v)
}

// toward returns 1 when moving the divider toward the end grows the pane
// the size measures, -1 when it shrinks it.
func (s *splitState) toward() float32 {
	if s.second {
		return -1
	}
	return 1
}

// key moves the divider with the arrows that point along the split.
func (s *splitState) key(k KeyEvent) bool {
	if k.Mods != 0 {
		return false
	}
	back, forth := KeyLeft, KeyRight
	key := k.Key
	if s.vertical {
		back, forth = KeyUp, KeyDown
	} else {
		// Right to left, the first pane is on the right: Left widens it.
		key = s.e.lineKey(s.div, key)
	}
	switch key {
	case back:
		s.set(s.shown() - s.toward()*splitStep)
	case forth:
		s.set(s.shown() + s.toward()*splitStep)
	default:
		return false
	}
	return true
}

// pointer drags the divider, and puts the pane back at Reset's size on a
// double click.
func (s *splitState) pointer(ev PointerEvent) {
	e := s.e
	along := ev.Window.X
	if s.vertical {
		along = ev.Window.Y
	}
	if ev.Button != 0 && (ev.Kind == PointerPress || ev.Kind == PointerMove) {
		return
	}
	switch ev.Kind {
	case PointerPress:
		e.setFocus(s.div, false)
		if ev.Clicks == 2 && s.resetSet {
			v := s.reset
			if s.percent {
				v = min(max(v, 0), 100)
			} else {
				v = s.limits().fit(v, 0, s.gap, splitMinPane)
			}
			s.size.Set(v)
			return
		}
		s.dragFrom, s.dragPointer, s.dragging = s.shown(), along, true
		e.mark(s.div, dirtyPaint)
	case PointerMove:
		if s.dragging {
			d := along - s.dragPointer
			if !s.vertical && e.rtlAt(s.box) {
				// Right to left, the first pane is on the right.
				d = -d
			}
			s.set(s.dragFrom + d*s.toward())
		}
	case PointerRelease, PointerCancel:
		s.dragging = false
		e.mark(s.div, dirtyPaint)
	}
}

// placeGrip puts the handle over the divider, whose box in the window
// is r.
func (s *splitState) placeGrip(r Rect) {
	e := s.e
	box := e.absRect(s.box)
	l, t, _, _ := e.style(s.box).edges()
	if s.vertical {
		s.placeGripAt(r.Y - box.Y - t)
	} else {
		s.placeGripAt(r.X - box.X - l)
	}
}

// placeGripAt puts the handle over the divider at pos along the split's
// content box, a few DIPs over either pane.
func (s *splitState) placeGripAt(pos float32) {
	e := s.e
	l, t, r, b := e.style(s.box).edges()
	n := e.n(s.box)
	grip := max(float32(splitGrip), s.gap)
	var st Style
	if s.vertical {
		st = Style{Left: style.Px(l), Width: style.Px(n.w - l - r), Top: style.Px(t + pos + (s.gap-grip)/2), Height: style.Px(grip), Cursor: style.CursorResizeNS}
	} else {
		st = Style{Top: style.Px(t), Height: style.Px(n.h - t - b), Left: style.Px(l + pos + (s.gap-grip)/2), Width: style.Px(grip), Cursor: style.CursorResizeEW}
	}
	st.Position = style.Absolute
	e.setStyle(s.grip, e.styles.intern(st))
}
