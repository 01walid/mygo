package ui

import (
	"strconv"
	"strings"

	"github.com/egoist/mygo/internal/text"
	"github.com/egoist/mygo/style"
)

// ContentTransition animates what a text shows as it changes: the old
// text fades out as the new one fades in, or, with Numeric, the
// characters that change roll, those that stay staying, as a counter's
// digits do: up as the number grows, down as it shrinks. Its Animation is
// Smooth's spring when zero. Like a Transition, it runs in frames that
// only paint; while the desktop asks for less motion, the texts only
// fade.
//
//	ui.Textf(c, "%d", count).ContentTransition(ui.ContentTransition{Numeric: true})
type ContentTransition struct {
	Numeric   bool
	Animation Animation
}

// contentMotion is a text's ContentTransition, and the text it goes from.
type contentMotion struct {
	t ContentTransition
	// old is the layout of the text going, and oldText its text; changed
	// tells, by rune, the characters of the old text and of the new that
	// roll; down rolls them down.
	old              *text.Layout
	oldText, newText string
	changedOld       []bool
	changedNew       []bool
	down             bool
	numeric          bool
}

// ContentTransition animates the text of a Text element as it changes.
func (el Element) ContentTransition(t ContentTransition) Element {
	if id := el.node(); id != 0 && el.c.e.n(id).kind == kindText {
		e := el.c.e
		e.x(id).content = &contentMotion{t: t}
		if e.motion == nil {
			e.motion = motionCode{}
		}
	}
	return el
}

// changeContent starts the ContentTransition of id, whose text goes from
// what it showed to s.
func (e *engine) changeContent(id nodeID, cm *contentMotion, s string) {
	n := e.n(id)
	old := e.tcache[id].l
	if !n.laid || old == nil || n.flags&flagExiting != 0 {
		return
	}
	cm.old, cm.oldText, cm.newText = old, e.texts[id], s
	cm.numeric = cm.t.Numeric && !e.reduceMotion
	if cm.numeric {
		cm.changedOld, cm.changedNew = rollDiff(cm.oldText, s)
		a, errA := strconv.ParseFloat(numberOf(cm.oldText), 64)
		b, errB := strconv.ParseFloat(numberOf(s), 64)
		cm.down = errA == nil && errB == nil && b < a
	}
	m := e.motionOf(id)
	now := e.clock()
	t := &track{}
	t.jump([]float64{0}, now)
	t.to([]float64{1}, cm.t.Animation, now)
	m.tracks[propContent] = t
	e.startMoving(id, m)
}

// numberOf returns the number a text shows: its digits, sign and point.
func numberOf(s string) string {
	return strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' || r == '.' || r == '-' {
			return r
		}
		return -1
	}, s)
}

// rollDiff returns which runes of a and of b differ, the texts lined up
// at their ends, as numbers line up.
func rollDiff(a, b string) ([]bool, []bool) {
	ra, rb := []rune(a), []rune(b)
	ca, cb := make([]bool, len(ra)), make([]bool, len(rb))
	for k := 0; k < max(len(ra), len(rb)); k++ {
		i, j := len(ra)-1-k, len(rb)-1-k
		same := i >= 0 && j >= 0 && ra[i] == rb[j]
		if i >= 0 {
			ca[i] = !same
		}
		if j >= 0 {
			cb[j] = !same
		}
	}
	return ca, cb
}

// paintContent paints a text whose content transition moves, v of the way
// from its old text, in l, to its new one, at (x, y) in box.
func (p *Painter) paintContent(cm *contentMotion, v float32, l *text.Layout, x, y float32, box Rect, c style.Color) {
	saved := p.opacity
	defer func() { p.opacity = saved }()
	if !cm.numeric {
		p.opacity = saved * (1 - v)
		p.Text(cm.old, x, y, c)
		p.opacity = saved * v
		p.Text(l, x, y, c)
		return
	}
	h := box.H
	if len(l.Lines) > 0 {
		h = l.Lines[0].Height
	}
	dir := float32(-1)
	if cm.down {
		dir = 1
	}
	pick := func(changed []bool, roll bool, alpha float32) func(int) (style.Color, bool) {
		return func(cluster int) (style.Color, bool) {
			ch := cluster >= 0 && cluster < len(changed) && changed[cluster]
			if ch != roll {
				return style.Transparent, true
			}
			return c.Alpha(alpha), true
		}
	}
	p.Clip(box, 0, func() {
		// The characters that stay, then those going and those coming.
		p.glyphs(l, x, y, c, pick(cm.changedNew, false, 1))
		p.glyphs(cm.old, x, y+dir*v*h, c, pick(cm.changedOld, true, 1-v))
		p.glyphs(l, x, y-dir*(1-v)*h, c, pick(cm.changedNew, true, v))
	})
}
