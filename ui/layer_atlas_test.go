package ui

import (
	"bytes"
	"fmt"
	"testing"

	"github.com/egoist/mygo/style"
)

// A layer rendered in a frame whose glyphs filled the atlases renders
// again as the frame paints again after they made room: its glyphs moved
// or were left out of them.
func TestLayerAfterAtlasMadeRoom(t *testing.T) {
	for name, layer := range map[string]func(Element) Element{
		"cache": func(el Element) Element { return el.Cache() },
		"blur":  func(el Element) Element { return el.Blur(0.01) },
	} {
		t.Run(name, func(t *testing.T) {
			label := NewSignal("Hello 0")
			size := NewSignal(float32(40))
			tt := NewTester(func() {
				Column().Style(Style{Background: gWhite}).Children(func() {
					layer(Box().Style(Style{Width: s(200), Height: s(50), Background: gWhite}).Children(func() {
						Text(label.Get).Style(Style{FontSize: 20, TextColor: style.RGB(0, 0, 0)})
					}))
					// Other text, of new sizes each frame, which fills the
					// atlases.
					Box().Style(Style{Width: s(200), Height: s(150)}).Draw(func(p *Painter, r Rect) {
						sz := size.Peek()
						for c := '!'; c <= '~'; c++ {
							p.Text(p.ShapeText(string(c), Style{FontSize: sz}, 0), r.X, r.Y, style.RGB(0, 0, 0))
						}
					})
				})
			}, 200, 200)
			gen := tt.e.text.MaskAtlas.Generation()
			i := 0
			for ; i < 40; i++ {
				label.Set(fmt.Sprintf("Hello %d", i+1))
				size.Set(size.Peek() + 37)
				tt.e.markAll(dirtyPaint)
				tt.Frame()
				if tt.e.text.MaskAtlas.Generation() != gen {
					break
				}
			}
			if tt.e.text.MaskAtlas.Generation() == gen {
				t.Skip("the atlases never made room")
			}
			got := bytes.Clone(tt.Image().Pix[:4*200*50])
			fresh := NewTester(func() {
				Column().Style(Style{Background: gWhite}).Children(func() {
					layer(Box().Style(Style{Width: s(200), Height: s(50), Background: gWhite}).Children(func() {
						Text(fmt.Sprintf("Hello %d", i+1)).Style(Style{FontSize: 20, TextColor: style.RGB(0, 0, 0)})
					}))
				})
			}, 200, 200)
			if !bytes.Equal(got, fresh.Image().Pix[:4*200*50]) {
				t.Errorf("the layer drawn as the atlases made room shows something else")
			}
		})
	}
}
