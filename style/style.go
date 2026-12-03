// Package style holds the values of ui.Style's fields: lengths, edges,
// alignments, colors and the theme's color tokens, shadows, poses,
// cursors and the rest. Apps import it as s, beside package ui:
//
//	import (
//		"github.com/egoist/mygo/ui"
//		s "github.com/egoist/mygo/style"
//	)
//
//	var page = ui.Style{Width: s.Fill, Align: s.Center, Justify: s.Center, Padding: s.Pad(16)}
//
// The zero value of every type here means "not set", so that a style
// literal names only what it sets and ui.Style.With merges styles field by
// field.
package style

import "github.com/egoist/mygo/internal/platform"

// Length is a size: a number of DIPs, or one made with Percent, Fill,
// Auto or Px(0). The zero Length is not set.
type Length float32

const (
	lengthZero    Length = -1
	lengthAuto    Length = -2
	lengthPercent Length = -1e6
)

// Px returns a size of v DIPs. A size of 0 must be written Px(0), as a 0
// field is not set.
func Px(v float32) Length {
	if v <= 0 {
		return lengthZero
	}
	return Length(v)
}

// Percent returns a size of p percent of the parent's content box.
func Percent(p float32) Length { return lengthPercent - Length(max(p, 0)) }

// Fill is all of the parent's content box; Auto is the size of the
// content.
const (
	Fill Length = lengthPercent - 100
	Auto Length = lengthAuto
)

// Unbounded is a base of Resolve that has no size, as the room of a
// parent that scrolls: a percentage of it has no length.
const Unbounded = float32(1e30)

// Resolve returns the length in DIPs within base, and whether it has one:
// Auto and a Length not set have none, nor has a percentage of a base of
// Unbounded or more.
func (l Length) Resolve(base float32) (float32, bool) {
	switch {
	case l > 0:
		return float32(l), true
	case l == lengthZero:
		return 0, true
	case l <= lengthPercent:
		if base >= Unbounded {
			return 0, false
		}
		return base * float32(lengthPercent-l) / 100, true
	}
	return 0, false
}

// Percent returns the percentage l is, if it is one (Fill is 100).
func (l Length) Percent() (float32, bool) {
	if l <= lengthPercent {
		return float32(lengthPercent - l), true
	}
	return 0, false
}

// Edges are the four sides of a box, in DIPs.
type Edges struct {
	Top, Right, Bottom, Left float32
	set                      bool
}

// Pad returns edges: one value for all four sides, two for the top and
// bottom then the sides, or four for the top, right, bottom and left.
// Pad(0) sets edges of 0, which a literal of zeros does not.
func Pad(v ...float32) Edges {
	switch len(v) {
	case 1:
		return Edges{v[0], v[0], v[0], v[0], true}
	case 2:
		return Edges{v[0], v[1], v[0], v[1], true}
	case 4:
		return Edges{v[0], v[1], v[2], v[3], true}
	}
	return Edges{set: true}
}

// IsSet reports whether the edges were set: made by Pad, or with a side
// that is not 0.
func (e Edges) IsSet() bool {
	return e.set || e.Top != 0 || e.Right != 0 || e.Bottom != 0 || e.Left != 0
}

// Fraction is a value from 0 to 1 that can be set to 0, as an opacity.
// The zero Fraction is not set.
type Fraction struct {
	v   float32
	set bool
}

// Frac returns the fraction v, kept between 0 and 1.
func Frac(v float32) Fraction { return Fraction{max(0, min(v, 1)), true} }

// Value returns the fraction, and whether it was set.
func (f Fraction) Value() (float32, bool) { return f.v, f.set }

// Shadow is a shadow an element casts: moved by X and Y, blurred by Blur
// and grown by Spread, in DIPs.
type Shadow struct {
	X, Y, Blur, Spread float32
	Color              Color
}

// Pose moves, scales and turns an element where it paints, after layout:
// the elements around it stay where the layout put them, and the pointer
// finds the element where it shows. Pose is a field of ui.Style, so that a
// state (Hover: &ui.Style{Pose: s.Pose{Y: -2}}) or a transition's Enter
// and Exit can pose it, and a ui.Transition animates it.
//
// It moves by X and Y DIPs and by XPercent and YPercent percent of the
// element's own width and height, scales by Scale (0 keeps the size) and
// turns by Rotate degrees, clockwise, around OriginX and OriginY, a part
// of the element's box from its left and top edges (its center when not
// set). Pose{Scale: 1} is no pose, which a style merged over another with
// a pose takes away.
//
// ScaleX and ScaleY scale one axis more, after Scale (0 keeps it), and
// SkewX and SkewY slant it by degrees along the horizontal and the
// vertical axis, as CSS's skew(). RotateX and RotateY turn it in 3D
// around the horizontal and the vertical axis through its origin, its top
// or its right side going away for positive degrees, and Z moves it
// toward the viewer, as CSS's rotateX(), rotateY() and translateZ();
// Perspective sees them from that many DIPs in front of it (800 looks
// natural for a card turning over), without which a turn only looks
// narrower. Each element flattens its 3D pose into its parent's plane, as
// CSS's flat transform-style.
type Pose struct {
	X, Y               float32
	XPercent, YPercent float32
	Scale              float32
	Rotate             float32
	OriginX, OriginY   Fraction
	ScaleX, ScaleY     float32
	SkewX, SkewY       float32
	RotateX, RotateY   float32
	Z                  float32
	Perspective        float32
}

