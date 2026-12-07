package source

import (
	"math/rand"
	"time"

	"github.com/databeast/cyberhud/display/widgets/marquee"
)

// Compile-time interface check.
var _ marquee.CharSource = (*RandomSource)(nil)

// characterPool contains the 40 runes used for matrix rain columns:
// digits 0-9 (48–57), uppercase A-Z (65–90), lowercase a-d (97–100).
var characterPool = []rune{
	// Digits 0-9
	48, 49, 50, 51, 52, 53, 54, 55, 56, 57,
	// Uppercase A-Z
	65, 66, 67, 68, 69, 70, 71, 72, 73, 74,
	75, 76, 77, 78, 79, 80, 81, 82, 83, 84,
	85, 86, 87, 88, 89, 90,
	// Lowercase a-d
	97, 98, 99, 100,
}

// defaultMutationInterval is the time a cached character remains stable
// before being replaced with a new random rune on the next CharAt call.
const defaultMutationInterval = 100 * time.Millisecond

// RandomSource is a marquee.CharSource that returns pseudorandom runes from
// the 40-character pool. Characters are cached per cell index and mutate after
// the configured mutation interval elapses.
//
// Mutation timing reads the owning Rain's frame instant through a pointer, so
// every cell in a frame sees one instant and the effect follows the region
// clock, with no per-cell time reads.
type RandomSource struct {
	rng              *rand.Rand
	cells            map[int]rune
	lastMutation     map[int]int64 // UnixNano frame instant of last mutation per cell
	mutationInterval int64         // nanoseconds

	// frame points at the owning Rain's current frame instant. Nil for a
	// standalone source, which then behaves as if time never advances.
	frame *int64
}

// NewRandomSource creates a standalone RandomSource for a given column. The
// seed is combined with colIdx via XOR so different columns produce different
// sequences.
func NewRandomSource(seed int64, colIdx int, mutationInterval time.Duration) *RandomSource {
	return &RandomSource{
		rng:              rand.New(rand.NewSource(seed ^ int64(colIdx))),
		cells:            make(map[int]rune),
		lastMutation:     make(map[int]int64),
		mutationInterval: mutationInterval.Nanoseconds(),
	}
}

// newColumnSource creates a column's char source bound to this rain's frame
// instant.
func (r *Rain) newColumnSource(seed int64, colIdx int) *RandomSource {
	src := NewRandomSource(seed, colIdx, defaultMutationInterval)
	src.frame = &r.frameNano
	return src
}

// frameNow returns the current frame instant in UnixNano.
func (rs *RandomSource) frameNow() int64 {
	if rs.frame == nil {
		return 0
	}
	return *rs.frame
}

// CharAt returns the character for the given logical cell index. If the cell
// has a cached rune that has not yet expired (frame time minus last mutation is
// less than the mutation interval), the cached value is returned. Otherwise a
// new random rune is selected from characterPool, cached, and returned.
//
// This uses the frame-level instant rather than reading time per cell, making
// it safe for high-cell-count panels on embedded hardware.
func (rs *RandomSource) CharAt(index int) rune {
	now := rs.frameNow()
	if r, ok := rs.cells[index]; ok {
		if now-rs.lastMutation[index] < rs.mutationInterval {
			return r
		}
	}
	r := characterPool[rs.rng.Intn(len(characterPool))]
	rs.cells[index] = r
	rs.lastMutation[index] = now
	return r
}
