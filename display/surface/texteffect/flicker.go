package texteffect

// Flicker timing: the strike is cut into flickerSlots equal slots, each either
// lit, half-lit or dark, and from flickerSteady on the tube holds steady.
const (
	flickerSlots  = 24
	flickerSteady = 0.85
	// flickerHalf is the fade of a slot where the tube only half catches.
	flickerHalf Fade = 0.55
)

// Flicker is a neon tube striking: across progress 0..1 the light stutters on
// and off, catching more often as it warms, and from the last stretch on it
// holds steady. It returns the fade to apply, so it composes with any other
// fade (take the larger of the two). At progress 1 it is Visible.
//
// seed picks the stutter pattern; the same progress and seed always give the
// same fade. On a 1-bit panel the half-lit slots dissolve through the dither
// mask like any other fade.
func Flicker(p Progress, seed uint32) Fade {
	p = p.Clamp()
	if p >= flickerSteady {
		return Visible
	}
	slot := uint32(float64(p) * flickerSlots)
	// The chance the tube is lit in this slot rises from 20% to 90% as it warms.
	lit := 0.2 + 0.7*float64(p)/flickerSteady
	r := float64(Hash(seed, slot, 0xF11C)%1000) / 1000
	switch {
	case r < lit*0.75:
		return Visible
	case r < lit:
		return flickerHalf
	}
	return Gone
}

// Hash is the small deterministic integer hash the effects draw their noise
// from: the same inputs always give the same value, with no random source and
// no state. Effects and modes use it to pick scramble glyphs, stutter patterns
// and glitch offsets that are stable across frames and snapshots.
func Hash(a, b, c uint32) uint32 { return mix(a, b, c) }