// Is3D reports whether p turns or moves in 3D, or sees in perspective.
func (p Pose) Is3D() bool { return p.RotateX != 0 || p.RotateY != 0 || p.Z != 0 || p.Perspective != 0 }

// Direction is the direction children are laid out in.
type Direction uint8

const (
	// Vertical lays children out top to bottom, the default.
	Vertical Direction = iota + 1
	// Horizontal lays them out side by side.
	Horizontal
)

// Align places things: children across their parent's direction
// (ui.Style's Align, Stretch by default), along it (Justify, Start by
// default), an element in its parent (AlignSelf), and lines of text
// (TextAlign, Start by default). A value that means nothing for a field
// acts as Start there: Stretch along a direction or for text, the spaces
// across one or for text.
type Align uint8

const (
	// Start, Center and End place things at the start, in the middle or
	// at the end: the top or the left, as the direction and the language
	// read.
	Start Align = iota + 1
	Center
	End
	// Stretch stretches children across their parent's direction.
	Stretch
	// SpaceBetween, SpaceAround and SpaceEvenly share the room left along
	// the direction between the children: between them only, half as much
	// at the ends as between them, or as much at the ends as between them.
	SpaceBetween
	SpaceAround
	SpaceEvenly
)

// Position takes an element out of its parent's flow.
type Position uint8

const (
	// Relative leaves the element in its parent's flow, the default.
	Relative Position = iota + 1
	// Absolute takes it out, placed by Top, Right, Bottom and Left from
	// the parent's edges.
	Absolute
)

// Overflow is what happens to children that do not fit.
type Overflow uint8

const (
	// Visible shows them past the element's edges, the default; Clip cuts
	// them at its edges.
	Visible Overflow = iota + 1
	Clip
	// Scroll scrolls the children vertically, ScrollX horizontally, and
	// ScrollBoth both ways.
	Scroll
	ScrollX
	ScrollBoth
)

// Weight is the weight of a font, from 100 to 900.
type Weight int

// Weights.
const (
	Thin     Weight = 100
	Light    Weight = 300
	Regular  Weight = 400
	Medium   Weight = 500
	Semibold Weight = 600
	Bold     Weight = 700
	Black    Weight = 900
)

// Cursor is a pointer shape. The zero Cursor is not set, and shows the
// default arrow.
type Cursor uint8

// Pointer shapes.
const (
	CursorDefault    = Cursor(platform.CursorDefault)
	CursorPointer    = Cursor(platform.CursorPointer)
	CursorText       = Cursor(platform.CursorText)
	CursorMove       = Cursor(platform.CursorMove)
	CursorResizeEW   = Cursor(platform.CursorResizeEW)
	CursorResizeNS   = Cursor(platform.CursorResizeNS)
	CursorResizeNWSE = Cursor(platform.CursorResizeNWSE)
	CursorResizeNESW = Cursor(platform.CursorResizeNESW)
	CursorNotAllowed = Cursor(platform.CursorNotAllowed)
	CursorCrosshair  = Cursor(platform.CursorCrosshair)
	CursorGrab       = Cursor(platform.CursorGrab)
	CursorGrabbing   = Cursor(platform.CursorGrabbing)
	// CursorResizeN, E, S and W resize toward one side only, as at the
	// limit of a resize.
	CursorResizeN = Cursor(platform.CursorResizeN)
	CursorResizeE = Cursor(platform.CursorResizeE)
	CursorResizeS = Cursor(platform.CursorResizeS)
	CursorResizeW = Cursor(platform.CursorResizeW)
	// CursorResizeColumn and CursorResizeRow move the line between columns
	// or rows, as of a table or a split.
	CursorResizeColumn = Cursor(platform.CursorResizeColumn)
	CursorResizeRow    = Cursor(platform.CursorResizeRow)
	CursorVerticalText = Cursor(platform.CursorVerticalText)
	// CursorCopy and CursorAlias show that a drop copies or links what is
	// dragged.
	CursorCopy        = Cursor(platform.CursorCopy)
	CursorAlias       = Cursor(platform.CursorAlias)
	CursorContextMenu = Cursor(platform.CursorContextMenu)
	// CursorNone hides the pointer over the element, as over a video.
	CursorNone = Cursor(platform.CursorNone)
	// CursorProgress shows that the app is busy while it can still be
	// used, as over an element marked busy (aria-busy), and CursorWait
	// that it cannot be.
	CursorProgress = Cursor(platform.CursorProgress)
	CursorWait     = Cursor(platform.CursorWait)
	CursorHelp     = Cursor(platform.CursorHelp)
	// CursorCell selects cells, as of a spreadsheet.
	CursorCell = Cursor(platform.CursorCell)
	// CursorZoomIn and CursorZoomOut show that a click zooms, as over an
	// image.
	CursorZoomIn  = Cursor(platform.CursorZoomIn)
	CursorZoomOut = Cursor(platform.CursorZoomOut)
	// CursorAllScroll scrolls in every direction, as a middle-button
	// autoscroll does.
	CursorAllScroll = Cursor(platform.CursorAllScroll)
	// CursorNoDrop shows that what is dragged cannot be dropped here.
	CursorNoDrop = Cursor(platform.CursorNoDrop)
)
