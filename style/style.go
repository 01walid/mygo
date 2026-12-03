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
//
// As margins, a side may be AutoMargin; made Logical, Right and Left are
// the end and the start of the lines, which swap right to left.
type Edges struct {
	Top, Right, Bottom, Left float32
	set, logical             bool
}

// Pad returns edges as CSS's padding takes them: one value for all four
// sides; two for the top and bottom, then the sides; three for the top,
// the sides, then the bottom; or four for the top, right, bottom and
// left. Pad(0) and Pad() set edges of 0, which a literal of zeros does
// not; values past four are ignored.
func Pad(v ...float32) Edges {
	switch len(v) {
	case 0:
	case 1:
		return Edges{v[0], v[0], v[0], v[0], true, false}
	case 2:
		return Edges{v[0], v[1], v[0], v[1], true, false}
	case 3:
		return Edges{v[0], v[1], v[2], v[1], true, false}
	default:
		return Edges{v[0], v[1], v[2], v[3], true, false}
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
// and grown by Spread, in DIPs. As CSS's box-shadow, it shows only
// outside the element's box, so that a translucent background does not
// show it through. An Inset shadow shows only inside the box instead,
// within its border and rounded corners, over the background and under
// the content, as CSS's box-shadow: inset: Spread grows it inward.
type Shadow struct {
	X, Y, Blur, Spread float32
	Color              Color
	Inset              bool
}

// Shadows are shadows an element casts beyond its Shadow
// (ui.Style.Shadows), painted in order, each over those before it, outer
// ones under the background and inset ones over it:
//
//	var raised = ui.Style{Shadows: &s.Shadows{
//		{Y: 1, Blur: 2, Color: s.RGBA(0, 0, 0, 0.12)},
//		{Y: 8, Blur: 24, Color: s.RGBA(0, 0, 0, 0.08)},
//		{Y: 1, Color: s.RGBA(255, 255, 255, 0.5), Inset: true},
//	}}
//
// A style holds them by pointer: make them once, as package variables,
// as the styles of states are.
type Shadows []Shadow

// Corners are the radii of a box's corners, in DIPs: its top left, top
// right, bottom right and bottom left. Made by Round; the zero Corners are
// not set.
type Corners struct {
	TopLeft, TopRight, BottomRight, BottomLeft float32
	set                                        bool
}

// Round returns the radii of corners as CSS's border-radius takes them:
// one radius for all four; the top left and bottom right, then the top
// right and bottom left; the top left, the top right and bottom left, then
// the bottom right; or the top left, top right, bottom right and bottom
// left. Round(0) and Round() set square corners, which a literal of
// zeros does not; values past four are ignored.
func Round(r ...float32) Corners {
	switch len(r) {
	case 0:
		return Corners{set: true}
	case 1:
		return Corners{r[0], r[0], r[0], r[0], true}
	case 2:
		return Corners{r[0], r[1], r[0], r[1], true}
	case 3:
		return Corners{r[0], r[1], r[2], r[1], true}
	}
	return Corners{r[0], r[1], r[2], r[3], true}
}

// IsSet reports whether the corners were set: made by Round, or with a
// radius that is not 0.
func (c Corners) IsSet() bool {
	return c.set || c.TopLeft != 0 || c.TopRight != 0 || c.BottomRight != 0 || c.BottomLeft != 0
}

// Radii returns the radii, from the top left corner clockwise.
func (c Corners) Radii() [4]float32 {
	return [4]float32{c.TopLeft, c.TopRight, c.BottomRight, c.BottomLeft}
}

// Inset is how far a clip lies inside each edge of a box
// (ui.Style.ClipInset), as CSS's clip-path: inset() takes it: in DIPs, or
// with Percent in percent of the box's height (Top and Bottom) and width
// (Right and Left). A negative side reaches beyond the box, as a clip
// along one axis that leaves a shadow whole along the other. Radius rounds
// the clip's corners. The zero Inset is not set:
//
//	ui.Style{ClipInset: s.Inset{Right: 50, Percent: true}} // its left half
type Inset struct {
	Top, Right, Bottom, Left float32
	Percent                  bool
	Radius                   float32
}

// IsSet reports whether the inset was set.
func (i Inset) IsSet() bool { return i != Inset{} }

// Edges returns the insets in DIPs within a box w×h DIPs: its top, right,
// bottom and left.
func (i Inset) Edges(w, h float32) [4]float32 {
	if i.Percent {
		return [4]float32{i.Top * h / 100, i.Right * w / 100, i.Bottom * h / 100, i.Left * w / 100}
	}
	return [4]float32{i.Top, i.Right, i.Bottom, i.Left}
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
	// Baseline lines up the first lines of text of the children of a row,
	// or of a grid's row (Align and AlignSelf), as a large price beside
	// its small unit: a child without text lines up its bottom. Across a
	// column, and for a grid's child spanning rows, it is Start.
	Baseline
)

// Position takes an element out of its parent's flow.
type Position uint8

const (
	// Relative leaves the element in its parent's flow, the default.
	Relative Position = iota + 1
	// Absolute takes it out, placed by Top, Right, Bottom and Left from
	// the parent's edges.
	Absolute
	// Sticky leaves it in the flow, and holds it inside the scroll
	// containers around it while its parent shows, as CSS's position:
	// sticky: Top, Right, Bottom and Left (or Start and End) say how far
	// in from their edges it stays.
	Sticky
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

// Cursor is a pointer shape. The zero Cursor is not set: the element
// shows its parent's, the default arrow at the root. CursorDefault sets
// the arrow, over an ancestor's cursor.
type Cursor uint8

// Pointer shapes.
const (
	CursorDefault    = Cursor(platform.CursorDefault) + 1
	CursorPointer    = Cursor(platform.CursorPointer) + 1
	CursorText       = Cursor(platform.CursorText) + 1
	CursorMove       = Cursor(platform.CursorMove) + 1
	CursorResizeEW   = Cursor(platform.CursorResizeEW) + 1
	CursorResizeNS   = Cursor(platform.CursorResizeNS) + 1
	CursorResizeNWSE = Cursor(platform.CursorResizeNWSE) + 1
	CursorResizeNESW = Cursor(platform.CursorResizeNESW) + 1
	CursorNotAllowed = Cursor(platform.CursorNotAllowed) + 1
	CursorCrosshair  = Cursor(platform.CursorCrosshair) + 1
	CursorGrab       = Cursor(platform.CursorGrab) + 1
	CursorGrabbing   = Cursor(platform.CursorGrabbing) + 1
	// CursorResizeN, E, S and W resize toward one side only, as at the
	// limit of a resize.
	CursorResizeN = Cursor(platform.CursorResizeN) + 1
	CursorResizeE = Cursor(platform.CursorResizeE) + 1
	CursorResizeS = Cursor(platform.CursorResizeS) + 1
	CursorResizeW = Cursor(platform.CursorResizeW) + 1
	// CursorResizeColumn and CursorResizeRow move the line between columns
	// or rows, as of a table or a split.
	CursorResizeColumn = Cursor(platform.CursorResizeColumn) + 1
	CursorResizeRow    = Cursor(platform.CursorResizeRow) + 1
	CursorVerticalText = Cursor(platform.CursorVerticalText) + 1
	// CursorCopy and CursorAlias show that a drop copies or links what is
	// dragged.
	CursorCopy        = Cursor(platform.CursorCopy) + 1
	CursorAlias       = Cursor(platform.CursorAlias) + 1
	CursorContextMenu = Cursor(platform.CursorContextMenu) + 1
	// CursorNone hides the pointer over the element, as over a video.
	CursorNone = Cursor(platform.CursorNone) + 1
	// CursorProgress shows that the app is busy while it can still be
	// used, as over an element marked busy (aria-busy), and CursorWait
	// that it cannot be.
	CursorProgress = Cursor(platform.CursorProgress) + 1
	CursorWait     = Cursor(platform.CursorWait) + 1
	CursorHelp     = Cursor(platform.CursorHelp) + 1
	// CursorCell selects cells, as of a spreadsheet.
	CursorCell = Cursor(platform.CursorCell) + 1
	// CursorZoomIn and CursorZoomOut show that a click zooms, as over an
	// image.
	CursorZoomIn  = Cursor(platform.CursorZoomIn) + 1
	CursorZoomOut = Cursor(platform.CursorZoomOut) + 1
	// CursorAllScroll scrolls in every direction, as a middle-button
	// autoscroll does.
	CursorAllScroll = Cursor(platform.CursorAllScroll) + 1
	// CursorNoDrop shows that what is dragged cannot be dropped here.
	CursorNoDrop = Cursor(platform.CursorNoDrop) + 1
)
