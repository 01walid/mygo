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
	// RoleToggleButton is a button that stays pressed, as a Toggle.
	RoleToggleButton = platform.RoleToggleButton
	RoleSplitter     = platform.RoleSplitter
	RoleToolbar      = platform.RoleToolbar
	RoleDisclosure   = platform.RoleDisclosure
	RoleNavigation   = platform.RoleNavigation
	RoleMeter        = platform.RoleMeter
	RoleStepper      = platform.RoleStepper
	RoleColorWell    = platform.RoleColorWell
	// RoleDeletion and RoleInsertion hold content removed from or added
	// to a document, as a diff's lines or a price struck out.
	RoleDeletion  = platform.RoleDeletion
	RoleInsertion = platform.RoleInsertion
)

// accessTree describes the window to assistive technology: the nodes
// that say something, in tree order.
func (e *engine) accessTree() *platform.AccessTree {
	t := &platform.AccessTree{Focus: uint64(e.focused)}
	if x := e.ext[e.focused]; x != nil {
		// The child it has assistive technology focus, as a calendar's day.
		if h, ok := x.rel.(activeHolder); ok {
			if id := h.activeNode(); id != 0 && e.shown(id) {
				t.Focus = uint64(id)
			}
		}
	}
	var walk func(id nodeID, parent int, off bool)
	walk = func(id nodeID, parent int, off bool) {
		n := e.n(id)
		if n.flags&(flagHidden|flagExiting) != 0 {
			return
		}
		// What is in a disabled element is too.
		off = off || n.flags&flagDisabled != 0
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
			if off {
				an.States |= platform.AccessDisabled
			}
			if n.state&stateChecked != 0 {
				an.States |= platform.AccessChecked
			}
			if x := e.ext[id]; x != nil {
				if d, ok := x.widget.(accessDescriber); ok {
					d.describe(&an)
				}
				if x.rel != nil {
					// What names, describes and invalidates it (form.go).
					x.rel.describe(&an)
				}
				if x.access != nil {
					e.handle(func() { x.access(&an) })
				}
			}
			t.Nodes = append(t.Nodes, an)
			at = len(t.Nodes) - 1
		}
		if x := e.ext[id]; x != nil && x.accessIn != nil {
			x.accessIn(t, at)
		}
		for c := n.first; c != 0; c = e.n(c).next {
			walk(c, at, off)
		}
	}
	// What a modal layer covers is not seen.
	start := 0
	if m := e.topModal(); m >= 0 {
		start = m
	} else {
		walk(e.root, -1, false)
	}
	for _, l := range e.layers[start:] {
		walk(l.root, -1, false)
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

// Key names the element for plugins/automation, whose clients find it by
// it (key=add) across runs, as they find the rows of For and of the
// collections by theirs. Keys are compared as JSON writes them.
func (el Element) Key(k any) Element {
	if id := el.node(); id != 0 {
		el.c.e.x(id).key = k
	}
	return el
}

// accessExpander is a widget whose element assistive technology expands
// and collapses, as a tree's row.
type accessExpander interface{ accessExpand(open bool) }

// accessEditor is a widget whose text assistive technology edits: a text
// input's editor, reached through this interface so that apps without
// one link none of it.
type accessEditor interface {
	// accessEdit selects (AccessSelectText), replaces (AccessSetValue) or
	// types (AccessInsertText) as ev asks.
	accessEdit(ev platform.SurfaceEvent)
}

// accessAction does what assistive technology, or plugins/automation,
// asked of a node, as the pointer or keyboard would.
func (e *engine) accessAction(ev platform.SurfaceEvent) {
	if ev.ID&linkNodeID != 0 && ev.ID&pageNodeID == 0 {
		// A link of a RichText.
		if spanLinkAction != nil {
			spanLinkAction(e, ev)
		}
		return
	}
	id := nodeID(ev.ID)
	if int(id) >= len(e.nodes) || id == 0 || e.n(id).flags&flagRemoved != 0 {
		return
	}
	n := e.n(id)
	if e.disabledIn(id, 0) {
		// What is unavailable takes the focus, is scrolled to and has its
		// text selected, but is neither pressed nor edited.
		switch ev.Action {
		case platform.AccessFocus, platform.AccessScrollIntoView, platform.AccessSelectText:
		default:
			return
		}
	}
	x := e.ext[id]
	var ed accessEditor
	if x != nil {
		ed, _ = x.widget.(accessEditor)
	}
	switch ev.Action {
	case platform.AccessFocus:
		e.setFocus(id, true)
		e.reveal(id)
	case platform.AccessScrollIntoView:
		e.reveal(id)
	case platform.AccessIncrement, platform.AccessDecrement:
		// Sliders step right and left, steppers up and down, as their keys
		// do while they have the focus.
		e.setFocus(id, true)
		up, down := KeyRight, KeyLeft
		if x != nil && x.role == platform.RoleStepper {
			up, down = KeyUp, KeyDown
		}
		k := up
		if ev.Action == platform.AccessDecrement {
			k = down
		}
		e.key(KeyEvent{Key: k})
	case platform.AccessExpand, platform.AccessCollapse:
		if x == nil {
			return
		}
		// What it tells of itself, as the tree does.
		an := platform.AccessNode{States: x.states}
		if d, ok := x.widget.(accessDescriber); ok {
			d.describe(&an)
		}
		if x.access != nil {
			e.handle(func() { x.access(&an) })
		}
		open := ev.Action == platform.AccessExpand
		if (an.States&platform.AccessExpanded != 0) == open {
			return
		}
		if ex, ok := x.widget.(accessExpander); ok {
			// A tree's row opens and closes its item, leaving the choice.
			e.handle(func() { ex.accessExpand(open) })
			return
		}
		if e.activate(id) || x.role != platform.RoleTreeItem {
			return
		}
		// A tree opens and closes its items by the arrows.
		e.setFocus(id, true)
		k := KeyLeft
		if open {
			k = KeyRight
		}
		e.key(KeyEvent{Key: k})
	case platform.AccessSelectText:
		if ed != nil {
			e.handle(func() { ed.accessEdit(ev) })
		}
	case platform.AccessSetValue, platform.AccessInsertText:
		if ed == nil {
			e.activate(id)
			return
		}
		e.setFocus(id, true)
		e.handle(func() { ed.accessEdit(ev) })
	default:
		if !e.activate(id) && n.flags&(flagFocusable|flagTextInput) != 0 {
			e.setFocus(id, true)
		}
	}
}
