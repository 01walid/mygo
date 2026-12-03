//go:build !mygo_noinspector

package ui

import (
	"errors"
	"fmt"
	"math"
	"reflect"
	"strconv"
	"strings"

	"github.com/egoist/mygo/style"
)

// The values of a Style's fields as the inspector writes them, in Go, and
// reads them back as they are typed into its Styles tab. Everything that
// names the package of the values is here: they are written qualified by
// valuePkg (lengths, colors, alignments, the palette's tokens…), package
// style as apps import it, and Style itself by stylePkg. The parser takes
// either qualifier.

const (
	// stylePkg qualifies Style; valuePkg the values of its fields.
	stylePkg = "ui."
	valuePkg = "s."
)

// valueQualifiers are the package names typed values may start with.
var valueQualifiers = []string{"ui", "style", "s"}

// fmtNum formats a number: whole, or with up to 2 decimals.
func fmtNum(v float32) string {
	if v == float32(math.Round(float64(v))) {
		return strconv.Itoa(int(v))
	}
	s := strconv.FormatFloat(float64(v), 'f', 2, 32)
	return strings.TrimRight(strings.TrimRight(s, "0"), ".")
}

func fmtLength(l style.Length) string {
	switch {
	case l == style.Fill:
		return valuePkg + "Fill"
	case l == style.Auto:
		return valuePkg + "Auto"
	case l == style.Px(0):
		return valuePkg + "Px(0)"
	}
	if p, ok := l.Percent(); ok {
		return valuePkg + "Percent(" + fmtNum(p) + ")"
	}
	return fmtNum(float32(l))
}

func fmtEdges(e style.Edges) string {
	switch {
	case e.Top == e.Right && e.Right == e.Bottom && e.Bottom == e.Left:
		return valuePkg + "Pad(" + fmtNum(e.Top) + ")"
	case e.Top == e.Bottom && e.Left == e.Right:
		return valuePkg + "Pad(" + fmtNum(e.Top) + ", " + fmtNum(e.Right) + ")"
	}
	return valuePkg + "Pad(" + fmtNum(e.Top) + ", " + fmtNum(e.Right) + ", " + fmtNum(e.Bottom) + ", " + fmtNum(e.Left) + ")"
}

// paletteNames are the names of Palette's colors, by token.
var paletteNames = [...]string{"", "Background", "Surface", "SurfaceHover", "SurfacePressed", "Border", "Text",
	"TextMuted", "Accent", "AccentHover", "AccentPressed", "AccentText", "Danger", "Warning", "Success",
	"Selection", "Focus", "Scrollbar"}

func fmtColor(c style.Color) string {
	switch {
	case c.Token() != 0 && c.Token() < len(paletteNames):
		s := valuePkg + "Palette." + paletteNames[c.Token()]
		if c.A != 255 {
			s += ".Alpha(" + fmtNum(float32(c.A)/255) + ")"
		}
		return s
	case isPair(c):
		light, dark, _ := c.Pair()
		s := valuePkg + "LightDark(" + fmtColor(light) + ", " + fmtColor(dark) + ")"
		if c.A != 255 {
			s += ".Alpha(" + fmtNum(float32(c.A)/255) + ")"
		}
		return s
	case c == style.Transparent:
		return valuePkg + "Transparent"
	case c.A == 255:
		return fmt.Sprintf(valuePkg+`Hex("#%02x%02x%02x")`, c.R, c.G, c.B)
	}
	return fmt.Sprintf(valuePkg+`Hex("#%02x%02x%02x%02x")`, c.R, c.G, c.B, c.A)
}

func isPair(c style.Color) bool { _, _, ok := c.Pair(); return ok }

func fmtFraction(f style.Fraction) string {
	v, _ := f.Value()
	return valuePkg + "Frac(" + fmtNum(v) + ")"
}

func fmtWeight(w style.Weight) string {
	if i := indexOf(weightValues[:], w); i >= 0 {
		return valuePkg + weightNames[i]
	}
	return valuePkg + "Weight(" + strconv.Itoa(int(w)) + ")"
}

