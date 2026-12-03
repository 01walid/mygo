package ui

import "github.com/egoist/mygo/internal/scene"

// Style.Blur, painted by the motion engine: the element renders with its
// children into a layer (as Element.Effect's do), drawn blurred.

// blurEffect draws an element's layer blurred by sigma DIPs.
type blurEffect struct{ sigma float32 }

func (b *blurEffect) EffectMargin() Point { return Point{3 * b.sigma, 3 * b.sigma} }

func (b *blurEffect) PaintEffect(p *Painter, box Rect, content *Bitmap, inset Point) {
	s := p.scale
	w, h := float32(content.w), float32(content.h)
	r := Rect{box.X - inset.X/s, box.Y - inset.Y/s, w / s, h / s}
	rect := p.snap(r)
	rect.W, rect.H = w, h
	p.add(scene.Op{Kind: scene.OpImage, Rect: rect, Image: content.img, Src: scene.Rect{W: w, H: h}, Blur: b.sigma * s})
}

// paintBlur paints id at (x, y) blurred, and reports whether it did: one
// too large for a layer paints as it is.
func (p *Painter) paintBlur(id nodeID, x, y float32) bool {
	e := p.e
	m := e.motionOf(id)
	st, _ := m.blur.(*effectState)
	if st == nil {
		st = &effectState{fx: &blurEffect{}}
		m.blur = st
	}
	st.fx.(*blurEffect).sigma = e.paintStyle(id).Blur
	if !p.paintEffectLayer(id, st, x, y) {
		return false
	}
	if e.n(id).flags&flagMoving != 0 {
		// It renders again in each frame its tracks move.
		st.drawn = false
	}
	return true
}
