package attractkit

import (
	"math"
	"time"

	"github.com/databeast/cyberhud/display/surface/texteffect"
)

// The pieces every show in runs shares: the sequencer that steps through the
// runs, and the transitions and glitches a run's picture goes through. The
// Animator is built from them, and so is any show whose runs are its own
// (attract_slogans shows one slogan a run).

// SlowDwell is the shortest a slow (e-paper) panel holds a run's still: every
// change costs it a full refresh.
const SlowDwell = 30 * time.Second

// Sequencer is a show's memory: its seed, which run it is on and when that
// run began. The zero value is ready to use.
type Sequencer struct {
	seeded bool
	seed   uint32
	cycle  int
	start  time.Time
}

// Begin seeds the show from its first frame instant, so hardware shows vary
// and a snapshot's fixed clock gives a fixed show. It reports whether this
// call seeded it.
func (s *Sequencer) Begin(now time.Time) bool {
	if s.seeded {
		return false
	}
	ns := uint64(now.UnixNano())
	s.seed = uint32(ns) ^ uint32(ns>>32)
	s.start = now
	s.seeded = true
	return true
}

// Seed is the show's seed; zero before Begin.
func (s *Sequencer) Seed() uint32 { return s.seed }

// Cycle counts the runs so far.
func (s *Sequencer) Cycle() int { return s.cycle }

// Advance steps the show to the run showing at now and returns how far into
// it now is. length is the current run's whole length; next moves the
// caller's own run state on to the next run (nil when it has none). After a
// long pause it catches up at most maxCatchUp runs, then restarts the current
// run at now.
func (s *Sequencer) Advance(now time.Time, length func() time.Duration, next func()) time.Duration {
	s.Begin(now)
	for guard := 0; now.Sub(s.start) >= length(); guard++ {
		if guard >= maxCatchUp {
			s.start = now
			break
		}
		s.start = s.start.Add(length())
		s.cycle++
		if next != nil {
			next()
		}
	}
	return now.Sub(s.start)
}

// TearSeed is a run's tear pattern t into a transition: it jumps every
// tearStep.
func TearSeed(seed uint32, t time.Duration, salt uint32) uint32 {
	return texteffect.Hash(seed, salt, uint32(t/tearStep))
}

// Breathe is the halo's slow pulse t into a hold, over period.
func Breathe(t, period time.Duration) float64 {
	return 0.8 + 0.2*math.Cos(2*math.Pi*float64(t)/float64(period))
}

// Bursts is how a run's signal glitches t into its hold. A run gets up to max
// short glitches, each dur long and in its own stretch of the hold between
// the fractions lo and hi, so they never overlap. During one it sets the
// signal's tear (to k times tear plus up to half again), fringes and tear
// pattern, and returns the glitch's strength k (0 at its edges, 1 at its
// middle) and its index, so a show can scramble its own content with it.
func Bursts(sig *Signal, seed uint32, hold, t, dur time.Duration, max int, lo, hi, tear float64) (float64, int, bool) {
	n := int(texteffect.Hash(seed, 0xB0, 0) % uint32(max+1))
	for i := 0; i < n; i++ {
		r := float64(texteffect.Hash(seed, 0xB1, uint32(i))%1000) / 1000
		at := time.Duration(float64(hold) * (lo + (hi-lo)*(float64(i)+0.8*r)/float64(n)))
		if t < at || t >= at+dur {
			continue
		}
		k := 1 - math.Abs(2*float64(t-at)/float64(dur)-1)
		sig.Tear = k * (tear + 0.5*r)
		sig.Chroma = k
		sig.TearSeed = TearSeed(seed, t, 0xB2+uint32(i))
		return k, i, true
	}
	return 0, 0, false
}

// The transitions a run arrives and leaves by, as they act on its signal, p
// through. Shows with transitions of their own (text that decrypts, a
// scanning beam) layer those on these.

// PowerOn is a tube warming up: dot, line, picture.
func PowerOn(sig *Signal, p texteffect.Progress) { sig.Collapse = 1 - p }

// Ignite is a neon tube striking: it flickers on.
func Ignite(sig *Signal, p texteffect.Progress, seed uint32) {
	sig.Fade = texteffect.Flicker(p, seed)
	sig.Glow = sig.Fade.Opacity() * float64(p)
}

// DissolveIn dissolves the picture in.
func DissolveIn(sig *Signal, p texteffect.Progress) {
	sig.Fade = texteffect.FadeIn(p.Ease())
	sig.Glow = float64(p)
}

// TearIn tears the picture in through a breaking signal, t into it.
func TearIn(sig *Signal, p texteffect.Progress, seed uint32, t time.Duration) {
	sig.Tear = 1 - float64(p.Ease())
	sig.Chroma = 1 - float64(p)
	sig.TearSeed = TearSeed(seed, t, 0xE1)
	sig.Fade = texteffect.Flicker(p, seed^0xE1)
}

// PowerOff is the tube switching off: line, dot, dark.
func PowerOff(sig *Signal, p texteffect.Progress) { sig.Collapse = p }

// DissolveOut dissolves the picture away.
func DissolveOut(sig *Signal, p texteffect.Progress) {
	sig.Fade = texteffect.FadeOut(p.Ease())
	sig.Glow = 1 - float64(p)
}

// TearOut tears the picture apart, t into it.
func TearOut(sig *Signal, p texteffect.Progress, seed uint32, t time.Duration) {
	sig.Tear = float64(p)
	sig.Chroma = float64(p)
	sig.TearSeed = TearSeed(seed, t, 0xE2)
	sig.Fade = texteffect.FadeOut((p - 0.55) / 0.45)
}
