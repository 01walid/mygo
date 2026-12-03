package ui

import "github.com/egoist/mygo/style"

// Style is how an element looks and lays out: one value, set with
// Element.Style, shared between elements and compared as a whole. The
// values of its fields are in package style (imported as s):
// ui.Style{Width: s.Fill, Align: s.Center, Padding: s.Pad(16)}. The zero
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
	Direction style.Direction
	// Width and Height size the element: a number of DIPs, Percent of the
	// parent's content box, Fill (all of it) or Auto (its content's size,
	// the default). Min and Max bound them.
	Width, Height       style.Length
	MinWidth, MinHeight style.Length
	MaxWidth, MaxHeight style.Length
	// Padding is the room inside the element's edges, around its children.
	Padding style.Edges
	// Gap is the room between the children: along the direction, between
	// the lines of a Wrap, and between the columns and the rows of a grid.
	// GapX and GapY set the room horizontally and vertically over it: a
	// row's GapX is between its children, its GapY between its lines.
	Gap        float32
	GapX, GapY float32
	// Wrap breaks the children onto more lines where they do not fit along
	// the direction, as chips do, the lines placed across it by
	// AlignContent.
	Wrap bool
	// Grow takes a share of the room left in the parent's direction, in
	// proportion to the other children's; NoShrink keeps the element from
	// shrinking below its size when the room is short.
	Grow     float32
	NoShrink bool
	// Align places the children across the direction (Stretch by
	// default), Justify along it; AlignSelf places the element in its
	// parent, over the parent's Align.
	Align     style.Align
	Justify   style.Align
	AlignSelf style.Align
	// AlignContent places the lines of a Wrap across the direction, and a
	// grid's rows down it, in the room they leave: Start by default for
	// lines, and for a grid's rows sharing the room among those that fit
	// their content; Stretch grows the lines to fill it.
	AlignContent style.Align

	// Columns and Rows lay the children out in a grid, as CSS grid does:
	// they fill its cells row by row, or go where ColumnStart and RowStart
	// put them, and the grid adds rows, fitting their content, as they
	// need them. s.Repeat(3, s.Fr(1)) is three columns of equal width,
	// s.Tracks(s.Fixed(220), s.Fr(1)) a sidebar and the rest. A grid's
	// Justify places its columns in the room they leave (sharing it among
	// those that fit their content when not set), AlignContent its rows;
	// JustifyItems places its children in their cells horizontally
	// (Stretch by default), Align vertically.
	Columns, Rows style.TrackList
	JustifyItems  style.Align
	// JustifySelf places the element in its grid cell horizontally, over
	// its grid's JustifyItems, as AlignSelf does vertically.
	JustifySelf style.Align
	// ColumnStart and RowStart put the element in a column and a row of
	// its grid, counting from 1 (0 places it); ColumnSpan and RowSpan
	// make it span that many, a negative span every track to the last the
	// grid sets.
	ColumnStart, RowStart, ColumnSpan, RowSpan int16
	// Position Absolute takes the element out of its parent's flow, and
	// places it by Top, Right, Bottom and Left from the parent's edges.
	Position                 style.Position
	Top, Right, Bottom, Left style.Length
	// Overflow clips the children to the element, or scrolls them.
	Overflow style.Overflow

	// Background fills the element; BorderWidth and BorderColor outline
	// it, inside its edges; Radius rounds its corners, and Corners each
	// corner by its own radius (s.Round(12, 12, 0, 0)), over Radius.
	Background  style.Color
	BorderWidth float32
	BorderColor style.Color
	Radius      float32
	Corners     style.Corners
	// Gradient fills the element in place of Background: a
	// *LinearGradient, *RadialGradient or *ConicGradient, or *Stripes,
	// which paint over Background. BorderGradient paints the border in
	// place of BorderColor. A style holds them by pointer: make them
	// once, as package variables, as the styles of states are.
	Gradient       Gradient
	BorderGradient Gradient
	// Shadow is cast under the element (or inside it, Inset), and Shadows
	// after it, each over those before.
	Shadow  style.Shadow
	Shadows *style.Shadows
	// ClipInset clips the element and what is inside it, its shadows
	// included, to its box inset by so much on each side, as CSS's
	// clip-path: inset(): what the clip hides takes no clicks.
	ClipInset style.Inset
	// Opacity fades the element and what is inside it (Opaque by
	// default).
	Opacity style.Fraction
	// Pose moves, scales and turns the element and what is inside it
	// where it paints, after layout, and where the pointer finds it.
	Pose style.Pose
	// BackfaceHidden hides the element, and takes it from the pointer,
	// while its Pose turns its back to the viewer, as CSS's
	// backface-visibility: hidden: the two faces of a card turning over,
	// the back turned 180 degrees more than the front, show one at a time.
	BackfaceHidden bool
	// Collapse takes the element's room along its parent's direction
	// away, its height in a column or its width in a row, its content
	// clipped rather than laid out smaller: in an Enter or an Exit, it
	// grows in and collapses out, moving its siblings, and changing, it
	// opens and closes a panel, with a Transition.
	Collapse bool
	// Blur blurs the element and what is in it by that many DIPs, as an
	// Enter or Exit crossing through a blur. Its code comes with
	// transitions': it blurs in apps with a Transition.
	Blur float32
	// Cursor is the pointer's shape over the element.
	Cursor style.Cursor

	// Font is the family of the text ("" inherits, and the theme's at the
	// top); FontSize its size in DIPs; FontWeight its weight, from 100 to
	// 900.
	Font       string
	FontSize   float32
	FontWeight style.Weight
	Italic     bool
	TextColor  style.Color
	// LineHeight is the height of a line as a multiple of FontSize.
	LineHeight    float32
	LetterSpacing float32
	TextAlign     style.Align
	// MaxLines cuts the text to that many lines, ending it with "…";
	// NoWrap keeps it on one line per paragraph.
	MaxLines int
	NoWrap   bool
	// Underline and Strikethrough draw lines along the text, as a link's
	// on hover: Hover: &ui.Style{Underline: true}.
	Underline, Strikethrough bool

	// The styles merged over this one while the element is hovered,
	// pressed, has the focus, is disabled, checked or invalid (its value
	// is not valid: Element.Invalid, a Field's Error), in that order.
	Hover, Pressed, Focused, Disabled, Checked, Invalid *Style

	// Transition, a *Transition, animates the changes of the element's
	// style: of its states', its bindings', the theme's. Enter is the
	// style merged over this one that the element comes from as it
	// appears, and Exit the one it goes to as it leaves, with the
	// Transition.
	Transition  TransitionValue
	Enter, Exit *Style
}

