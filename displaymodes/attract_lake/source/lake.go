// Package source holds the lake mode's knobs and its rain: when and where each
// drop lands, as a pure function of time.
package source

import (
	"math"

	"github.com/databeast/cyberhud/display/surface/texteffect"
)

// Life is how many seconds a drop's ripple lasts before it has faded away.
const Life = 3.4

// laneSpread is how many times longer a lane's cycle is than a ripple's life.
// A lane holds at most one drop per cycle, landing at a random moment in it, so
// a longer cycle makes the rain less regular.
const laneSpread = 2.5

// Drop is one raindrop's ripple: where it landed, as fractions of the panel's
// width and height, and how many seconds ago.
type Drop struct {
	X, Y, Age float64
}

// Rate is the drops per second that intensity asks for on a panel of reference
// size.
func Rate(intensity float64) float64 {
	return 0.5 + 3.5*math.Max(0, math.Min(1, intensity))
}

// Hash keys of each lane's fixed values.
const (
	keyPhase = iota
	keyStart
	keyX
	keyY
)

// ActiveDrops are the ripples alive at t seconds: the drops that landed within
// the last Life seconds, at rate drops per second on average.
//
// The rain is laid out in lanes. Each lane has a cycle of its own phase, and
// in every cycle it lands one drop at a position and moment hashed from the
// seed, the lane and the cycle's number, so the same inputs give the same rain.
func ActiveDrops(seed uint32, t, rate float64) []Drop {
	rate = math.Max(rate, 0.1)
	lanes := int(math.Ceil(rate * Life * laneSpread))
	cycle := float64(lanes) / rate
	var out []Drop
	for j := range lanes {
		lane := uint32(j) * 4
		phase := rnd(seed, lane+keyPhase, 0)
		n := math.Floor(t/cycle - phase)
		cn := uint32(int32(n))
		start := (n+phase)*cycle + rnd(seed, lane+keyStart, cn)*(cycle-Life)
		age := t - start
		if age < 0 || age >= Life {
			continue
		}
		out = append(out, Drop{X: rnd(seed, lane+keyX, cn), Y: rnd(seed, lane+keyY, cn), Age: age})
	}
	return out
}

// rnd is a deterministic number in [0, 1) from the seed and keys.
func rnd(seed, a, b uint32) float64 {
	return float64(texteffect.Hash(seed, a, b)%100000) / 100000
}
