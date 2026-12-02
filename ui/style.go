package ui

// Style is how an element looks and lays out: one value, set with
// Element.Style, shared between elements and compared as a whole. The zero
// value of every field means "not set", so that a literal names only what
// it sets and Style.With merges styles field by field. Text properties
// (Font, FontSize, FontWeight, Italic, TextColor, LineHeight, TextAlign,
// LetterSpacing, Underline, Strikethrough) are inherited by the text inside the element, as in CSS.
//
// The window keeps one copy of every distinct style: a thousand rows with
// the same style share it.
type Style struct {
	// Direction lays the children out side by side (Horizontal) or top to
	// bottom (Vertical, the default).
	Direction Direction
	// Width and Height size the element: a number of DIPs, Percent of the
	// parent's content box, Fill (all of it) or Auto (its content's size,
	// the default). Min and Max bound them.
	Width, Height       Length
	MinWidth, MinHeight Length
	MaxWidth, MaxHeight Length
	// Padding is the room inside the element's edges, around its children.
	Padding Edges
	// Gap is the room between the children.
	Gap float32
	// Grow takes a share of the room left in the parent's direction, in
	// proportion to the other children's; NoShrink keeps the element from
	// shrinking below its size when the room is short.
	Grow     float32
	NoShrink bool
	// Align places the children across the direction (Stretch by
	// default), Justify along it; AlignSelf places the element in its
	// parent, over the parent's Align.
	Align     Align
	Justify   Justify
	AlignSelf Align
	// Position Absolute takes the element out of its parent's flow, and
	// places it by Top, Right, Bottom and Left from the parent's edges.
	Position                 Position
	Top, Right, Bottom, Left Length
	// Overflow clips the children to the element, or scrolls them.
	Overflow Overflow

	// Background fills the element; BorderWidth and BorderColor outline
	// it, inside its edges; Radius rounds its corners.
	Background  Color
	BorderWidth float32
	BorderColor Color
	Radius      float32
	// Shadow is cast under the element.
	Shadow Shadow
	// Opacity fades the element and what is inside it (Opaque by
	// default).
	Opacity Fraction
	// Pose moves, scales and turns the element and what is inside it
	// where it paints, after layout, and where the pointer finds it.
	Pose Pose
	// Cursor is the pointer's shape over the element.
	Cursor Cursor

	// Font is the family of the text ("" inherits, and the theme's at the
	// top); FontSize its size in DIPs; FontWeight its weight, from 100 to
	// 900.
	Font       string
	FontSize   float32
	FontWeight Weight
	Italic     bool
	TextColor  Color
	// LineHeight is the height of a line as a multiple of FontSize.
	LineHeight    float32
	LetterSpacing float32
	TextAlign     TextAlign
	// MaxLines cuts the text to that many lines, ending it with "…";
	// NoWrap keeps it on one line per paragraph.
	MaxLines int
	NoWrap   bool
	// Underline and Strikethrough draw lines along the text, as a link's
	// on hover: Hover: &ui.Style{Underline: true}.
	Underline, Strikethrough bool

	// The styles merged over this one while the element is hovered,
	// pressed, has the focus, is disabled or checked, in that order.
	Hover, Pressed, Focused, Disabled, Checked *Style

	// Transition, a *Transition, animates the changes of the element's
	// style: of its states', its bindings', the theme's. Enter is the
	// style merged over this one that the element comes from as it
	// appears, and Exit the one it goes to as it leaves, with the
	// Transition.
	Transition  TransitionValue
	Enter, Exit *Style
}

// Length is a size: a number of DIPs, or one made with Percent, Fill,
// Auto or Px(0).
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