// With returns s with the fields o sets put over its own.
func (s Style) With(o Style) Style {
	if o.Direction != 0 {
		s.Direction = o.Direction
	}
	setLen := func(dst *style.Length, v style.Length) {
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
	if o.Padding.IsSet() {
		s.Padding = o.Padding
	}
	setF := func(dst *float32, v float32) {
		if v != 0 {
			*dst = v
		}
	}
	setF(&s.Gap, o.Gap)
	setF(&s.GapX, o.GapX)
	setF(&s.GapY, o.GapY)
	s.Wrap = s.Wrap || o.Wrap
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
	if o.AlignContent != 0 {
		s.AlignContent = o.AlignContent
	}
	if o.Columns.Len() > 0 {
		s.Columns = o.Columns
	}
	if o.Rows.Len() > 0 {
		s.Rows = o.Rows
	}
	if o.JustifyItems != 0 {
		s.JustifyItems = o.JustifyItems
	}
	if o.JustifySelf != 0 {
		s.JustifySelf = o.JustifySelf
	}
	setI := func(dst *int16, v int16) {
		if v != 0 {
			*dst = v
		}
	}
	setI(&s.ColumnStart, o.ColumnStart)
	setI(&s.RowStart, o.RowStart)
	setI(&s.ColumnSpan, o.ColumnSpan)
	setI(&s.RowSpan, o.RowSpan)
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
	if o.Background.IsSet() {
		s.Background = o.Background
	}
	setF(&s.BorderWidth, o.BorderWidth)
	if o.BorderColor.IsSet() {
		s.BorderColor = o.BorderColor
	}
	setF(&s.Radius, o.Radius)
	if o.Corners.IsSet() {
		s.Corners = o.Corners
	}
	if o.Gradient != nil {
		s.Gradient = o.Gradient
	}
	if o.BorderGradient != nil {
		s.BorderGradient = o.BorderGradient
	}
	if o.Shadow != (style.Shadow{}) {
		s.Shadow = o.Shadow
	}
	if o.Shadows != nil {
		s.Shadows = o.Shadows
	}
	if o.ClipInset.IsSet() {
		s.ClipInset = o.ClipInset
	}
	if _, ok := o.Opacity.Value(); ok {
		s.Opacity = o.Opacity
	}
	if o.Pose != (style.Pose{}) {
		s.Pose = o.Pose
	}
	s.BackfaceHidden = s.BackfaceHidden || o.BackfaceHidden
	s.Collapse = s.Collapse || o.Collapse
	setF(&s.Blur, o.Blur)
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
	if o.TextColor.IsSet() {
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
	if o.Invalid != nil {
		s.Invalid = o.Invalid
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
	// stateInvalid is set while the element's value is not valid
	// (Element.Invalid).
	stateInvalid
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

// radii returns the radii of the element's corners, in DIPs, from the
// top left clockwise: its Corners', or its Radius for each.
func (s *Style) radii() [4]float32 {
	if s.Corners.IsSet() {
		return s.Corners.Radii()
	}
	return [4]float32{s.Radius, s.Radius, s.Radius, s.Radius}
}

// hasStates reports whether the style changes with any of states.
func (s *Style) hasStates(states uint8) bool {
	return states&stateHover != 0 && s.Hover != nil ||
		states&statePressed != 0 && s.Pressed != nil ||
		states&(stateFocused|stateFocusVisible) != 0 && s.Focused != nil ||
		states&stateDisabled != 0 && s.Disabled != nil ||
		states&stateChecked != 0 && s.Checked != nil ||
		states&stateInvalid != 0 && s.Invalid != nil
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
	if states&stateInvalid != 0 && s.Invalid != nil {
		m = m.With(*s.Invalid)
	}
	m.Hover, m.Pressed, m.Focused, m.Disabled, m.Checked, m.Invalid = nil, nil, nil, nil, nil, nil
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
		a.GapX != b.GapX || a.GapY != b.GapY || a.Wrap != b.Wrap || a.AlignContent != b.AlignContent ||
		a.Columns != b.Columns || a.Rows != b.Rows || a.JustifyItems != b.JustifyItems ||
		a.JustifySelf != b.JustifySelf || a.ColumnStart != b.ColumnStart || a.RowStart != b.RowStart ||
		a.ColumnSpan != b.ColumnSpan || a.RowSpan != b.RowSpan ||
		a.NoShrink != b.NoShrink || a.Align != b.Align || a.Justify != b.Justify ||
		a.AlignSelf != b.AlignSelf || a.Position != b.Position || a.Top != b.Top ||
		a.Right != b.Right || a.Bottom != b.Bottom || a.Left != b.Left || a.Overflow != b.Overflow ||
		a.BorderWidth != b.BorderWidth || a.Collapse != b.Collapse {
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
		a.Shadow != b.Shadow || a.Opacity != b.Opacity || a.Cursor != b.Cursor || a.Pose != b.Pose ||
		a.Corners != b.Corners || a.Gradient != b.Gradient || a.BorderGradient != b.BorderGradient ||
		a.Shadows != b.Shadows || a.ClipInset != b.ClipInset ||
		a.BackfaceHidden != b.BackfaceHidden || a.Blur != b.Blur {
		d |= dirtyPaint
	}
	return d
}
