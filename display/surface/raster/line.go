// Package raster holds the rasterizing primitives the drawing code shares.
package raster

// Walk visits the pixels of the Bresenham line from (x0, y0) to (x1, y1), both
// ends included, in order from the first to the last. visit returns false to
// stop the walk early. How a pixel is painted (its colour, thickness, clipping)
// is the caller's business.
func Walk(x0, y0, x1, y1 int, visit func(x, y int) bool) {
	dx := abs(x1 - x0)
	dy := -abs(y1 - y0)
	sx := 1
	if x0 > x1 {
		sx = -1
	}
	sy := 1
	if y0 > y1 {
		sy = -1
	}
	err := dx + dy
	for {
		if !visit(x0, y0) {
			return
		}
		if x0 == x1 && y0 == y1 {
			return
		}
		e2 := 2 * err
		if e2 >= dy {
			err += dy
			x0 += sx
		}
		if e2 <= dx {
			err += dx
			y0 += sy
		}
	}
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
