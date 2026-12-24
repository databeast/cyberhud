package nixie

import "math"

// point is a position in the unit square a cathode is defined in: x across,
// y down, both 0 to 1.
type point struct{ x, y float64 }

// cathodes holds the wire of each figure 0 to 9 as polylines in the unit
// square.
var cathodes = buildCathodes()

// arc samples an elliptical arc centred at (cx, cy) with radii rx and ry, from
// angle a0 to a1 in half-turns (units of pi), with y pointing down: 0 is the
// right, 0.5 the bottom, 1 the left and 1.5 the top.
func arc(cx, cy, rx, ry, a0, a1 float64) []point {
	n := max(4, int(math.Ceil(math.Abs(a1-a0)*16)))
	out := make([]point, n+1)
	for i := range out {
		a := (a0 + (a1-a0)*float64(i)/float64(n)) * math.Pi
		out[i] = point{cx + rx*math.Cos(a), cy + ry*math.Sin(a)}
	}
	return out
}

// join is the polyline running through each part in turn.
func join(parts ...[]point) []point {
	var out []point
	for _, p := range parts {
		out = append(out, p...)
	}
	return out
}

func buildCathodes() [10][][]point {
	six := [][]point{
		arc(0.8, 0.68, 0.66, 0.62, 1.0, 1.5),
		arc(0.5, 0.7, 0.36, 0.26, 0, 2),
	}
	nine := make([][]point, len(six))
	for i, line := range six {
		nine[i] = make([]point, len(line))
		for j, p := range line {
			nine[i][j] = point{1 - p.x, 1 - p.y}
		}
	}

	return [10][][]point{
		{arc(0.5, 0.5, 0.38, 0.48, 0, 2)},
		{{{0.28, 0.2}, {0.58, 0.04}, {0.58, 0.96}}, {{0.32, 0.96}, {0.84, 0.96}}},
		{join(arc(0.5, 0.3, 0.38, 0.26, 1.0, 2.38), []point{{0.1, 0.96}, {0.92, 0.96}})},
		{arc(0.5, 0.27, 0.36, 0.23, 1.12, 2.5), arc(0.5, 0.73, 0.4, 0.25, 1.5, 2.88)},
		{{{0.72, 0.96}, {0.72, 0.04}, {0.04, 0.68}, {0.96, 0.68}}},
		{join([]point{{0.86, 0.05}, {0.22, 0.05}, {0.16, 0.46}}, arc(0.5, 0.7, 0.4, 0.26, 1.2, 2.82))},
		six,
		{{{0.08, 0.05}, {0.92, 0.05}, {0.38, 0.96}}},
		{arc(0.5, 0.27, 0.28, 0.22, 0, 2), arc(0.5, 0.72, 0.36, 0.25, 0, 2)},
		nine,
	}
}
