package ui

import (
	"time"

	"github.com/egoist/mygo/internal/platform"
	"github.com/egoist/mygo/style"
)

// collapsibleLooks are the looks of the widgets of this file, under the app's, made
// as the first is.
type collapsibleLooks struct{ collapsibleTrigger, collapsiblePanel, accordionStyle, accordionTrigger, accordionPanel, accordionRule Style }

var collapsibleLooksMade *collapsibleLooks

// panelMotion opens and closes a panel, its room growing and shrinking
// over 200 ms, at once where the desktop asks for less motion.
var (
	panelMotion = &Transition{Animation: Animation{Duration: 200 * time.Millisecond, Ease: EaseOut}}
	collapsed   = &Style{Collapse: true}
)

func collapsibleLooksOf() *collapsibleLooks {
	return looks(&collapsibleLooksMade, func() *collapsibleLooks {
		return &collapsibleLooks{
			collapsibleTrigger: Style{Direction: style.Horizontal, Align: style.Center, Gap: 4, Padding: style.Pad(4, 8, 4, 2), Radius: 6,
				AlignSelf: style.Start, NoShrink: true, NoWrap: true, Hover: &Style{Background: style.Palette.SurfaceHover}},
			collapsiblePanel: Style{Padding: style.Pad(4, 0, 4, 22), Gap: 8, NoShrink: true,
				Transition: panelMotion, Enter: collapsed, Exit: collapsed},
			accordionStyle: Style{Radius: 6, BorderWidth: 1, BorderColor: style.Palette.Border, Overflow: style.Clip},
			accordionTrigger: Style{Direction: style.Horizontal, Align: style.Center, Gap: 8, Padding: style.Pad(10, 12), NoShrink: true,
				Hover: &Style{Background: style.Palette.SurfaceHover}},
			accordionPanel: Style{Padding: style.Pad(0, 12, 12, 12), Gap: 8, NoShrink: true,
				Transition: panelMotion, Enter: collapsed, Exit: collapsed},
			// accordionRule is the line between an accordion's sections.
			accordionRule: Style{Height: 1, Background: style.Palette.Border, NoShrink: true},
		}
	})
}

// disclosure is the trigger of a collapsible: whether it is open, and
// the accordion it is the header of a section of, 0 for none.
type disclosure struct {
	open *Signal[bool]
	acc  nodeID
}

func (d *disclosure) describe(n *platform.AccessNode) {
	if d.open.Peek() {
		n.States |= platform.AccessExpanded
	}
}

// disclosureTrigger makes the trigger of a collapsible open while open:
// a click opens and closes it, as do Enter and Space, and assistive
// technology sees a disclosure, expanded while open. down says the arrow
// points down when open, else up; it points right while closed.
func disclosureTrigger(c *Context, open *Signal[bool], acc nodeID, st Style, children func(arrow func())) Element {
	tr := disclosureBase(c, open, acc).baseStyle(st)
	tr.Children(func() {
		children(func() {
			arrow := c.add(kindBox).baseStyle(Style{Width: 12, Height: 12, NoShrink: true})
			arrow.Draw(func(p *Painter, r Rect) {
				dir := chevronRight
				if open.Peek() {
					dir = chevronDown
				}
				p.Icon(navIcon(c.e.along(arrow.id, dir)), r, style.Palette.TextMuted)
			})
			Effect(func() { open.Get(); arrow.Repaint() })
		})
	})
	return tr
}

// disclosureBase makes the trigger of a collapsible without a look.
func disclosureBase(c *Context, open *Signal[bool], acc nodeID) Element {
	e := c.e
	tr := c.add(kindBox).Focusable().Role(RoleDisclosure)
	id := tr.id
	e.x(id).widget = &disclosure{open: open, acc: acc}
	tr.OnClick(func() {
		if acc == 0 || !e.disabledIn(id, acc) {
			open.Set(!open.Peek())
		}
	})
	Effect(func() {
		open.Get()
		if e.n(id).flags&flagRemoved == 0 {
			e.mark(id, dirtyAccess)
		}
	})
	return tr
}

// CollapsibleParts are the parts of a collapsible without a look
// (CollapsibleBase, AccordionParts.Item): its Trigger, and its Panel.
type CollapsibleParts struct {
	// Trigger opens and closes it.
	Trigger Element
	open    *Signal[bool]
}

// CollapsibleBase returns a collapsible without a look, open while open
// is true: Trigger opens and closes it as a click, Enter or Space
// activates it, and assistive technology sees it as a disclosure,
// expanded while open; Panel shows what it makes while open. Collapsible
// is CollapsibleBase with the theme's look: an arrow beside a label.
//
//	co := ui.CollapsibleBase(open)
//	co.Trigger.Label("Details").Style(triggerStyle).Children(func() { ui.Text("Details") })
//	co.Panel(func(panel ui.Element) { ui.Text("…") })
func CollapsibleBase(open *Signal[bool]) *CollapsibleParts {
	c := cur()
	return &CollapsibleParts{Trigger: disclosureBase(c, open, 0), open: open}
}