func fmtShadow(s style.Shadow) string {
	var parts []string
	add := func(name string, v float32) {
		if v != 0 {
			parts = append(parts, name+": "+fmtNum(v))
		}
	}
	add("X", s.X)
	add("Y", s.Y)
	add("Blur", s.Blur)
	add("Spread", s.Spread)
	if s.Color.IsSet() {
		parts = append(parts, "Color: "+fmtColor(s.Color))
	}
	return valuePkg + "Shadow{" + strings.Join(parts, ", ") + "}"
}

func fmtPose(p style.Pose) string {
	var parts []string
	add := func(name string, v float32) {
		if v != 0 {
			parts = append(parts, name+": "+fmtNum(v))
		}
	}
	add("X", p.X)
	add("Y", p.Y)
	add("XPercent", p.XPercent)
	add("YPercent", p.YPercent)
	add("Scale", p.Scale)
	add("Rotate", p.Rotate)
	if _, ok := p.OriginX.Value(); ok {
		parts = append(parts, "OriginX: "+fmtFraction(p.OriginX))
	}
	if _, ok := p.OriginY.Value(); ok {
		parts = append(parts, "OriginY: "+fmtFraction(p.OriginY))
	}
	return valuePkg + "Pose{" + strings.Join(parts, ", ") + "}"
}

func fmtTrack(t style.Track) string {
	kind, v, mn, mc := t.Spec()
	var b string
	switch kind {
	case style.TrackFixed:
		b = valuePkg + "Fixed(" + fmtNum(v) + ")"
	case style.TrackFr:
		b = valuePkg + "Fr(" + fmtNum(v) + ")"
	default:
		b = valuePkg + "FitContent()"
	}
	if mn != 0 {
		b += ".Min(" + fmtNum(mn) + ")"
	}
	if mc {
		b += ".MinContent()"
	}
	return b
}

func fmtTracks(l style.TrackList) string {
	n := l.Len()
	same := n > 1
	for i := 1; i < n && same; i++ {
		same = l.At(i) == l.At(0)
	}
	if same {
		return valuePkg + "Repeat(" + strconv.Itoa(n) + ", " + fmtTrack(l.At(0)) + ")"
	}
	parts := make([]string, n)
	for i := range n {
		parts[i] = fmtTrack(l.At(i))
	}
	return valuePkg + "Tracks(" + strings.Join(parts, ", ") + ")"
}

// The names of the values of the enumerations, from their value 1.
var (
	directionNames = []string{"Vertical", "Horizontal"}
	alignNames     = []string{"Start", "Center", "End", "Stretch", "SpaceBetween", "SpaceAround", "SpaceEvenly"}
	positionNames  = []string{"Relative", "Absolute"}
	overflowNames  = []string{"Visible", "Clip", "Scroll", "ScrollX", "ScrollBoth"}
	weightNames    = [...]string{"Thin", "Light", "Regular", "Medium", "Semibold", "Bold", "Black"}
	weightValues   = [...]style.Weight{style.Thin, style.Light, style.Regular, style.Medium, style.Semibold, style.Bold, style.Black}
)

// cursorNames names the cursors by value.
var cursorNames = map[style.Cursor]string{
	style.CursorDefault: "CursorDefault", style.CursorPointer: "CursorPointer", style.CursorText: "CursorText",
	style.CursorMove: "CursorMove", style.CursorResizeEW: "CursorResizeEW", style.CursorResizeNS: "CursorResizeNS",
	style.CursorResizeNWSE: "CursorResizeNWSE", style.CursorResizeNESW: "CursorResizeNESW",
	style.CursorNotAllowed: "CursorNotAllowed", style.CursorCrosshair: "CursorCrosshair", style.CursorGrab: "CursorGrab",
	style.CursorGrabbing: "CursorGrabbing", style.CursorResizeN: "CursorResizeN", style.CursorResizeE: "CursorResizeE",
	style.CursorResizeS: "CursorResizeS", style.CursorResizeW: "CursorResizeW",
}

func fmtEnum(v uint8, names []string) string {
	if v >= 1 && int(v) <= len(names) {
		return valuePkg + names[v-1]
	}
	return strconv.Itoa(int(v))
}

func fmtCursor(c style.Cursor) string {
	if n, ok := cursorNames[c]; ok {
		return valuePkg + n
	}
	return valuePkg + "Cursor(" + strconv.Itoa(int(c)) + ")"
}

func indexOf[T comparable](s []T, v T) int {
	for i, x := range s {
		if x == v {
			return i
		}
	}
	return -1
}

