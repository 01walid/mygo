package ui

import (
	"bytes"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
)

// A caret the app moves, or a value it replaces, in a text input with the
// keyboard shows for a whole blink, as a move by the keys does.
func TestCaretShowsAfterTheAppMovesIt(t *testing.T) {
	for _, change := range []string{"set text selection", "replace text"} {
		t.Run(change, func(t *testing.T) {
			for _, area := range []bool{false, true} {
				for _, wait := range []time.Duration{blinkInterval - 40*time.Millisecond, blinkInterval * 3 / 2} {
					v := NewSignal("hello")
					var setSel func(a, b int)
					tt := NewTester(func() {
						if area {
							in := TextArea(v)
							setSel = func(a, b int) { in.SetTextSelection(a, b) }
							in.Label("input").Style(Style{Width: 200, Height: 40}).AutoFocus()
						} else {
							in := TextInput(v)
							setSel = func(a, b int) { in.SetTextSelection(a, b) }
							in.Label("input").Style(Style{Width: 200, Height: 40}).AutoFocus()
						}
					}, 300, 100)
					tt.Frame()
					id := tt.find("input")
					tt.Advance(wait)
					tt.e.handle(func() {
						if change == "set text selection" {
							setSel(2, 2)
						} else {
							v.Set("xello")
						}
					})
					tt.Frame()
					if !tt.e.caretShown(id) {
						t.Fatalf("area %v, %v after the first frame: no caret after the app moved it", area, wait)
					}
					tt.Advance(blinkInterval - 40*time.Millisecond)
					if !tt.e.caretShown(id) {
						t.Fatalf("area %v, %v after the first frame: the caret blinks off before a whole blink", area, wait)
					}
					tt.Advance(40 * time.Millisecond)
					if tt.e.caretShown(id) {
						t.Fatalf("area %v, %v after the first frame: the caret does not blink off after a whole blink", area, wait)
					}
				}
			}
		})
	}
}

// A caret that the text's alignment puts against the right of the box
// shows inside the box, as it does where the text scrolls: drawn on the
// edge, the input's clip would cut it away. A text area's too, where a
// paragraph laid out right to left starts at the right.
func TestRightAlignedCaretShows(t *testing.T) {
	for _, test := range []struct {
		name, value string
		align       style.Align
		rtl         bool
		area        bool
		key         Key
	}{
		{"end empty", "", style.End, false, false, KeyEnd},
		{"end after text", "abc", style.End, false, false, KeyEnd},
		{"start right to left", "", style.Start, true, false, KeyEnd},
		{"area end empty", "", style.End, false, true, KeyEnd},
		{"area start right to left", "", style.Start, true, true, KeyEnd},
		{"area after left to right text, right to left", "abc", style.Start, true, true, KeyEnd},
		{"area before right to left text", "שלום", style.Start, false, true, KeyHome},
	} {
		t.Run(test.name, func(t *testing.T) {
			v := NewSignal(test.value)
			tt := NewTester(func() {
				Column().Style(Style{Padding: style.Pad(20), Align: style.Start}).Children(func() {
					var el Element
					if test.area {
						el = TextArea(v).Element
					} else {
						el = TextInput(v).Element
					}
					if test.rtl {
						el.Direction(RightToLeft)
					}
					el.Style(Style{Width: 200, TextAlign: test.align}).Label("field").AutoFocus()
				})
			}, 260, 120)
			tt.Frame()
			tt.Key(0, test.key)
			box := box(t, tt, "field")
			on := bytes.Clone(tt.Image().Pix)
			stride := tt.Image().Stride
			tt.Advance(blinkInterval)
			off := tt.Image()
			blinked := -1
			for i := range on {
				if on[i] != off.Pix[i] {
					blinked = max(blinked, (i%stride)/4)
				}
			}
			if blinked < 0 {
				t.Fatalf("no caret blinks in %v", box)
			}
			// Inside the box, within its border and padding.
			if right := int(box.X + box.W); blinked >= right || blinked < right-16 {
				t.Errorf("the caret blinks at column %d, not at the right of %v", blinked, box)
			}
		})
	}
}