// Panel shows a column while the collapsible is open, which fn gets, to
// style, and fills: its elements are made as it opens and go as it
// closes. Make it after Trigger, in the same parent.
func (p *CollapsibleParts) Panel(fn func(panel Element)) {
	Show(p.open, func() {
		panel := Column()
		panel.Children(func() { fn(panel) })
	})
}

// AccordionParts are the parts of an accordion without a look
// (AccordionBase): Root, the column of its sections, and the sections,
// which Item makes in it.
type AccordionParts struct {
	// Root holds the sections.
	Root Element
}

// AccordionBase returns an accordion without a look: Root is a column of
// sections, which Item makes in it, each a collapsible of its own. Up
// and Down move the focus between their triggers, as do Home and End,
// past those disabled. Accordion is AccordionBase with the theme's look.
func AccordionBase() *AccordionParts {
	return &AccordionParts{Root: accordionBase(cur())}
}

// Item makes a section of the accordion, open while open is true, in
// Root's children: its Trigger and its Panel, as CollapsibleBase's.
func (a *AccordionParts) Item(open *Signal[bool]) *CollapsibleParts {
	c := here()
	return &CollapsibleParts{Trigger: disclosureBase(c, open, a.Root.id), open: open}
}

// Collapsible returns a disclosure, as SwiftUI's DisclosureGroup: label
// beside an arrow, which a click opens and closes, as do Enter and Space,
// showing below it what fn makes while open is true. The panel's elements
// are made as it opens and go as it closes.
//
//	ui.Collapsible("Advanced", app.advanced, func() {
//		ui.Checkbox(app.verbose, "Verbose logging")
//	})
func Collapsible(label string, open *Signal[bool], fn func()) Element {
	c := cur()
	root := Column().baseStyle(Style{NoShrink: true})
	root.Children(func() {
		disclosureTrigger(c, open, 0, collapsibleLooksOf().collapsibleTrigger, func(arrow func()) {
			arrow()
			Text(label)
		}).Label(label)
		Show(open, func() { Column().baseStyle(collapsibleLooksOf().collapsiblePanel).Children(fn) })
	})
	return root
}

// accordionState is an accordion's: it is its element's widget, which
// its sections find.
type accordionState struct{ id nodeID }

// heads returns the headers of the accordion's sections shown, in order.
func (a *accordionState) heads(e *engine) []nodeID {
	var heads []nodeID
	e.eachShown(a.id, func(n nodeID) {
		if x := e.ext[n]; x != nil {
			if d, ok := x.widget.(*disclosure); ok && d.acc == a.id {
				heads = append(heads, n)
			}
		}
	})
	return heads
}

// Accordion returns sections, one above the other in a bordered box, that
// fn makes with AccordionItem. Each opens and closes on its own; Up and
// Down move the focus between their headers, as do Home and End, past
// those disabled.
//
//	ui.Accordion(func() {
//		ui.AccordionItem("General", app.general, func() { … })
//		ui.AccordionItem("Privacy", app.privacy, func() { … })
//	})
//
// For one section open at a time, close the others as one opens, in an
// Effect or in the handler that opens it.
func Accordion(fn func()) Element {
	el := accordionBase(cur()).baseStyle(collapsibleLooksOf().accordionStyle)
	el.Children(fn)
	return el
}

// accordionBase makes the column of an accordion's sections, which takes
// the keys moving between their headers.
func accordionBase(c *Context) Element {
	e := c.e
	el := Column()
	id := el.id
	acc := &accordionState{id: id}
	e.x(id).widget = acc
	el.OnKey(func(k KeyEvent) bool {
		if k.Mods != 0 {
			return false
		}
		heads := acc.heads(e)
		at := -1
		for i, h := range heads {
			if h == e.focused {
				at = i
			}
		}
		if at < 0 {
			return false
		}
		to, by := 0, 1
		switch k.Key {
		case KeyDown:
			to = at + 1
		case KeyUp:
			to, by = at-1, -1
		case KeyHome:
		case KeyEnd:
			to, by = len(heads)-1, -1
		default:
			return false
		}
		for ; to >= 0 && to < len(heads); to += by {
			if !e.disabledIn(heads[to], id) {
				e.setFocus(heads[to], true)
				e.reveal(heads[to])
				break
			}
		}
		return true
	})
	return el
}

// AccordionItem returns a section of an Accordion: a header showing
// title, which a click opens and closes, as do Enter and Space, and below
// it what fn makes while open is true. Disabled on the section disables
// its header.
func AccordionItem(title string, open *Signal[bool], fn func()) Element {
	c := cur()
	e := c.e
	acc, accID := widgetOf[*accordionState](e, c.parent)
	first := acc == nil || len(acc.heads(e)) == 0
	item := Column().baseStyle(Style{NoShrink: true, Disabled: &Style{Opacity: style.Frac(0.45)}})
	item.Children(func() {
		if !first {
			Box().baseStyle(collapsibleLooksOf().accordionRule)
		}
		disclosureTrigger(c, open, accID, collapsibleLooksOf().accordionTrigger, func(arrow func()) {
			Text(title).Style(Style{Grow: 1, FontWeight: style.Medium})
			arrow()
		}).Label(title)
		Show(open, func() { Column().baseStyle(collapsibleLooksOf().accordionPanel).Children(fn) })
	})
	return item
}