// resolve returns the length in DIPs within base, and whether it has one.
func (l Length) resolve(base float32) (float32, bool) {
	switch {
	case l > 0:
		return float32(l), true
	case l == lengthZero:
		return 0, true
	case l <= lengthPercent:
		if base >= inf {
			return 0, false
		}
		return base * float32(lengthPercent-l) / 100, true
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

func (e Edges) isSet() bool {
	return e.set || e.Top != 0 || e.Right != 0 || e.Bottom != 0 || e.Left != 0
}

// Fraction is a value from 0 to 1 that can be set to 0: Opacity.
type Fraction struct {
	v   float32
	set bool
}

// Frac returns the fraction v.
func Frac(v float32) Fraction { return Fraction{max(0, min(v, 1)), true} }

// Shadow is a shadow an element casts.
type Shadow struct {
	X, Y, Blur, Spread float32
	Color              Color
}

// Direction is the direction children are laid out in.
type Direction uint8

const (
	Vertical Direction = iota + 1
	Horizontal
)

// Align places children across their parent's direction.
type Align uint8

const (
	Stretch Align = iota + 1
	Start
	Center
	End
)

// Justify places children along their parent's direction.
type Justify uint8

const (
	JustifyStart Justify = iota + 1
	JustifyCenter
	JustifyEnd
	SpaceBetween
	SpaceAround
	SpaceEvenly
)

// Position takes an element out of its parent's flow.
type Position uint8

const (
	Relative Position = iota + 1
	Absolute
)

// Overflow is what happens to children that do not fit.
type Overflow uint8

const (
	Visible Overflow = iota + 1
	Clip
	// Scroll scrolls the children vertically, ScrollX horizontally, and
	// ScrollBoth both ways.
	Scroll
	ScrollX
	ScrollBoth
)

// Weight is the weight of a font.
type Weight int

const (
	Thin     Weight = 100
	Light    Weight = 300
	Regular  Weight = 400
	Medium   Weight = 500
	Semibold Weight = 600
	Bold     Weight = 700
	Black    Weight = 900
)

// TextAlign aligns lines of text.
type TextAlign uint8

const (
	AlignStart TextAlign = iota + 1
	AlignCenter
	AlignEnd
)

// With returns s with the fields o sets put over its own.
func (s Style) With(o Style) Style {
	if o.Direction != 0 {
		s.Direction = o.Direction
	}
	setLen := func(dst *Length, v Length) {
		if v != 0 {
			*dst = v
		}
	}
	setLen(&s.Width, o.Width)
	setLen(&s.Height, o.Height)
	setLen(&s.MinWidth, o.MinWidth)
	setLen(&s.MinHeight, o.MinHeight)
	setLen(&s.MaxWidth, o.MaxWidth)
	setLen(&s.MaxHeight, o.MaxHeight)
	if o.Padding.isSet() {
		s.Padding = o.Padding
	}
	setF := func(dst *float32, v float32) {
		if v != 0 {
			*dst = v
		}
	}
	setF(&s.Gap, o.Gap)
	setF(&s.Grow, o.Grow)
	s.NoShrink = s.NoShrink || o.NoShrink
	if o.Align != 0 {
		s.Align = o.Align
	}
	if o.Justify != 0 {
		s.Justify = o.Justify
	}
	if o.AlignSelf != 0 {
		s.AlignSelf = o.AlignSelf
	}
	if o.Position != 0 {
		s.Position = o.Position
	}
	setLen(&s.Top, o.Top)
	setLen(&s.Right, o.Right)
	setLen(&s.Bottom, o.Bottom)
	setLen(&s.Left, o.Left)
	if o.Overflow != 0 {
		s.Overflow = o.Overflow
	}
	if o.Background.set {
		s.Background = o.Background
	}
	setF(&s.BorderWidth, o.BorderWidth)
	if o.BorderColor.set {
		s.BorderColor = o.BorderColor
	}
	setF(&s.Radius, o.Radius)
	if o.Shadow != (Shadow{}) {
		s.Shadow = o.Shadow
	}
	if o.Opacity.set {
		s.Opacity = o.Opacity
	}
	if o.Pose != (Pose{}) {
		s.Pose = o.Pose
	}
	if o.Cursor != 0 {
		s.Cursor = o.Cursor
	}
	if o.Font != "" {
		s.Font = o.Font
	}
	setF(&s.FontSize, o.FontSize)
	if o.FontWeight != 0 {
		s.FontWeight = o.FontWeight
	}
	s.Italic = s.Italic || o.Italic
	if o.TextColor.set {
		s.TextColor = o.TextColor
	}
	setF(&s.LineHeight, o.LineHeight)
	setF(&s.LetterSpacing, o.LetterSpacing)
	if o.TextAlign != 0 {
		s.TextAlign = o.TextAlign
	}
	if o.MaxLines != 0 {
		s.MaxLines = o.MaxLines
	}
	s.NoWrap = s.NoWrap || o.NoWrap
	s.Underline = s.Underline || o.Underline
	s.Strikethrough = s.Strikethrough || o.Strikethrough
	if o.Hover != nil {
		s.Hover = o.Hover
	}
	if o.Pressed != nil {
		s.Pressed = o.Pressed
	}
	if o.Focused != nil {
		s.Focused = o.Focused
	}
	if o.Disabled != nil {
		s.Disabled = o.Disabled
	}
	if o.Checked != nil {
		s.Checked = o.Checked
	}
	if o.Transition != nil {
		s.Transition = o.Transition
	}
	if o.Enter != nil {
		s.Enter = o.Enter
	}
	if o.Exit != nil {
		s.Exit = o.Exit
	}
	return s
}

// Styles merges styles, each over those before it.
func Styles(styles ...Style) Style {
	var s Style
	for _, o := range styles {
		s = s.With(o)
	}
	return s
}

// The interaction states of an element, which pick the styles merged over
// its own.
const (
	stateHover uint8 = 1 << iota
	statePressed
	stateFocused
	stateDisabled
	stateChecked
	// stateFocusVisible is set with stateFocused when the focus came from
	// the keyboard, which shows the ring.
	stateFocusVisible
)

// styleTable keeps one copy of every distinct style of a window, by id.
// Id 0 is the empty style.
type styleTable struct {
	ids  map[Style]uint32
	list []Style
	// resolved maps a style id and states to the id of the style with
	// its states' styles merged over it.
	resolved map[uint64]uint32
	// layoutOf caches whether two styles differ in what lays out, by pair.
}

func newStyleTable() styleTable {
	return styleTable{ids: map[Style]uint32{{}: 0}, list: []Style{{}}, resolved: map[uint64]uint32{}}
}

// intern returns the id of s.
func (t *styleTable) intern(s Style) uint32 {
	if id, ok := t.ids[s]; ok {
		return id
	}
	id := uint32(len(t.list))
	t.list = append(t.list, s)
	t.ids[s] = id
	return id
}

// get returns the style of an id.
func (t *styleTable) get(id uint32) *Style { return &t.list[id] }

// hasStates reports whether the style changes with any of states.
func (s *Style) hasStates(states uint8) bool {
	return states&stateHover != 0 && s.Hover != nil ||
		states&statePressed != 0 && s.Pressed != nil ||
		states&(stateFocused|stateFocusVisible) != 0 && s.Focused != nil ||
		states&stateDisabled != 0 && s.Disabled != nil ||
		states&stateChecked != 0 && s.Checked != nil
}

// resolve returns the id of the style of id with the styles of states
// merged over it.
func (t *styleTable) resolve(id uint32, states uint8) uint32 {
	s := &t.list[id]
	if states == 0 || !s.hasStates(states) {
		return id
	}
	key := uint64(id)<<8 | uint64(states)
	if r, ok := t.resolved[key]; ok {
		return r
	}
	m := *s
	if states&stateHover != 0 && s.Hover != nil {
		m = m.With(*s.Hover)
	}
	if states&statePressed != 0 && s.Pressed != nil {
		m = m.With(*s.Pressed)
	}
	if states&stateFocused != 0 && s.Focused != nil {
		m = m.With(*s.Focused)
	}
	if states&stateDisabled != 0 && s.Disabled != nil {
		m = m.With(*s.Disabled)
	}
	if states&stateChecked != 0 && s.Checked != nil {
		m = m.With(*s.Checked)
	}
	m.Hover, m.Pressed, m.Focused, m.Disabled, m.Checked = nil, nil, nil, nil, nil
	r := t.intern(m)
	t.resolved[key] = r
	return r
}

// What a change of style makes the element do again.
const (
	dirtyLayout uint32 = 1 << iota
	dirtyText
	dirtyPaint
	dirtyAccess
	// dirtyInherit says the text properties its descendants inherit
	// changed.
	dirtyInherit
	// dirtyWindow says a virtual container (virtual.go) must place its
	// rows again: it scrolled, its items changed, or a row in it laid out
	// anew. Unlike dirtyLayout it does not climb as layout, as the
	// container's own size does not follow its rows': its ancestors get
	// only the high bit, which leads the layout pass down to it.
	dirtyWindow
)

// styleDiff returns what the element must do again when its style goes
// from a to b.
func styleDiff(a, b *Style) uint32 {
	if a == b {
		return 0
	}
	var d uint32
	if a.Direction != b.Direction || a.Width != b.Width || a.Height != b.Height ||
		a.MinWidth != b.MinWidth || a.MinHeight != b.MinHeight || a.MaxWidth != b.MaxWidth ||
		a.MaxHeight != b.MaxHeight || a.Padding != b.Padding || a.Gap != b.Gap || a.Grow != b.Grow ||
		a.NoShrink != b.NoShrink || a.Align != b.Align || a.Justify != b.Justify ||
		a.AlignSelf != b.AlignSelf || a.Position != b.Position || a.Top != b.Top ||
		a.Right != b.Right || a.Bottom != b.Bottom || a.Left != b.Left || a.Overflow != b.Overflow ||
		a.BorderWidth != b.BorderWidth {
		d |= dirtyLayout | dirtyPaint
	}
	if a.Font != b.Font || a.FontSize != b.FontSize || a.FontWeight != b.FontWeight ||
		a.Italic != b.Italic || a.LineHeight != b.LineHeight || a.LetterSpacing != b.LetterSpacing ||
		a.TextAlign != b.TextAlign || a.MaxLines != b.MaxLines || a.NoWrap != b.NoWrap {
		d |= dirtyText | dirtyLayout | dirtyPaint | dirtyInherit
	}
	if a.TextColor != b.TextColor || a.Underline != b.Underline || a.Strikethrough != b.Strikethrough {
		d |= dirtyPaint | dirtyInherit
	}
	if a.Background != b.Background || a.BorderColor != b.BorderColor || a.Radius != b.Radius ||
		a.Shadow != b.Shadow || a.Opacity != b.Opacity || a.Cursor != b.Cursor || a.Pose != b.Pose {
		d |= dirtyPaint
	}
	return d
}
