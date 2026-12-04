//go:build linux && !android && (amd64 || arm64)

package linux

import (
	"unicode/utf8"

	"github.com/egoist/mygo/internal/platform"
	"github.com/egoist/mygo/transfer"
)

// Hooks for tests of native UI with input methods, file drops and
// assistive technology.

var (
	gSignalEmitString             func(obj ptr, signal *byte, s *byte)
	gtkIMMulticontextGetContextID func(im ptr) ptr
	gtkIMMulticontextSetContextID func(im ptr, id *byte)
)

func surfaceByHandle(handle uintptr) *surface {
	if w := windowByHandle(handle); w != nil {
		return w.surface
	}
	return nil
}

// TestSurrounding returns the text around the caret that input methods get
// from a window showing native UI, and the caret's offset in runes. GTK's
// own input method reads it back: others, as fcitx5's, keep it to
// themselves, so the window's input switches to GTK's.
func TestSurrounding(handle uintptr) (text string, caret int, ok bool) {
	s := surfaceByHandle(handle)
	if s == nil {
		return "", 0, false
	}
	if gtkIMMulticontextSetContextID == nil {
		mustBind(libGTK, &gtkIMMulticontextGetContextID, "gtk_im_multicontext_get_context_id")
		mustBind(libGTK, &gtkIMMulticontextSetContextID, "gtk_im_multicontext_set_context_id")
	}
	const simple = "gtk-im-context-simple"
	if goStr(gtkIMMulticontextGetContextID(s.im)) != simple {
		gtkIMMulticontextSetContextID(s.im, cs(simple))
	}
	var p ptr
	var cursor int32
	if !gtkIMContextGetSurrounding(s.im, &p, &cursor) {
		return "", 0, true
	}
	text = takeStr(p)
	return text, utf8.RuneCountInString(text[:max(0, min(int(cursor), len(text)))]), true
}

// TestComposeOver does what an input method that edits typed text does:
// it deletes length runes from offset from of the text around the caret
// unless from is -1, then composes text with the caret at caret, or
// commits it.
func TestComposeOver(handle uintptr, text string, caret int, commit bool, from, length int) bool {
	s := surfaceByHandle(handle)
	if s == nil {
		return false
	}
	if from >= 0 {
		_, cursor, _ := TestSurrounding(handle)
		gtkIMContextDeleteSurrounding(s.im, int32(from-cursor), int32(length))
	}
	if commit {
		if gSignalEmitString == nil {
			mustBind(libGObject, &gSignalEmitString, "g_signal_emit_by_name")
		}
		gSignalEmitString(s.im, cs("commit"), cs(text))
	} else {
		// Input methods compose in contexts out of the test's reach: send
		// what the preedit-changed signal would.
		s.send(platform.SurfaceEvent{Kind: platform.TextComposition, Text: text, Caret: caret})
	}
	return true
}

// TestDropFiles drags files to (x, y) of a window showing native UI and
// drops them there, as GTK tells it, and reports whether the content took
// them over there and when dropped.
func TestDropFiles(handle uintptr, x, y float64, paths []string) (over, dropped bool) {
	s := surfaceByHandle(handle)
	if s == nil {
		return false, false
	}
	over = s.fileDragOver(x, y)
	s.send(platform.SurfaceEvent{Kind: platform.FileDragLeave})
	return over, s.dropFiles(x, y, paths)
}

// TestMoveSurfacePointer sends real XTEST motion to the surface, including
// during GTK's native drag tracker. It is unavailable outside X11.
func TestMoveSurfacePointer(handle uintptr, x, y float64) bool {
	s := surfaceByHandle(handle)
	if s == nil {
		return false
	}
	sx, sy, ok := onScreen(s.w, s.w.contentWidget(), x, y)
	return ok && TestMovePointer(sx, sy)
}

func TestDataDragReady(handle uintptr) bool {
	s := surfaceByHandle(handle)
	return s != nil && s.lastPointer != 0
}

// TestStartSerializedDrag simulates another application: the source uses
// GTK's production providers with no token in MyGo's local registry.
func TestStartSerializedDrag(handle uintptr, d transfer.Data, ops transfer.Operation, done func(transfer.Result)) bool {
	s := surfaceByHandle(handle)
	if s == nil || s.lastPointer == 0 {
		return false
	}
	s.StartDataDrag(platform.DragRequest{Data: d.Snapshot(), Operations: ops, X: 30, Y: 30, Done: done})
	return true
}
func TestCancelDataDrag(handle uintptr) {
	if s := surfaceByHandle(handle); s != nil {
		s.CancelDataDrag()
	}
}

func TestDataDragResources() int { return len(dragSources) }

// TestAccessNode is an element of native UI as assistive technology reads
// it through ATK: the name of its role, its name, its value, and its
// description.
type TestAccessNode struct {
	Role, Label, Value, Description string
	// Busy, Active, Selectable, Selected, Multiselectable, Focused and
	// SupportsAutocompletion are its ATK states of those names,
	// Attributes its object attributes, and Selection whether it
	// implements AtkSelection.
	Busy, Active, Selectable, Selected, Multiselectable, Focused bool
	SupportsAutocompletion, Selection                            bool
	Attributes                                                   map[string]string
}

// The accessibility of native UI is not wired to GTK 4's GtkAccessible
// yet: assistive technology reads nothing of it, and the hooks report
// that.

// TestAccessibility returns the elements of a window's native UI as
// assistive technology reads them, and false: there are none yet.
func TestAccessibility(handle uintptr) ([]TestAccessNode, bool) { return nil, false }

// TestAccessibilityPerform does an action of the element labeled label.
func TestAccessibilityPerform(handle uintptr, label, action, value string) bool { return false }

// TestAccessibilityEnabled reports whether the element labeled label is
// enabled and focusable.
func TestAccessibilityEnabled(handle uintptr, label string) (enabled, focusable, ok bool) {
	return false, false, false
}

// TestAccessStatesAndRelations returns the states and the relations of
// the element labeled label.
func TestAccessStatesAndRelations(handle uintptr, label string) (states []string, relations map[string][]string, ok bool) {
	return nil, nil, false
}
