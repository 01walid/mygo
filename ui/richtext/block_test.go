package richtext

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// blockDoc returns a document with a card between two paragraphs, and the
// number of times the card's element was made.
func blockDoc(build func(width float32) ui.Element) (*Document, *int) {
	made := new(int)
	at := &Attachment{Name: "Card", Element: func(width float32) ui.Element {
		*made++
		return build(width)
	}}
	doc := NewDocument(TextOf(
		para("Before"),
		Paragraph{Runs: []Run{{Text: string(ObjectReplacement), Attributes: Attributes{Attachment: at}}}},
		para("After"),
	))
	return doc, made
}

// blockTester shows an editor of doc with the focus.
func blockTester(t *testing.T, doc *Document, opts ...EditorOptions) *ui.Tester {
	t.Helper()
	tt, _ := editorTester(t, doc, 500, 400, opts...)
	focusEditor(t, tt)
	return tt
}

// A block's element is made for the text's width, the first layout's
// too.
func TestBlockElementTakesTheTextsWidth(t *testing.T) {
	var widths []float32
	at := &Attachment{Name: "Card", Element: func(width float32) ui.Element {
		widths = append(widths, width)
		return ui.Box().Style(ui.Style{Height: 40}).Label("Card")
	}}
	// The block first: no paragraph of text is laid out before it.
	doc := NewDocument(TextOf(
		Paragraph{Runs: []Run{{Text: string(ObjectReplacement), Attributes: Attributes{Attachment: at}}}},
		para("After"),
	))
	tt := blockTester(t, doc)
	r, ok := tt.Find("Card")
	if !ok || len(widths) != 1 || widths[0] <= 100 || widths[0] != r.W {
		t.Fatalf("made for %v, as wide as %v (%v)", widths, r.W, ok)
	}
}

// The element of a block is made where its paragraph is, once, and the
// text below it is below it.
func TestBlockElementIsPlaced(t *testing.T) {
	doc, made := blockDoc(func(width float32) ui.Element {
		return ui.Box().Style(ui.Style{Height: 40, Background: style.RGB(200, 200, 200)}).Label("Card")
	})
	tt := blockTester(t, doc)
	r, ok := tt.Find("Card")
	if !ok || r.W <= 100 || r.H != 40 {
		t.Fatalf("the element of the block is %v (%v)", r, ok)
	}
	boxes := doc.VisibleParagraphs()
	if len(boxes) != 3 || boxes[1].Height != 40 || boxes[2].Top < boxes[1].Top+40 {
		t.Fatalf("the paragraphs are at %+v", boxes)
	}
	// Typing around it keeps it as it is.
	doc.SetSelection(6, 6)
	tt.Frame()
	tt.Type("!")
	n := doc.Text().Len()
	doc.SetSelection(n, n)
	tt.Frame()
	tt.Type("?")
	if *made != 1 {
		t.Errorf("the element was made %d times", *made)
	}
}

// The text below a block moves as its element grows.
func TestBlockHeightFollowsTheElement(t *testing.T) {
	height := ui.NewSignal(float32(40))
	doc, _ := blockDoc(func(width float32) ui.Element {
		return ui.Box().Style(func() ui.Style { return ui.Style{Height: style.Px(height.Get())} }).Label("Card")
	})
	tt := blockTester(t, doc)
	height.Set(80)
	tt.Frame()
	boxes := doc.VisibleParagraphs()
	if boxes[1].Height != 80 || boxes[2].Top < boxes[1].Top+80 {
		t.Fatalf("after the card grew to 80: %+v", boxes)
	}
}

// A press on the element of a block goes to it, and one on the room
// beside it puts the caret by the attachment.
func TestBlockElementTakesPress(t *testing.T) {
	clicks := 0
	doc, _ := blockDoc(func(width float32) ui.Element {
		return ui.Row().Style(ui.Style{Height: 40}).Children(func() {
			ui.Button("Press me").OnClick(func() { clicks++ })
		})
	})
	tt := blockTester(t, doc)
	if err := tt.Click("Press me"); err != nil {
		t.Fatal(err)
	}
	if clicks != 1 {
		t.Fatalf("clicked %d times", clicks)
	}
	r, _ := tt.Find("Press me")
	tt.ClickAt(ui.Point{X: 400, Y: r.Y + r.H/2})
	if _, caret := doc.Selection(); caret != 8 {
		t.Fatalf("the caret is at %d, after the attachment at 7", caret)
	}
}

// Enter with the caret on the attachment gives the element of the block
// the focus, and Escape brings it back to the text, where the keys typed
// in the element do nothing.
func TestBlockFocusRoundTrip(t *testing.T) {
	var card ui.Element
	doc, _ := blockDoc(func(width float32) ui.Element {
		card = ui.Box().Style(ui.Style{Height: 40}).Focusable().Label("Card")
		return card
	})
	tt := blockTester(t, doc)
	doc.SetSelection(7, 7)
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	if !card.Focused() {
		t.Fatal("the element of the block does not have the focus")
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Key(0, ui.KeyBackspace)
	if got := doc.Text().Len(); got != 14 {
		t.Fatalf("keys in the card changed the text to %q", doc.Text().String())
	}
	tt.Key(0, ui.KeyEscape)
	if card.Focused() || !tt.Focused("Rich text") {
		t.Fatal("Escape left the focus in the card")
	}
	if _, caret := doc.Selection(); caret != 7 {
		t.Fatalf("the caret is at %d, the attachment is at 7", caret)
	}
}

// The elements of blocks out of view are not made: a document of many
// cards makes those in view alone, and makes the others as they come into
// view.
func TestBlocksInViewAreMade(t *testing.T) {
	made := 0
	var paras []Paragraph
	for i := range 200 {
		at := &Attachment{Name: "Card", Element: func(width float32) ui.Element {
			made++
			return ui.Box().Style(ui.Style{Height: 60}).Label(fmt.Sprint("Card ", i))
		}}
		paras = append(paras, para(fmt.Sprint("Paragraph ", i)),
			Paragraph{Runs: []Run{{Text: string(ObjectReplacement), Attributes: Attributes{Attachment: at}}}})
	}
	doc := NewDocument(TextOf(paras...))
	tt := blockTester(t, doc)
	if made == 0 || made > 12 {
		t.Fatalf("%d cards of 200 made in a view of 400 DIPs", made)
	}
	before := made
	tt.Scroll(ui.Point{X: 250, Y: 200}, 0, 200)
	if made <= before || made > before+6 {
		t.Fatalf("a scroll of 200 DIPs made %d cards", made-before)
	}
}
