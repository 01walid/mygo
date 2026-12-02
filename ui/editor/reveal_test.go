package editor

import (
	"strconv"
)

// Tests of a viewer as high as its lines (FitContent), which scrolls in
// the containers around it: its find bar and go to line bring their text
// into view through them, and its bars stick to the top of the part of
// the text those containers show.

// longLines returns n lines of text, as the sides of a diff.
func longLines(n int) []string {
	a := make([]string, n)
	for i := range a {
		a[i] = "line " + strconv.Itoa(i)
	}
	return a
}

// barInView reports whether the find bar shows, at the top of the view.
func barInView(tt *tester) bool {
	r, ok := tt.Find("Match case")
	return ok && r.W > 0 && r.H > 0 && r.Y >= 0 && r.Y <= 40
}

// goToBarInView reports whether the go to line bar shows, at the top of
// the view.
func goToBarInView(tt *tester) bool {
	r, ok := tt.Find("Go to line")
	return ok && r.W > 0 && r.H > 0 && r.Y >= 0 && r.Y <= 40
}
