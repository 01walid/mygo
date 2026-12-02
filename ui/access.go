package ui

import "github.com/egoist/mygo/internal/platform"

// AccessRole is what an element is to assistive technology.
type AccessRole = platform.AccessRole

// Roles.
const (
	RoleGroup     = platform.RoleGroup
	RoleText      = platform.RoleText
	RoleButton    = platform.RoleButton
	RoleLink      = platform.RoleLink
	RoleCheckBox  = platform.RoleCheckBox
	RoleSwitch    = platform.RoleSwitch
	RoleSlider    = platform.RoleSlider
	RoleProgress  = platform.RoleProgress
	RoleTextField = platform.RoleTextField
	RoleImage     = platform.RoleImage
	RoleList      = platform.RoleList
	RoleListItem  = platform.RoleListItem
	RoleScroll    = platform.RoleScroll
	RoleDialog    = platform.RoleDialog

	RoleAlertDialog      = platform.RoleAlertDialog
	RolePopup            = platform.RolePopup
	RoleTooltip          = platform.RoleTooltip
	RoleMenu             = platform.RoleMenu
	RoleMenuItem         = platform.RoleMenuItem
	RoleMenuItemCheckBox = platform.RoleMenuItemCheckBox
	RoleMenuItemRadio    = platform.RoleMenuItemRadio
	RoleMenuButton       = platform.RoleMenuButton
	RolePopUpButton      = platform.RolePopUpButton
	RoleComboBox         = platform.RoleComboBox
	RoleSeparator        = platform.RoleSeparator
	RoleStatus           = platform.RoleStatus
	RoleTable            = platform.RoleTable
	RoleRow              = platform.RoleRow
	RoleCell             = platform.RoleCell
	RoleColumnHeader     = platform.RoleColumnHeader
	RoleTree             = platform.RoleTree
	RoleTreeItem         = platform.RoleTreeItem
	RoleGrid             = platform.RoleGrid
	// The roles of navigation and structure.
	RoleTabList    = platform.RoleTabList
	RoleTab        = platform.RoleTab
	RoleTabPanel   = platform.RoleTabPanel
	RoleRadioGroup = platform.RoleRadioGroup
	RoleRadio      = platform.RoleRadio
	RoleSplitter   = platform.RoleSplitter
	RoleToolbar    = platform.RoleToolbar
	RoleDisclosure = platform.RoleDisclosure
	RoleNavigation = platform.RoleNavigation
	RoleMeter      = platform.RoleMeter
	RoleStepper    = platform.RoleStepper
	// RoleDeletion and RoleInsertion hold content removed from or added
	// to a document, as a diff's lines or a price struck out.
	RoleDeletion  = platform.RoleDeletion
	RoleInsertion = platform.RoleInsertion
)

// accessTree describes the window to assistive technology: the nodes
// that say something, in tree order.
func (e *engine) accessTree() *platform.AccessTree {
	t := &platform.AccessTree{Focus: uint64(e.focused)}
	var walk func(id nodeID, parent int)
	walk = func(id nodeID, parent int) {
		n := e.n(id)
		if n.flags&(flagHidden|flagExiting) != 0 {
			return
		}
		at := parent
		if n.kind != kindGroup && e.says(id) {
			an := platform.AccessNode{ID: uint64(id), Parent: parent, Bounds: rectF(e.absRect(id))}
			if x := e.ext[id]; x != nil {
				an.Role, an.Label, an.Value = x.role, x.label, x.value
				an.Min, an.Max, an.Now = x.min, x.max, x.now
				an.Description = x.desc
				an.PosInSet, an.SetSize, an.Level = x.posInSet, x.setSize, x.level
				an.States |= x.states
			}
			if n.kind == kindText {
				// A text is read as text unless given a role, as a cell
				// or an alert.
				if an.Role == platform.RoleGroup {
					an.Role = platform.RoleText
				}
				if an.Label == "" {
					an.Label = e.texts[id]
				}
			}
			if n.flags&flagFocusable != 0 {
				an.States |= platform.AccessFocusable
			}
			if n.flags&flagDisabled != 0 {
				an.States |= platform.AccessDisabled
			}
			if n.state&stateChecked != 0 {
				an.States |= platform.AccessChecked
			}
			if x := e.ext[id]; x != nil {
				if d, ok := x.widget.(accessDescriber); ok {
					d.describe(&an)
				}
				if x.access != nil {
					handle(func() { x.access(&an) })
				}
			}
			t.Nodes = append(t.Nodes, an)
			at = len(t.Nodes) - 1
		}
		if x := e.ext[id]; x != nil && x.accessIn != nil {
			x.accessIn(t, at)
		}
		for c := n.first; c != 0; c = e.n(c).next {
			walk(c, at)
		}
	}
	// What a modal layer covers is not seen.
	start := 0
	if m := e.topModal(); m >= 0 {
		start = m
	} else {
		walk(e.root, -1)
	}
	for _, l := range e.layers[start:] {
		walk(l.root, -1)
	}
	return t
}

// says reports whether a node has something to tell assistive
// technology: a role, a name, a text or the focus.
func (e *engine) says(id nodeID) bool {
	n := e.n(id)
	if n.kind == kindText || n.flags&(flagFocusable|flagClickable) != 0 {
		return true
	}
	x := e.ext[id]
	return x != nil && (x.role != 0 || x.label != "")
}

func rectF(r Rect) platform.RectF {
	return platform.RectF{X: float64(r.X), Y: float64(r.Y), W: float64(r.W), H: float64(r.H)}
}

// accessAction does what assistive technology asked of a node, as the
// pointer or keyboard would.
func (e *engine) accessAction(id uint64, a platform.AccessActionKind) {
	n := nodeID(id)
	if int(n) >= len(e.nodes) || n == 0 || e.n(n).flags&flagRemoved != 0 {
		return
	}
	switch a {
	case platform.AccessFocus:
		e.setFocus(n, true)
	default:
		e.activate(n)
	}
}
