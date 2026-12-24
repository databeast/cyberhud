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
	// burstDur is one signal glitch while the scene plays; maxBursts the most
	// a run gets.
	burstDur  = 280 * time.Millisecond
	maxBursts = 3
	// tearStep is how often a tear jumps to a new pattern.
	tearStep = 45 * time.Millisecond
	// glowBreathe is the period of the halo's slow pulse.
	glowBreathe = 3600 * time.Millisecond
	// maxCatchUp bounds how many programs a sequencer steps through to catch
	// up after a long pause; beyond it, it restarts at the frame instant.
	maxCatchUp = 64
	// FrameTick is the animation step: the tick interval modes register.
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
	seq Sequencer
}

// Opts is how a frame is resolved for one panel and policy.
type Opts struct {
	// Animate is false on a slow panel: settled frames only.
	Animate bool
	// Dwell is how many seconds a run plays.
	Dwell int
	// Hold, when positive, is exactly how long a run plays, in place of
	// Dwell and its MinDwell floor. For a caller that is not a mode's policy,
	// such as a title card in a video.
	Hold time.Duration
	// Poster is how far through its run the scene is at its best still.
	Poster  float64
	Effects Effects
	// Continuous plays one endless run (see continuous); Still is then the
	// T of a slow panel's still, in seconds.
	Continuous bool
	Still      float64
}

// Frame resolves the show at now. It is idempotent for a given instant, so the
// BuildView can call it more than once in a frame. A zero now (no frame
// instant) is the settled still and records nothing.
func (a *Animator) Frame(now time.Time, o Opts) Frame {
	if o.Continuous {
		return a.continuous(now, o)
	}
	if now.IsZero() {
		return settled(a.program(o))
	}
	into := a.seq.Advance(now, func() time.Duration { return a.program(o).length() }, nil)
	pg := a.program(o)
	if !o.Animate {
		return settled(pg)
	}
	return pg.at(into, o.Effects)
}

// burstWindow is a continuous show's stretch of play that gets its own few
// signal glitches, as one run of a show in runs does.
const burstWindow = 20 * time.Second

// stillSeed is a continuous show's seed on a slow panel, so its still is the
// same picture every time.
const stillSeed = 0x5711

// continuous resolves a show that never ends: T is the time since the first
// frame, the seed is fixed for the instance and Cycle stays 0, so a slow
// panel's still never changes on its own. The scene arrives once, with the
// tube warming up when crt is on, else tearing in when glitch is on, else at
// once; there is no exit.
func (a *Animator) continuous(now time.Time, o Opts) Frame {
	if now.IsZero() || !o.Animate {
		return Frame{Seed: stillSeed, T: o.Still, Settled: true, Signal: Signal{Glow: 1}}
	}
	a.seq.Begin(now)
	t := now.Sub(a.seq.start)
	seed := texteffect.Hash(a.seq.Seed(), 0, 0x4AC4)
	f := Frame{Seed: seed, T: t.Seconds(), Signal: Signal{Glow: 1}}
	if en, ok := arrival(o.Effects); ok {
		pg := program{seed: seed, enter: en, enterD: en.duration()}
		if t < pg.enterD {
			pg.entering(&f, t)
			return f
		}
	}
	w := t / burstWindow
	pg := program{seed: texteffect.Hash(seed, uint32(w), 0xC0), hold: burstWindow}
	pg.holding(&f, t-w*burstWindow, o.Effects)
	// The halo breathes on the show's own time, not the window's, so it
	// does not jump where one window gives way to the next.
	f.Glow = Breathe(t, glowBreathe)
	return f
}

// arrival is how a continuous show arrives, if it does at all.
func arrival(fx Effects) (entrance, bool) {
	switch {
	case fx.CRT():
		return enterPowerOn, true
	case fx.Glitch():
		return enterGlitch, true
	}
	return 0, false
}

// program is the run showing now. Entrances and exits step through every kind
// with strides coprime to their counts, so consecutive runs never repeat one
// and every kind turns up.
func (a *Animator) program(o Opts) program {
	seed, cycle := a.seq.Seed(), a.seq.Cycle()
	en := entrance((cycle*3 + int(seed%uint32(entranceCount))) % int(entranceCount))
	ex := exit((cycle*2 + int((seed>>8)%uint32(exitCount))) % int(exitCount))
	en, ex = allowed(en, ex, o.Effects)
	dwell := time.Duration(ClampDwell(o.Dwell)) * time.Second
	if o.Hold > 0 {
		dwell = o.Hold
	}
	pg := program{
		poster:  o.Poster,
		cycle:   cycle,
		seed:    texteffect.Hash(seed, uint32(cycle), 0x4AC4),
		enter:   en,
		exit:    ex,
		enterD:  en.duration(),
		hold:    dwell,
		exitD:   ex.duration(),
		animate: o.Animate,
	}
	if !o.Animate {
		pg.hold = max(dwell, SlowDwell)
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

func (pg program) entering(f *Frame, t time.Duration) {
	p := texteffect.ProgressOf(t, pg.enterD)
	switch pg.enter {
	case enterPowerOn:
		PowerOn(&f.Signal, p)
	case enterGlitch:
		TearIn(&f.Signal, p, pg.seed, t)
	case enterIgnite:
		Ignite(&f.Signal, p, pg.seed)
	case enterDissolve:
		DissolveIn(&f.Signal, p)
	}
}

// holding is the scene playing: the halo breathes and, with glitch on, a few
// short signal glitches tear the picture and flare its fringes.
func (pg program) holding(f *Frame, t time.Duration, fx Effects) {
	f.Glow = Breathe(t, glowBreathe)
	if fx.Glitch() {
		Bursts(&f.Signal, pg.seed, pg.hold, t, burstDur, maxBursts, 0.12, 0.88, 0.4)
	}
}

func (pg program) leaving(f *Frame, t time.Duration) {
	p := texteffect.ProgressOf(t, pg.exitD)
	switch pg.exit {
	case exitPowerOff:
		PowerOff(&f.Signal, p)
	case exitGlitch:
		TearOut(&f.Signal, p, pg.seed, t)
	case exitDissolve:
		DissolveOut(&f.Signal, p)
	}
}
