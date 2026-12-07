package attractkit

import (
	"math"
	"time"

	"github.com/databeast/cyberhud/display/surface/texteffect"
)

// Timing of a scene's show. A scene loops through programs: an entrance, the
// scene playing, an exit and a short dark gap. Every effect is a pure function
// of the time into the program; the Animator only remembers when the current
// one began.
const (
	// gap is the dark pause between one run leaving and the next arriving.
	gap = 300 * time.Millisecond
	// slowDwell is the shortest a slow (e-paper) panel holds the still: every
	// change costs it a full refresh.
	slowDwell = 30 * time.Second
	// burstDur is one signal glitch while the scene plays; maxBursts the most
	// a run gets.
	burstDur  = 280 * time.Millisecond
	maxBursts = 3
	// tearStep is how often a tear jumps to a new pattern.
	tearStep = 45 * time.Millisecond
	// glowBreathe is the period of the halo's slow pulse.
	glowBreathe = 3600 * time.Millisecond
	// maxCatchUp bounds how many programs the animator steps through to catch
	// up after a long pause; beyond it, it restarts at the frame instant.
	maxCatchUp = 64
	// FrameTick is the animation step: the tick interval modes register, and
	// the granularity the cache key sees a moving frame at.
	FrameTick = 33 * time.Millisecond
)

// entrance is how a run arrives.
type entrance int

const (
	enterPowerOn  entrance = iota // a tube warming up: dot, line, picture
	enterGlitch                   // tears in through a breaking signal
	enterIgnite                   // flickers on like a failing neon tube
	enterDissolve                 // dissolves in
	entranceCount
)

// exit is how a run leaves.
type exit int

const (
	exitPowerOff exit = iota // the tube switches off: line, dot, dark
	exitGlitch               // tears apart
	exitDissolve             // dissolves away
	exitCount
)

func (e entrance) duration() time.Duration {
	switch e {
	case enterPowerOn:
		return 800 * time.Millisecond
	case enterIgnite:
		return 1300 * time.Millisecond
	}
	return 900 * time.Millisecond
}

func (e exit) duration() time.Duration {
	switch e {
	case exitPowerOff:
		return 700 * time.Millisecond
	case exitGlitch:
		return 650 * time.Millisecond
	}
	return 800 * time.Millisecond
}

// program is one run of the scene.
type program struct {
	poster  float64
	cycle   int
	seed    uint32
	enter   entrance
	exit    exit
	enterD  time.Duration
	hold    time.Duration
	exitD   time.Duration
	animate bool
}

// visible is the time the scene is on screen, entrance and exit included.
func (pg program) visible() time.Duration { return pg.enterD + pg.hold + pg.exitD }

// length is the whole program, gap included. A slow panel holds the scene's
// still for the whole of it.
func (pg program) length() time.Duration {
	if !pg.animate {
		return pg.hold
	}
	return pg.visible() + gap
}

// Animator is the per-instance memory of a scene's show: which run it is on and
// when that run began. The zero value is ready to use.
type Animator struct {
	seeded bool
	seed   uint32
	cycle  int
	start  time.Time
}

// Opts is how a frame is resolved for one panel and policy.
type Opts struct {
	// Animate is false on a slow panel: settled frames only.
	Animate bool
	// Dwell is how many seconds a run plays.
	Dwell int
	// Poster is how far through its run the scene is at its best still.
	Poster  float64
	Effects Effects
}

// Frame resolves the show at now. It is idempotent for a given instant, so the
// cache key and BuildView can both call it in one frame. A zero now (no frame
// instant) is the settled still and records nothing.
func (a *Animator) Frame(now time.Time, o Opts) Frame {
	if now.IsZero() {
		return settled(a.program(o))
	}
	a.begin(now)
	pg := a.program(o)
	for guard := 0; now.Sub(a.start) >= pg.length(); guard++ {
		if guard >= maxCatchUp {
			a.start = now
			break
		}
		a.start = a.start.Add(pg.length())
		a.cycle++
		pg = a.program(o)
	}
	if !o.Animate {
		return settled(pg)
	}
	return pg.at(now.Sub(a.start), o.Effects)
}

// begin seeds the show from the first frame instant (so hardware shows vary
// and a snapshot's fixed clock gives a fixed show).
func (a *Animator) begin(now time.Time) {
	if !a.seeded {
		ns := uint64(now.UnixNano())
		a.seed = uint32(ns) ^ uint32(ns>>32)
		a.start = now
		a.seeded = true
	}
}

