package main

import (
	"time"

	"github.com/egoist/mygo/ui"
)

// A timeline plays several tweens along one playhead, so that motion that
// belongs together is written, controlled and tested together. The 1.0
// ui has no timeline yet (its Transitions animate a style toward a
// target, below the view): this one keeps its playhead in a signal, which
// the styles of what it moves read.
type timeline struct {
	segs      []segment
	labels    map[string]time.Duration
	prevStart time.Duration
	prevEnd   time.Duration
	// at is the playhead, from 0 to duration.
	at *ui.Signal[time.Duration]
}

// A tween is a value going from From to To along Ease (EaseOut when nil)
// over Duration.
type tween struct {
	From, To float32
	Duration time.Duration
	Ease     ui.Easing
}

type segment struct {
	start time.Duration
	tw    tween
}

// placement places a tween on its timeline: after the one before it when
// nil.
type placement func(tl *timeline) time.Duration

// atTime places a tween at a time of the timeline.
func atTime(t time.Duration) placement { return func(*timeline) time.Duration { return t } }

// withPrevious starts a tween with the one before it, offset by d.
func withPrevious(d time.Duration) placement {
	return func(tl *timeline) time.Duration { return tl.prevStart + d }
}

// atLabel places a tween at a label, offset by d.
func atLabel(name string, d time.Duration) placement {
	return func(tl *timeline) time.Duration { return tl.labels[name] + d }
}

func newTimeline() *timeline {
	return &timeline{labels: map[string]time.Duration{}, at: ui.NewSignal(time.Duration(0))}
}

// tween adds tw where at places it and returns the value it shows at the
// playhead, which a binding reading it follows.
func (tl *timeline) tween(tw tween, at ...placement) func() float32 {
	start := tl.prevEnd
	if len(at) > 0 {
		start = at[0](tl)
	}
	tl.segs = append(tl.segs, segment{start, tw})
	tl.prevStart, tl.prevEnd = start, start+tw.Duration
	return func() float32 {
		t := tl.at.Get() - start
		switch {
		case t <= 0:
			return tw.From
		case t >= tw.Duration:
			return tw.To
		}
		ease := tw.Ease
		if ease == nil {
			ease = ui.EaseOut
		}
		k := ease(float32(t) / float32(tw.Duration))
		return tw.From + (tw.To-tw.From)*k
	}
}

// label names the end of the last tween.
func (tl *timeline) label(name string) { tl.labels[name] = tl.prevEnd }

// duration is when the last tween ends.
func (tl *timeline) duration() time.Duration {
	var d time.Duration
	for _, s := range tl.segs {
		d = max(d, s.start+s.tw.Duration)
	}
	return d
}

// player moves a timeline's playhead with the window's clock while it
// plays, forward or in reverse, and holds it while paused.
type player struct {
	tl      *timeline
	paused  *ui.Signal[bool]
	reverse *ui.Signal[bool]
	c       *ui.Context
	last    time.Time
	cancel  func()
}

// frame is how often the playhead moves while it plays.
const frame = time.Second / 60

func (p *player) playing() bool {
	at, d := p.tl.at.Peek(), p.tl.duration()
	return !p.paused.Peek() && (p.reverse.Peek() && at > 0 || !p.reverse.Peek() && at < d)
}

// start moves the playhead from now on, if it plays.
func (p *player) start() {
	if p.cancel != nil {
		p.cancel()
		p.cancel = nil
	}
	if !p.playing() {
		return
	}
	p.last = p.c.Now()
	p.cancel = p.c.After(frame, p.step)
}

func (p *player) step() {
	p.cancel = nil
	now := p.c.Now()
	dt := now.Sub(p.last)
	p.last = now
	at := p.tl.at.Peek()
	if p.reverse.Peek() {
		at -= dt
	} else {
		at += dt
	}
	p.tl.at.Set(max(0, min(at, p.tl.duration())))
	if p.playing() {
		p.cancel = p.c.After(frame, p.step)
	}
}

// seek puts the playhead at t, from where it goes on.
func (p *player) seek(t time.Duration) {
	p.tl.at.Set(max(0, min(t, p.tl.duration())))
	p.start()
}
