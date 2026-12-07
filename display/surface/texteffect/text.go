package texteffect

// scramblePool is the glyph set scrambled characters are drawn from. It is
// ASCII-only: the panel bitmap fonts carry no other glyphs, so anything else
// would render as a missing-glyph box.
const scramblePool = "#%&@$/\\|<>=+*0123456789ABCDEF"

// scrambleSteps is how many times the scramble reshuffles across a full effect.
const scrambleSteps = 30

// Decrypt resolves text out of scrambled glyphs: each character flickers through
// random ASCII until its lock point, then stays put, left to right with a little
// jitter. At progress 1 the result is exactly text. The result always has the
// same number of runes as text, and spaces and non-ASCII runes are never
// scrambled, so a centered layout measured against the final string never moves.
//
// seed picks the scramble pattern; the same text, progress and seed always give
// the same string.
func Decrypt(text string, p Progress, seed uint32) string {
	p = p.Clamp()
	if p >= 1 {
		return text
	}
	runes := []rune(text)
	n := len(runes)
	step := uint32(float64(p) * scrambleSteps)
	for i, r := range runes {
		if !scramblable(r) {
			continue
		}
		jitter := float64(mix(seed, uint32(i), 0xFFFF)%1000) / 1000
		lockAt := 0.8*float64(i+1)/float64(n) + 0.2*jitter
		if float64(p) >= lockAt {
			continue
		}
		runes[i] = rune(scramblePool[mix(seed, uint32(i), step)%uint32(len(scramblePool))])
	}
	return string(runes)
}

func scramblable(r rune) bool { return r > ' ' && r < 0x7f }

// Typewriter reveals text one rune at a time: progress 0 shows nothing and
// progress 1 shows all of it. The result is always a prefix of text, cut on a
// rune boundary.
func Typewriter(text string, p Progress) string {
	runes := []rune(text)
	return string(runes[:RevealCount(len(runes), p)])
}

// RevealCount is how many of n items a typewriter has revealed at progress p.
func RevealCount(n int, p Progress) int {
	if n <= 0 {
		return 0
	}
	k := int(float64(p.Clamp()) * float64(n))
	if k > n {
		k = n
	}
	return k
}

// mix is a small integer hash: deterministic scramble without a random source.
func mix(a, b, c uint32) uint32 {
	h := a*0x9E3779B1 ^ b*0x85EBCA6B ^ c*0xC2B2AE35
	h ^= h >> 15
	h *= 0x2C1B3C6D
	h ^= h >> 12
	h *= 0x297A2D39
	h ^= h >> 15
	return h
}