// program is the run showing now. Entrances and exits step through every kind
// with strides coprime to their counts, so consecutive runs never repeat one
// and every kind turns up.
func (a *Animator) program(o Opts) program {
	en := entrance((a.cycle*3 + int(a.seed%uint32(entranceCount))) % int(entranceCount))
	ex := exit((a.cycle*2 + int((a.seed>>8)%uint32(exitCount))) % int(exitCount))
	en, ex = allowed(en, ex, o.Effects)
	dwell := time.Duration(ClampDwell(o.Dwell)) * time.Second
	pg := program{
		poster:  o.Poster,
		cycle:   a.cycle,
		seed:    texteffect.Hash(a.seed, uint32(a.cycle), 0x4AC4),
		enter:   en,
		exit:    ex,
		enterD:  en.duration(),
		hold:    dwell,
		exitD:   ex.duration(),
		animate: o.Animate,
	}
	if !o.Animate {
		pg.hold = max(dwell, slowDwell)
	}
	return pg
}

// allowed swaps out the kinds a policy has switched off.
func allowed(en entrance, ex exit, fx Effects) (entrance, exit) {
	if !fx.CRT() {
		if en == enterPowerOn {
			en = enterDissolve
		}
		if ex == exitPowerOff {
			ex = exitDissolve
		}
	}
	if !fx.Glitch() {
		if en == enterGlitch {
			en = enterIgnite
		}
		if ex == exitGlitch {
			ex = exitDissolve
		}
	}
	return en, ex
}

// settled is the still frame of a run: the scene's poster moment, nothing moving.
func settled(pg program) Frame {
	return Frame{
		Cycle:   pg.cycle,
		Seed:    pg.seed,
		P:       pg.poster,
		T:       pg.poster * pg.hold.Seconds(),
		Settled: true,
		Signal:  Signal{Glow: 1},
	}
}

// at resolves the program t into it.
func (pg program) at(t time.Duration, fx Effects) Frame {
	f := Frame{
		Cycle:  pg.cycle,
		Seed:   pg.seed,
		P:      math.Min(1, float64(t)/float64(pg.visible())),
		T:      t.Seconds(),
		Signal: Signal{Glow: 1},
	}
	switch {
	case t < pg.enterD:
		pg.entering(&f, t)
	case t < pg.enterD+pg.hold:
		pg.holding(&f, t-pg.enterD, fx)
	case t < pg.visible():
		pg.leaving(&f, t-pg.enterD-pg.hold)
	default:
		f.Fade = texteffect.Gone
	}
	return f
}

// tearSeed is the tear pattern at t: it jumps every tearStep.
func (pg program) tearSeed(t time.Duration, salt uint32) uint32 {
	return texteffect.Hash(pg.seed, salt, uint32(t/tearStep))
}

func (pg program) entering(f *Frame, t time.Duration) {
	p := texteffect.ProgressOf(t, pg.enterD)
	switch pg.enter {
	case enterPowerOn:
		f.Collapse = 1 - p
	case enterGlitch:
		f.Tear = 1 - float64(p.Ease())
		f.Chroma = 1 - float64(p)
		f.TearSeed = pg.tearSeed(t, 0xE1)
		f.Fade = texteffect.Flicker(p, pg.seed^0xE1)
	case enterIgnite:
		f.Fade = texteffect.Flicker(p, pg.seed)
		f.Glow = f.Fade.Opacity() * float64(p)
	case enterDissolve:
		f.Fade = texteffect.FadeIn(p.Ease())
		f.Glow = float64(p)
	}
}

func (pg program) holding(f *Frame, t time.Duration, fx Effects) {
	f.Glow = 0.8 + 0.2*math.Cos(2*math.Pi*float64(t)/float64(glowBreathe))
	if !fx.Glitch() {
		return
	}
	// A few short signal glitches, each in its own stretch of the run so they
	// never overlap: the picture tears and the fringes flare.
	n := int(texteffect.Hash(pg.seed, 0xB0, 0) % (maxBursts + 1))
	for i := 0; i < n; i++ {
		r := float64(texteffect.Hash(pg.seed, 0xB1, uint32(i))%1000) / 1000
		at := time.Duration(float64(pg.hold) * (0.12 + 0.76*(float64(i)+0.8*r)/float64(n)))
		if t < at || t >= at+burstDur {
			continue
		}
		k := 1 - math.Abs(2*float64(t-at)/float64(burstDur)-1) // 0 -> 1 -> 0
		f.Tear = k * (0.4 + 0.5*r)
		f.Chroma = k
		f.TearSeed = pg.tearSeed(t, 0xB2+uint32(i))
	}
}

func (pg program) leaving(f *Frame, t time.Duration) {
	p := texteffect.ProgressOf(t, pg.exitD)
	switch pg.exit {
	case exitPowerOff:
		f.Collapse = p
	case exitGlitch:
		f.Tear = float64(p)
		f.Chroma = float64(p)
		f.TearSeed = pg.tearSeed(t, 0xE2)
		f.Fade = texteffect.FadeOut((p - 0.55) / 0.45)
	case exitDissolve:
		f.Fade = texteffect.FadeOut(p.Ease())
		f.Glow = 1 - float64(p)
	}
}
