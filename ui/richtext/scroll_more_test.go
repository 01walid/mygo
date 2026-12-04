package richtext

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ScrollToParagraph lines a paragraph's lines up with the editor's top,
// middle or bottom, or scrolls as little as shows them, as far as the
// text goes.
func TestScrollToParagraph(t *testing.T) {
	doc := namedDoc(200)
	doc.ScrollToParagraph(100, style.Start) // no editor yet: nothing
	tt, _ := proseTester(t, doc, &Theme{ParagraphSpacing: 0.5}, 400)
	doc.SetSelection(0, 0)
	tt.Frame()
	to := func(i int, align style.Align) ParagraphBox {
		t.Helper()
		doc.ScrollToParagraph(i, align)
		tt.Frame()
		return boxOf(t, doc.VisibleParagraphs(), i)
	}
	if b := to(100, style.Start); !near(b.Top, 0) {
		t.Fatalf("paragraph 100 at the start: %+v", b)
	}
	if b := to(150, style.Center); !near(b.Top+b.Height/2, 200) {
		t.Fatalf("paragraph 150 in the middle: %+v", b)
	}
	if b := to(60, style.End); !near(b.Top+b.Height, 400) {
		t.Fatalf("paragraph 60 at the end: %+v", b)
	}
	// Nearest: in view, nothing moves; below, it comes up to the bottom;
	// above, down to the top.
	boxes := doc.VisibleParagraphs()
	in := boxes[len(boxes)/2]
	if b := to(in.Index, 0); b != in {
		t.Fatalf("paragraph %d in view went from %+v to %+v", in.Index, in, b)
	}
	if b := to(90, 0); !near(b.Top+b.Height, 400) {
		t.Fatalf("paragraph 90 below, nearest: %+v", b)
	}
	if b := to(20, 0); !near(b.Top, 0) {
		t.Fatalf("paragraph 20 above, nearest: %+v", b)
	}
	// Past the ends: the first and the last paragraphs, as far as the text
	// goes.
	doc.ScrollToParagraph(-5, style.Start)
	tt.Frame()
	if b := doc.VisibleParagraphs()[0]; b.Index != 0 || b.Top != 0 {
		t.Fatalf("paragraph -5: %+v", b)
	}
	doc.ScrollToParagraph(1000, style.Start)
	tt.Frame()
	boxes = doc.VisibleParagraphs()
	if b := boxes[len(boxes)-1]; b.Index != 199 || !near(b.Top+b.Height, 400) {
		t.Fatalf("paragraph 1000: %+v", b)
	}
}

// namedDoc returns a document of n paragraphs named by their numbers
// ("Paragraph 12, …"), each long enough to wrap in a narrow editor.
func namedDoc(n int) *Document {
	paras := make([]Paragraph, n)
	for i := range paras {
		paras[i] = para(fmt.Sprintf("Paragraph %d, long enough to wrap in a window this narrow at times.", i))
	}
	return NewDocument(TextOf(paras...))
}

// placed returns where the paragraphs in view are, by their names
// ("Paragraph 12").
func placed(doc *Document) map[string]float32 {
	text := doc.Text()
	out := map[string]float32{}
	for _, b := range doc.VisibleParagraphs() {
		s := text.Slice(b.Start, text.paraStart(b.Index+1)).String()
		out[strings.SplitN(s, ",", 2)[0]] = b.Top
	}
	return out
}

// paraName returns the name of longDoc's paragraph i, and num the number
// in a name.
func paraName(i int) string { return fmt.Sprintf("Paragraph %d", i) }

func num(name string) int {
	n, _ := strconv.Atoi(strings.TrimPrefix(name, "Paragraph "))
	return n
}

// samePlaces fails unless the same paragraphs are in view, at the same
// places.
func samePlaces(t *testing.T, what string, want, got map[string]float32) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("%s: %d paragraphs in view, want %d: %v, want %v", what, len(got), len(want), got, want)
	}
	for p, top := range want {
		if g, ok := got[p]; !ok || !near(g, top) {
			t.Fatalf("%s: %s is at %v (in view: %v), want %v", what, p, g, ok, top)
		}
	}
}

// A paragraph scrolled partly out of the editor shows only what is inside
// the editor's box: its lines above the box are not painted over what is
// there. In an Editor, they are not painted over its border or out of its
// rounded corners either.
func TestScrolledTextStaysInBox(t *testing.T) {
	red := style.RGB(255, 0, 0)
	for _, styled := range []bool{false, true} {
		name := "EditorBase"
		if styled {
			name = "Editor"
		}
		t.Run(name, func(t *testing.T) {
			doc := NewDocument(NewText(strings.Repeat("overflow text ", 200)))
			doc.SetSelection(doc.Text().Len(), doc.Text().Len())
			var border, radius float32
			tt := ui.NewTester(func() {
				ui.Column().Style(ui.Style{Padding: style.Pad(100, 20)}).Children(func() {
					if styled {
						// Padding of a DIP and large corners bring the text
						// into them; the height is past an Editor's least.
						border, radius = 1, 20
						Editor(doc, EditorOptions{Theme: &Theme{Text: red, Padding: [2]float32{1, 1}}}).
							Style(ui.Style{Width: 300, Height: 120, Radius: radius})
					} else {
						EditorBase(doc, EditorOptions{Theme: &Theme{Text: red}}).Style(ui.Style{Width: 300, Height: 120})
					}
				})
			}, 400, 300)
			tt.Frame()
			img := tt.Image()
			s := img.Bounds().Dx() / 400
			// out returns how far the point (x, y) is outside the box the
			// text may show in, in DIPs: inside the border, with the
			// corners inside it rounded.
			x0, y0, x1, y1 := 20+border, 100+border, 320-border, 220-border
			r := max(radius-border, 0)
			out := func(x, y float32) float32 {
				dx := max(x0+r-x, x-(x1-r), 0)
				dy := max(y0+r-y, y-(y1-r), 0)
				if dx > 0 && dy > 0 {
					return float32(math.Hypot(float64(dx), float64(dy))) - r
				}
				return max(x0-x, x-x1, y0-y, y-y1)
			}
			inside, outside := 0, 0
			for y := 0; y < 300*s; y++ {
				for x := 0; x < 400*s; x++ {
					if c := img.RGBAAt(x, y); c.R > 150 && c.G < 100 && c.B < 100 {
						if out((float32(x)+0.5)/float32(s), (float32(y)+0.5)/float32(s)) > 0.5/float32(s) {
							outside++
						} else {
							inside++
						}
					}
				}
			}
			if inside == 0 {
				t.Fatal("no text shows in the editor")
			}
			if outside > 0 {
				t.Fatalf("%d pixels of text outside the box", outside)
			}
		})
	}
}
