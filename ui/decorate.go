package ui

import (
	"math"

	"github.com/egoist/mygo/internal/text"
	"github.com/egoist/mygo/style"
)

// decorate draws the underline and the strikethrough of runes from to to
// of l, laid out at (x, y), in c: lines a little below the baseline and
// across the middle of lowercase letters, as thick as the font's size
// asks, on whole device pixels.
func (p *Painter) decorate(l *text.Layout, x, y float32, from, to int, c style.Color, under, strike bool) {
	if l == nil || !under && !strike || from >= to {
		return
	}
	size := l.Params.Style.FontSize()
	s := p.scale
	thick := float32(math.Max(1, math.Round(float64(size/14*s)))) / s
	for li := range l.Lines {
		line := &l.Lines[li]
		a, b := max(from, line.Start), min(to, line.End)
		if a >= b {
			continue
		}
		base := y + line.Baseline
		for _, r := range l.Selection(a, b) {
			if r.Y+r.H <= line.Y || r.Y >= line.Y+line.Height {
				continue
			}
			if under {
				uy := float32(math.Round(float64((base+max(1, size*0.09))*s))) / s
				p.Fill(Rect{x + r.X, uy, r.W, thick}, c, 0)
			}
			if strike {
				sy := float32(math.Round(float64((base-size*0.28)*s))) / s
				p.Fill(Rect{x + r.X, sy - thick/2, r.W, thick}, c, 0)
			}
		}
	}
}
