package ui

import (
	"math"

	"github.com/egoist/mygo/internal/scene"
	"github.com/egoist/mygo/style"
)

// poseMatrix returns the pose p of an element whose box is r, moved by
// (dx, dy) more, as a map of window DIPs, and whether it moves anything.
func poseMatrix(p *style.Pose, r Rect, dx, dy float32) (scene.Affine, bool) {
	tx := p.X + p.XPercent/100*r.W + dx
	ty := p.Y + p.YPercent/100*r.H + dy
	s := p.Scale
	if s == 0 {
		s = 1
	}
	sx, sy := s, s
	if p.ScaleX != 0 {
		sx *= p.ScaleX
	}
	if p.ScaleY != 0 {
		sy *= p.ScaleY
	}
	plain := sx == 1 && sy == 1 && p.Rotate == 0 && p.SkewX == 0 && p.SkewY == 0 && !p.Is3D()
	if plain {
		if tx == 0 && ty == 0 {
			return scene.Affine{}, false
		}
		return scene.Translation(tx, ty), true
	}
	ox, oy := r.X+r.W/2, r.Y+r.H/2
	if x, ok := p.OriginX.Value(); ok {
		ox = r.X + x*r.W
	}
	if y, ok := p.OriginY.Value(); ok {
		oy = r.Y + y*r.H
	}
	m := scene.Rotation(p.Rotate)
	if p.SkewX != 0 || p.SkewY != 0 {
		kx, ky := math.Tan(float64(p.SkewX)*math.Pi/180), math.Tan(float64(p.SkewY)*math.Pi/180)
		m = m.Mul(scene.Matrix(1, float32(ky), float32(kx), 1, 0, 0))
	}
	if sx != 1 || sy != 1 {
		m = m.Mul(scene.Scaling(sx, sy))
	}
	if p.Is3D() {
		m = flatten(pose3D(p).mul(planar(m)))
	}
	m = scene.Translation(ox+tx, oy+ty).Mul(m).Mul(scene.Translation(-ox, -oy))
	return m, true
}

// mat4 is a transform in 3D, by rows, of (x, y, z, 1).
type mat4 [16]float64

func identity4() mat4 { return mat4{0: 1, 5: 1, 10: 1, 15: 1} }

// mul returns a·b: b first, then a.
func (a mat4) mul(b mat4) mat4 {
	var p mat4
	for i := range 4 {
		for j := range 4 {
			p[4*i+j] = a[4*i]*b[j] + a[4*i+1]*b[4+j] + a[4*i+2]*b[8+j] + a[4*i+3]*b[12+j]
		}
	}
	return p
}

// planar returns a map of the plane in 3D.
func planar(a scene.Affine) mat4 {
	m := identity4()
	if a.Set {
		m[0], m[1], m[3] = float64(a.A), float64(a.C), float64(a.X)
		m[4], m[5], m[7] = float64(a.B), float64(a.D), float64(a.Y)
	}
	return m
}

// pose3D returns the 3D part of p around its origin: its perspective, Z,
// and turns around Y and X, in that order from the viewer.
func pose3D(p *style.Pose) mat4 {
	m := identity4()
	if p.Perspective > 0 {
		m[14] = -1 / float64(p.Perspective)
	}
	if p.Z != 0 {
		t := identity4()
		t[11] = float64(p.Z)
		m = m.mul(t)
	}
	if p.RotateY != 0 {
		s, c := math.Sincos(float64(p.RotateY) * math.Pi / 180)
		t := identity4()
		t[0], t[2], t[8], t[10] = c, s, -s, c
		m = m.mul(t)
	}
	if p.RotateX != 0 {
		s, c := math.Sincos(float64(p.RotateX) * math.Pi / 180)
		t := identity4()
		t[5], t[6], t[9], t[10] = c, -s, s, c
		m = m.mul(t)
	}
	return m
}

// flatten returns what m makes of the plane z = 0, seen from the front,
// as a projective map of the plane; a plane all behind the viewer shows
// nothing (a singular map).
func flatten(m mat4) scene.Affine {
	k := m[15]
	if k == 0 || math.IsNaN(k) || k < 0 && m[12] == 0 && m[13] == 0 {
		return scene.Affine{Set: true}
	}
	behind := k < 0
	k = math.Abs(k)
	v := [8]float64{m[0] / k, m[4] / k, m[1] / k, m[5] / k, m[3] / k, m[7] / k, m[12] / k, m[13] / k}
	for _, n := range v {
		if math.IsInf(n, 0) || math.IsNaN(n) {
			return scene.Affine{Set: true}
		}
	}
	a := scene.Projective(float32(v[0]), float32(v[1]), float32(v[2]), float32(v[3]), float32(v[4]), float32(v[5]), float32(v[6]), float32(v[7]))
	if behind {
		if !a.Perspective() {
			return scene.Affine{Set: true}
		}
		a.Behind = true
	}
	return a
}

// facesAway reports whether p turns the element's front away from the
// viewer: its normal, turned by RotateX and RotateY, points away.
func facesAway(p *style.Pose) bool {
	if p.RotateX == 0 && p.RotateY == 0 {
		return false
	}
	cx := math.Cos(float64(p.RotateX) * math.Pi / 180)
	cy := math.Cos(float64(p.RotateY) * math.Pi / 180)
	return cx*cy < -1e-9
}

// backfaceAway reports whether id shows nothing, its back turned to the
// viewer with BackfaceHidden.
func (e *engine) backfaceAway(id nodeID) bool {
	st := e.paintStyle(id)
	return st.BackfaceHidden && facesAway(&st.Pose)
}
