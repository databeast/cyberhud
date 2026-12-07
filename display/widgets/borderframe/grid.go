package borderframe

// tileGrid describes the perimeter tile layout of a frame of w×h pixels.
//
// The frame is built from tileSize×tileSize tiles. When a dimension is not a
// multiple of tileSize, the grid has ceil(dim/tileSize) tiles along it. The
// first and last tile are anchored to the frame's edges, so the border sits
// the same distance from the left and right (and top and bottom) of the
// bounds. The interior tiles run from the first edge and the final interior
// tile is pulled back to meet the last-edge tile, overlapping its neighbour
// by up to tileSize-1 pixels. Edge tiles are uniform along their run, so the
// overlap is invisible. When a dimension is a multiple of tileSize this is
// the plain row/column grid.
type tileGrid struct {
	w, h int
}

// cols returns the number of tile columns.
func (g tileGrid) cols() int { return (g.w + tileSize - 1) / tileSize }

// rows returns the number of tile rows.
func (g tileGrid) rows() int { return (g.h + tileSize - 1) / tileSize }

// colX returns the x pixel position of tile column c.
func (g tileGrid) colX(c int) int { return tileAxisPos(c, g.cols(), g.w) }

// rowY returns the y pixel position of tile row r.
func (g tileGrid) rowY(r int) int { return tileAxisPos(r, g.rows(), g.h) }

// tileAxisPos returns the pixel position of tile index i along an axis of
// n tiles spanning size pixels.
func tileAxisPos(i, n, size int) int {
	if i >= n-1 {
		return size - tileSize
	}
	pos := i * tileSize
	if limit := size - 2*tileSize; pos > limit && i > 0 {
		pos = limit
	}
	return pos
}
