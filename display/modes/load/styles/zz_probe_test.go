package styles

import (
	"fmt"
	"image"
	"testing"

	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
	"github.com/databeast/cyberhud/display/surface/tiercatalog"
	"github.com/databeast/cyberhud/display/widgets/textlabel"
)

// Per-glyph vertical ink extent: baseline-correct text has n/o/h/x sharing a
// bottom row, h taller than n, and p/y descending below that bottom.
func TestZZProbeBaseline(t *testing.T) {
	hints := textlayout.DefaultTextHints(image.Rect(0, 0, 80, 160))
	hints.Capability = textlayout.CapGrayscaleFast
	ctx := style.NewStyleContext(hints)
	m := ctx.Metrics(tiercatalog.TierNormal)
	face := ctx.Face("", tiercatalog.TierNormal)
	fm := face.Metrics()
	fmt.Printf("face: %+v\n", fm)
	text := "nohxpyH%8"
	w := m.TextWidth(text)
	sp := textlabel.Render(textlabel.Config{Text: text, Bounds: image.Rect(0, 0, w, m.RowHeight()), Font: face})
	adv := m.Advance()
	for i, r := range text {
		top, bot := -1, -1
		for y := 0; y < m.RowHeight(); y++ {
			for x := i * adv; x < i*adv+adv && x < w; x++ {
				if _, _, _, a := sp.Image.At(x, y).RGBA(); a > 0 {
					if top < 0 {
						top = y
					}
					bot = y
					break
				}
			}
		}
		fmt.Printf("%q ink y=%d..%d\n", r, top, bot)
	}
}
