package scene

import "math/rand"

// The board grows on a square grid. Every trace runs from cell to cell in one
// of eight directions, east clockwise, the way a PCB router lays copper:
// straight runs joined by 45-degree jogs.
var (
	stepX = [8]int{1, 1, 0, -1, -1, -1, 0, 1}
	stepY = [8]int{0, 1, 1, 1, 0, -1, -1, -1}
)

// node is one grid cell of copper. Every node but a root is reached from its
// parent by one segment of trace.
type node struct {
	x, y   int
	parent int // index of the node it grew from; -1 for a root pad
	birth  int // the tick it was reached
	depth  int // hops from its root pad
	root   int // which root pad it belongs to
	pad    bool
}

// board is a finished growth: every node the traces ever reached, and the tick
// the last one was laid. It is a pure function of the grid size and the seed,
// so a scene can regrow it every frame and read off what time has reached.
type board struct {
	cols, rows int
	nodes      []node
	grid       []int // node index at each cell, -1 when empty
	ticks      int
}

// head is a growing tip: the node it stands on and the way it is heading.
type head struct{ node, dir int }

// at is the node at (x, y), -1 for an empty cell and -2 off the board.
func (b *board) at(x, y int) int {
	if x < 0 || y < 0 || x >= b.cols || y >= b.rows {
		return -2
	}
	return b.grid[y*b.cols+x]
}

// add puts a node on the board and returns its index.
func (b *board) add(x, y, parent, tick, root int) int {
	n := node{x: x, y: y, parent: parent, birth: tick, root: root}
	if parent >= 0 {
		n.depth = b.nodes[parent].depth + 1
		n.root = b.nodes[parent].root
	}
	b.nodes = append(b.nodes, n)
	b.grid[y*b.cols+x] = len(b.nodes) - 1
	return len(b.nodes) - 1
}

// kin reports whether node q may sit next to a trace growing from node from:
// its own cell, its parent, its children and its siblings. Anything else is
// another trace, and keeps a cell of clearance.
func (b *board) kin(q, from int) bool {
	if from < 0 {
		return false
	}
	if q == from {
		return true
	}
	f, n := b.nodes[from], b.nodes[q]
	return f.parent == q || n.parent == from || (f.parent >= 0 && n.parent == f.parent)
}

// clear reports whether a trace growing from node from (-1 for a new root)
// may take the cell (x, y): it is on the board, empty, and touches no other
// trace.
func (b *board) clear(x, y, from int) bool {
	if b.at(x, y) != -1 {
		return false
	}
	for dy := -1; dy <= 1; dy++ {
		for dx := -1; dx <= 1; dx++ {
			if dx == 0 && dy == 0 {
				continue
			}
			if q := b.at(x+dx, y+dy); q >= 0 && !b.kin(q, from) {
				return false
			}
		}
	}
	return true
}

// crosses reports whether a diagonal step from (x, y) in direction d would
// cut across a diagonal already laid between the two cells it passes.
func (b *board) crosses(x, y, d int) bool {
	if stepX[d] == 0 || stepY[d] == 0 {
		return false
	}
	a, c := b.at(x+stepX[d], y), b.at(x, y+stepY[d])
	return a >= 0 && c >= 0 && (b.nodes[a].parent == c || b.nodes[c].parent == a)
}

// turn is d turned 45 degrees, either way.
func turn(d int, rng *rand.Rand) int {
	if rng.Intn(2) == 0 {
		return (d + 1) & 7
	}
	return (d + 7) & 7
}

// Growth tuning: the odds per tick for a growing tip.
const (
	dieOdds      = 0.008 // the tip stops and ends in a pad
	jogOdds      = 0.10  // a straight run jogs onto a diagonal
	straightOdds = 0.35  // a diagonal run turns back
	branchOdds   = 0.05  // a straight run forks at a right angle
)

// grow lays traces on a cols x rows grid from a few seed pads. Each tick every
// growing tip takes one step: straight on, or a 45-degree turn, forking now
// and then. A tip that is boxed in, runs off the board or simply stops ends
// in a pad.
func grow(cols, rows int, seed uint32) *board {
	b := &board{cols: cols, rows: rows, grid: make([]int, cols*rows)}
	for i := range b.grid {
		b.grid[i] = -1
	}
	rng := rand.New(rand.NewSource(int64(seed)))
	cells := cols * rows
	want := max(2, cells/110)
	maxHeads := max(4, cells/30)

	var heads []head
	roots := 0
	for tries := 0; roots < want && tries < want*30; tries++ {
		x, y := rng.Intn(cols), rng.Intn(rows)
		if !b.clear(x, y, -1) {
			continue
		}
		n := b.add(x, y, -1, 0, roots)
		b.nodes[n].pad = true
		roots++
		d := rng.Intn(4) * 2
		heads = append(heads, head{n, d})
		if rng.Intn(2) == 0 {
			heads = append(heads, head{n, (d + 4) & 7})
		}
	}

	maxTicks := (cols + rows) * 2
	for tick := 1; tick <= maxTicks && len(heads) > 0; tick++ {
		var next []head
		for _, h := range heads {
			if rng.Float64() < dieOdds {
				b.nodes[h.node].pad = true
				continue
			}
			cur := b.nodes[h.node]
			d := h.dir
			if d%2 == 0 {
				if rng.Float64() < jogOdds {
					d = turn(d, rng)
				}
			} else if rng.Float64() < straightOdds {
				d = turn(d, rng)
			}
			moved := false
			for _, try := range [4]int{d, h.dir, (h.dir + 1) & 7, (h.dir + 7) & 7} {
				x, y := cur.x+stepX[try], cur.y+stepY[try]
				if !b.clear(x, y, h.node) || b.crosses(cur.x, cur.y, try) {
					continue
				}
				h = head{b.add(x, y, h.node, tick, 0), try}
				moved = true
				break
			}
			if !moved {
				b.nodes[h.node].pad = true
				continue
			}
			b.ticks = tick
			next = append(next, h)
			if h.dir%2 == 0 && len(next) < maxHeads && rng.Float64() < branchOdds {
				side := 2
				if rng.Intn(2) == 0 {
					side = 6
				}
				next = append(next, head{h.node, (h.dir + side) & 7})
			}
		}
		heads = next
	}
	return b
}