// valExpr is a value as typed: a number (with % or px), a string, a #hex
// color, or a name (its package dropped) with arguments when it is a
// call, and calls of methods after it (.Alpha(0.5)).
type valExpr struct {
	num            float64
	isNum, percent bool
	str            string
	isStr          bool
	name           string
	call           bool
	args           []valExpr
	methods        []valExpr
}

var errValue = errors.New("not a value of this field")

// parseValues parses what was typed: one value, or several separated by
// spaces or commas (padding's 8 16).
func parseValues(s string) ([]valExpr, error) {
	p := valParser{s: strings.TrimSpace(s)}
	var out []valExpr
	for {
		p.space()
		if p.i >= len(p.s) {
			break
		}
		x, err := p.expr()
		if err != nil {
			return nil, err
		}
		out = append(out, x)
		p.space()
		if p.i < len(p.s) && p.s[p.i] == ',' {
			p.i++
		}
	}
	if len(out) == 0 {
		return nil, errValue
	}
	return out, nil
}

type valParser struct {
	s string
	i int
}

func (p *valParser) space() {
	for p.i < len(p.s) && (p.s[p.i] == ' ' || p.s[p.i] == '\t') {
		p.i++
	}
}

func (p *valParser) expr() (valExpr, error) {
	p.space()
	if p.i >= len(p.s) {
		return valExpr{}, errValue
	}
	c := p.s[p.i]
	switch {
	case c == '"' || c == '`':
		end := strings.IndexByte(p.s[p.i+1:], c)
		if end < 0 {
			return valExpr{}, errValue
		}
		raw := p.s[p.i : p.i+end+2]
		p.i += end + 2
		str, err := strconv.Unquote(raw)
		if err != nil {
			return valExpr{}, errValue
		}
		return valExpr{str: str, isStr: true}, nil
	case c == '#':
		j := p.i + 1
		for j < len(p.s) && isHex(p.s[j]) {
			j++
		}
		x := valExpr{str: p.s[p.i:j], isStr: true}
		p.i = j
		return x, nil
	case c == '-' || c == '+' || c == '.' || '0' <= c && c <= '9':
		j := p.i + 1
		for j < len(p.s) && (p.s[j] == '.' || '0' <= p.s[j] && p.s[j] <= '9') {
			j++
		}
		v, err := strconv.ParseFloat(p.s[p.i:j], 64)
		if err != nil {
			return valExpr{}, errValue
		}
		p.i = j
		x := valExpr{num: v, isNum: true}
		switch {
		case strings.HasPrefix(p.s[p.i:], "%"):
			p.i++
			x.percent = true
		case strings.HasPrefix(p.s[p.i:], "px"):
			p.i += 2
		}
		return x, nil
	case isIdent(c):
		var name strings.Builder
		for {
			j := p.i
			for j < len(p.s) && (isIdent(p.s[j]) || '0' <= p.s[j] && p.s[j] <= '9') {
				j++
			}
			name.WriteString(p.s[p.i:j])
			p.i = j
			// A dot followed by a name goes on with it, unless what
			// follows is a call of a method on a value already named.
			if p.i+1 < len(p.s) && p.s[p.i] == '.' && isIdent(p.s[p.i+1]) {
				name.WriteByte('.')
				p.i++
				continue
			}
			break
		}
		x := valExpr{name: unqualify(name.String())}
		if p.i < len(p.s) && p.s[p.i] == '(' {
			args, err := p.args()
			if err != nil {
				return valExpr{}, err
			}
			x.call, x.args = true, args
		}
		// Methods: Palette.Accent.Alpha(0.5) was read as one name; split
		// the last part off when it is called.
		if x.call {
			if i := strings.LastIndexByte(x.name, '.'); i > 0 {
				recv := x.name[:i]
				m := valExpr{name: x.name[i+1:], call: true, args: x.args}
				x = valExpr{name: recv, methods: []valExpr{m}}
			}
		}
		for p.i+1 < len(p.s) && p.s[p.i] == '.' {
			p.i++
			j := p.i
			for j < len(p.s) && isIdent(p.s[j]) {
				j++
			}
			m := valExpr{name: p.s[p.i:j], call: true}
			p.i = j
			args, err := p.args()
			if err != nil {
				return valExpr{}, err
			}
			m.args = args
			x.methods = append(x.methods, m)
		}
		return x, nil
	}
	return valExpr{}, errValue
}

