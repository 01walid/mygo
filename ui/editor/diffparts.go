package editor

import (
	"github.com/egoist/mygo/ui"
)

// The parts of a diff viewer around its lines, as Pierre's diffs render
// them: the separators of unchanged lines and of a patch's hunks, the
// actions on a change, and the button on the gutter. The viewer places
// each, and a render function of the DiffState styles and fills it
// (RenderSeparator and the others), else the viewer's own look
// (DefaultSeparator and the others).

// DiffSeparator is a separator of a diff, as RenderSeparator builds it:
// unchanged lines collapsed between changes, which it expands, or the
// header of a patch's hunk.
type DiffSeparator struct {
	// Lines is how many unchanged lines it collapses, 0 for a header.
	Lines int
	// Step is how many lines ExpandUp and ExpandDown show, the
	// DiffState's ExpansionLines.
	Step int
	// First and Last report that it is before the first change, or after
	// the last, which expand one way only: up toward the change, or down
	// from it.
	First, Last bool
	// Header is the header of a patch's hunk (SetPatch), as
	// "@@ -12,7 +12,8 @@ func main", for a separator of no lines.
	Header string

	d     *DiffState
	a     int // the old line its gap starts at
	theme *Theme
	font  Font
	// oldWidth is the old side's width in a split view, which a header's
	// text keeps to, as the separator spans the new side too; 0 in a
	// unified view.
	oldWidth float32
}

// ExpandUp shows Step more of its lines, those right above the change
// below it; ExpandDown those right below the change above it; ExpandAll
// all of them.
func (s *DiffSeparator) ExpandUp()   { s.d.expand(s.a, -1, false) }
func (s *DiffSeparator) ExpandDown() { s.d.expand(s.a, 1, false) }
func (s *DiffSeparator) ExpandAll()  { s.d.expand(s.a, 1, true) }

// Font is the viewer's font, and Theme its colors.
func (s *DiffSeparator) Font() Font    { return s.font }
func (s *DiffSeparator) Theme() *Theme { return s.theme }

// DefaultSeparator builds the viewer's own separator into sep, as
// Pierre's: a bar with chevrons expanding the lines up and down, or all
// of them when they are few, and "N unmodified lines", which expands them
// all; or a hunk's header. Shift expands all the lines from any button.
func DefaultSeparator(c *ui.Context, sep ui.Element, s *DiffSeparator) {
}

// buildSeparators places the separators in view across the viewer, both
// sides of a split one, over the room the lines leave them, and builds
// them.
func (d *DiffState) buildSeparators(c *ui.Context, ct *Theme) {
}

// DiffHunkActions are the actions on a change of a diff, as
// RenderHunkActions builds them: reverting it, or keeping it.
type DiffHunkActions struct {
	// Index is the change's, in Hunks, and Hunk the change.
	Index int
	Hunk  DiffHunk

	d *DiffState
}

// Revert puts the change's old lines back in New; Keep makes its new
// lines Old's, so that it is no longer a change.
func (a *DiffHunkActions) Revert() { a.d.Revert(a.Index) }
func (a *DiffHunkActions) Keep()   { a.d.Accept(a.Index) }

// DefaultHunkActions builds the viewer's own actions into bar: Revert and
// Keep buttons.
func DefaultHunkActions(c *ui.Context, bar ui.Element, a *DiffHunkActions) {
}

// DefaultGutterButton builds the viewer's own gutter button into btn: a
// + on the accent color.
func DefaultGutterButton(c *ui.Context, btn ui.Element, r DiffLineRange) {
}
