# Right to left

Right-to-left interface layout (`Direction(RightToLeft)`, mirrored rows
and controls, logical start/end edges, `MYGO_DIRECTION=rtl`, the
inspector's RTL toggle, and `Tester.SetDirection`) is **not yet in 1.0**.

Bidirectional text itself still works: `ui.Text` and `ui.Shape` order
Arabic, Hebrew and mixed-direction runs with Unicode's bidirectional
algorithm (`ui.Glyph.RTL` marks right-to-left glyphs), and `ui/richtext`
aligns paragraphs to the direction of their text.