func (p *valParser) args() ([]valExpr, error) {
	if p.i >= len(p.s) || p.s[p.i] != '(' {
		return nil, errValue
	}
	p.i++
	var args []valExpr
	for {
		p.space()
		if p.i < len(p.s) && p.s[p.i] == ')' {
			p.i++
			return args, nil
		}
		a, err := p.expr()
		if err != nil {
			return nil, err
		}
		args = append(args, a)
		p.space()
		if p.i < len(p.s) && p.s[p.i] == ',' {
			p.i++
		} else if p.i >= len(p.s) || p.s[p.i] != ')' {
			return nil, errValue
		}
	}
}

func isIdent(c byte) bool { return c == '_' || 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' }

func isHex(c byte) bool {
	return '0' <= c && c <= '9' || 'a' <= c && c <= 'f' || 'A' <= c && c <= 'F'
}

// unqualify drops the package a name starts with.
func unqualify(s string) string {
	if i := strings.IndexByte(s, '.'); i > 0 && indexOf(valueQualifiers, s[:i]) >= 0 {
		return s[i+1:]
	}
	return s
}

// one returns the single value typed.
func one(xs []valExpr) (valExpr, error) {
	if len(xs) != 1 {
		return valExpr{}, errValue
	}
	return xs[0], nil
}

func toNum(x valExpr) (float32, error) {
	if !x.isNum || x.percent {
		return 0, errValue
	}
	return float32(x.num), nil
}

func toLength(x valExpr) (style.Length, error) {
	switch {
	case x.isNum && x.percent:
		return style.Percent(float32(x.num)), nil
	case x.isNum:
		return style.Px(float32(x.num)), nil
	case strings.EqualFold(x.name, "Fill") && !x.call:
		return style.Fill, nil
	case strings.EqualFold(x.name, "Auto") && !x.call:
		return style.Auto, nil
	case x.call && len(x.args) == 1 && strings.EqualFold(x.name, "Px"):
		v, err := toNum(x.args[0])
		return style.Px(v), err
	case x.call && len(x.args) == 1 && strings.EqualFold(x.name, "Percent"):
		v, err := toNum(x.args[0])
		return style.Percent(v), err
	}
	return 0, errValue
}

func toEdges(xs []valExpr) (style.Edges, error) {
	if len(xs) == 1 && xs[0].call && strings.EqualFold(xs[0].name, "Pad") {
		xs = xs[0].args
	}
	var v []float32
	for _, x := range xs {
		n, err := toNum(x)
		if err != nil {
			return style.Edges{}, err
		}
		v = append(v, n)
	}
	if len(v) != 1 && len(v) != 2 && len(v) != 4 {
		return style.Edges{}, errValue
	}
	return style.Pad(v...), nil
}

func toFraction(x valExpr) (style.Fraction, error) {
	if x.call && strings.EqualFold(x.name, "Frac") && len(x.args) == 1 {
		x = x.args[0]
	}
	if x.isNum && x.percent {
		return style.Frac(float32(x.num) / 100), nil
	}
	v, err := toNum(x)
	return style.Frac(v), err
}

func toColor(x valExpr) (style.Color, error) {
	c, err := toColorBase(x)
	if err != nil {
		return c, err
	}
	for _, m := range x.methods {
		if !strings.EqualFold(m.name, "Alpha") || len(m.args) != 1 {
			return style.Color{}, errValue
		}
		a, err := toNum(m.args[0])
		if err != nil {
			return style.Color{}, err
		}
		c = c.Alpha(a)
	}
	return c, nil
}

func toColorBase(x valExpr) (style.Color, error) {
	switch {
	case x.isStr:
		return style.ParseHex(x.str)
	case !x.call && strings.HasPrefix(x.name, "Palette."):
		if i := indexOf(paletteNames[1:], x.name[len("Palette."):]); i >= 0 {
			return reflect.ValueOf(style.Palette).Field(i).Interface().(style.Color), nil
		}
	case !x.call && strings.EqualFold(x.name, "Transparent"):
		return style.Transparent, nil
	case x.call && strings.EqualFold(x.name, "Hex") && len(x.args) == 1 && x.args[0].isStr:
		return style.ParseHex(x.args[0].str)
	case x.call && (strings.EqualFold(x.name, "RGB") && len(x.args) == 3 || strings.EqualFold(x.name, "RGBA") && len(x.args) == 4):
		var v [4]float32
		v[3] = 1
		for i, a := range x.args {
			n, err := toNum(a)
			if err != nil {
				return style.Color{}, err
			}
			v[i] = n
		}
		b := func(f float32) uint8 { return uint8(max(0, min(f, 255))) }
		return style.RGBA(b(v[0]), b(v[1]), b(v[2]), v[3]), nil
	case x.call && strings.EqualFold(x.name, "LightDark") && len(x.args) == 2:
		l, err := toColor(x.args[0])
		if err != nil {
			return style.Color{}, err
		}
		d, err := toColor(x.args[1])
		if err != nil {
			return style.Color{}, err
		}
		return style.LightDark(l, d), nil
	}
	return style.Color{}, errValue
}

func toEnum(x valExpr, names []string) (uint8, error) {
	if x.isNum {
		if n := int(x.num); n >= 1 && n <= len(names) {
			return uint8(n), nil
		}
		return 0, errValue
	}
	for i, n := range names {
		if !x.call && strings.EqualFold(n, x.name) {
			return uint8(i + 1), nil
		}
	}
	return 0, errValue
}

func toWeight(x valExpr) (style.Weight, error) {
	if x.call && strings.EqualFold(x.name, "Weight") && len(x.args) == 1 {
		x = x.args[0]
	}
	if x.isNum {
		return style.Weight(x.num), nil
	}
	if i := indexOf(weightNames[:], x.name); i >= 0 && !x.call {
		return weightValues[i], nil
	}
	return 0, errValue
}

func toCursor(x valExpr) (style.Cursor, error) {
	for c, n := range cursorNames {
		if !x.call && (strings.EqualFold(n, x.name) || strings.EqualFold("Cursor"+x.name, n)) {
			return c, nil
		}
	}
	return 0, errValue
}

func toBool(x valExpr) (bool, error) {
	switch {
	case !x.call && x.name == "true":
		return true, nil
	case !x.call && x.name == "false":
		return false, nil
	}
	return false, errValue
}

func toString(xs []valExpr, raw string) string {
	if len(xs) == 1 && xs[0].isStr {
		return xs[0].str
	}
	return strings.TrimSpace(raw)
}

func toTrack(x valExpr) (style.Track, error) {
	var t style.Track
	switch {
	case !x.call:
		return t, errValue
	case strings.EqualFold(x.name, "FitContent") && len(x.args) == 0:
		t = style.FitContent()
	case len(x.args) != 1:
		return t, errValue
	case strings.EqualFold(x.name, "Fixed"), strings.EqualFold(x.name, "Fr"):
		v, err := toNum(x.args[0])
		if err != nil {
			return t, err
		}
		if t = style.Fixed(v); strings.EqualFold(x.name, "Fr") {
			t = style.Fr(v)
		}
	default:
		return t, errValue
	}
	for _, m := range x.methods {
		switch {
		case strings.EqualFold(m.name, "Min") && len(m.args) == 1:
			v, err := toNum(m.args[0])
			if err != nil {
				return t, err
			}
			t = t.Min(v)
		case strings.EqualFold(m.name, "MinContent") && len(m.args) == 0:
			t = t.MinContent()
		default:
			return t, errValue
		}
	}
	return t, nil
}

func toTracks(x valExpr) (style.TrackList, error) {
	switch {
	case x.call && strings.EqualFold(x.name, "Repeat") && len(x.args) == 2:
		n, err := toNum(x.args[0])
		if err != nil || n < 1 {
			return style.TrackList{}, errValue
		}
		t, err := toTrack(x.args[1])
		return style.Repeat(int(n), t), err
	case x.call && strings.EqualFold(x.name, "Tracks") && len(x.args) > 0:
		ts := make([]style.Track, len(x.args))
		for i, a := range x.args {
			var err error
			if ts[i], err = toTrack(a); err != nil {
				return style.TrackList{}, err
			}
		}
		return style.Tracks(ts...), nil
	}
	return style.TrackList{}, errValue
}
