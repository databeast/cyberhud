package styles

import (
	"math"

	"github.com/databeast/cyberhud/display/modes/gauges/source"
)

// tileAspect is the width over height a tile of each type is happiest at,
// counting the label and value rows around its widget.
var tileAspect = map[source.Type]float64{
	source.Linear:    2.5,
	source.VLinear:   0.4,
	source.Segmented: 2.5,
	source.Ring:      0.9,
	source.Arc:       1,
	source.Pie:       0.9,
	source.Readout:   1.6,
	source.LED:       0.9,
	source.Sparkline: 2.2,
}

// minTilePx is the side below which a tile is too small to be worth making.
const minTilePx = 12

// solveGrid is the columns and rows the gauges fill, row by row. The policy
// fixes either or both; a side it leaves at 0 is chosen so the tiles come
// closest to the shape their gauges prefer. With both fixed the grid can be
// smaller than the gauges, and the ones that do not fit are not drawn.
func solveGrid(gauges []source.ResolvedGauge, w, h, gap, wantCols, wantRows int) (cols, rows int) {
	n := len(gauges)
	switch {
	case wantCols > 0 && wantRows > 0:
		return wantCols, wantRows
	case wantCols > 0:
		cols = min(wantCols, n)
		return cols, ceilDiv(n, cols)
	case wantRows > 0:
		cols = ceilDiv(n, min(wantRows, n))
		return cols, ceilDiv(n, cols)
	}

	want := preferredAspect(gauges)
	best, bestScore := 1, math.Inf(1)
	for c := 1; c <= n; c++ {
		r := ceilDiv(n, c)
		tw := (w - gap*(c-1)) / c
		th := (h - gap*(r-1)) / r
		if tw < 1 || th < 1 {
			continue
		}
		score := math.Abs(math.Log(float64(tw) / float64(th) / want))
		score += 0.05 * float64(c*r-n) // empty cells in the last row
		if min(tw, th) < minTilePx {
			score += 10
		}
		if score < bestScore {
			best, bestScore = c, score
		}
	}
	return best, ceilDiv(n, best)
}

// preferredAspect is the geometric mean of the gauges' preferred tile shapes.
func preferredAspect(gauges []source.ResolvedGauge) float64 {
	sum := 0.0
	for _, g := range gauges {
		a, ok := tileAspect[g.Type]
		if !ok {
			a = 1
		}
		sum += math.Log(a)
	}
	return math.Exp(sum / float64(len(gauges)))
}

func ceilDiv(a, b int) int { return (a + b - 1) / b }
