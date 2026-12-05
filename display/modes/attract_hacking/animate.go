package attract_hacking

import (
	"math"
	"sync"
	"time"

	"github.com/databeast/cyberhud/display/modes/attract_hacking/scenes"
	"github.com/databeast/cyberhud/display/modes/attract_hacking/source"
	"github.com/databeast/cyberhud/display/surface/texteffect"
)

// Timing of the show. Each scene runs a program: an entrance, the scene
// playing, an exit and a short dark gap. Every effect is a pure function of
// the time into the program; the animator only remembers when the current one
// began.
const (
	// gap is the dark pause between one scene leaving and the next arriving.
	gap = 300 * time.Millisecond
	// slowDwell is the shortest a slow (e-paper) panel holds a scene: every
	// change costs it a full refresh.
	slowDwell = 30 * time.Second
	// burstDur is one signal glitch while a scene plays; maxBursts the most
	// a scene gets.
	burstDur  = 280 * time.Millisecond
	maxBursts = 3
	// tearStep is how often a tear jumps to a new pattern.
	tearStep = 45 * time.Millisecond
	// glowBreathe is the period of the halo's slow pulse.
	glowBreathe = 3600 * time.Millisecond
	// maxCatchUp bounds how many programs the animator steps through to catch
	// up after a long pause; beyond it, it restarts at the frame instant.
	maxCatchUp = 64
)

// entrance is how a scene arrives.
type entrance int

const (
	enterPowerOn  entrance = iota // a tube warming up: dot, line, picture
	enterGlitch                   // tears in through a breaking signal
	enterIgnite                   // flickers on like a failing neon tube
	enterDissolve                 // dissolves in
	entranceCount
)

// exit is how a scene leaves.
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
	case enterGlitch:
		return 900 * time.Millisecond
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

// program is one scene's run.
type program struct {
	scene   scenes.Scene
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

// testScenes restricts the show to the named scenes, for tests that need to
// see a particular one. Nil is every scene.
var testScenes struct {
	sync.RWMutex
	ids []string
}

// SetScenesForTest restricts the show to the scenes with the given IDs; nil
// restores every scene.
func SetScenesForTest(ids []string) {
	testScenes.Lock()
	defer testScenes.Unlock()
	testScenes.ids = ids
}

// pool is the scenes the policy's flavor allows.
func pool(p source.Policy) []scenes.Scene {
	all := scenes.InFlavor(p.Flavor)
	testScenes.RLock()
	defer testScenes.RUnlock()
	if testScenes.ids == nil {
		return all
	}
	var out []scenes.Scene
	for _, s := range all {
		for _, id := range testScenes.ids {
			if s.ID == id {
				out = append(out, s)
			}
		}
	}
	return out
}

// animator is the per-instance memory of the show: the order scenes come in,
// which one is showing, and when its program began.
type animator struct {
	seeded bool
	seed   uint32
	order  []int
	flavor string
	size   int
	round  int
	pos    int       // position in order of the scene showing
	cycle  int       // scenes shown so far
	last   string    // ID of the scene before this one
	start  time.Time // when the showing scene's program began
}

// frameOpts is how a frame is resolved for one panel and policy.
type frameOpts struct {
	// Animate is false on a slow panel: settled frames only.
	Animate bool
	Policy  source.Policy
}

// frame resolves the show at now. It is idempotent for a given instant, so
// the cache key and BuildView can both call it in one frame. A zero now (no
// frame instant) is the settled first scene and records nothing.
func (a *animator) frame(now time.Time, o frameOpts) source.Frame {
	list := pool(o.Policy)
	if len(list) == 0 {
		return source.Frame{}
	}
	if now.IsZero() {
		return settled(program{scene: list[0], hold: slowDwell})
	}
	a.begin(now, list, o.Policy.Flavor)
	pg := a.program(list, o)
	for guard := 0; now.Sub(a.start) >= pg.length(); guard++ {
		if guard >= maxCatchUp {
			a.start = now
			break
		}
		a.start = a.start.Add(pg.length())
		a.next(list)
		pg = a.program(list, o)
	}
	if !o.Animate {
		return settled(pg)
	}
	return pg.at(now.Sub(a.start), o.Policy.Effects)
}

// begin seeds the show from the first frame instant (so hardware shows vary
// and a snapshot's fixed clock gives a fixed show) and keeps the order in
// step with the pool.
func (a *animator) begin(now time.Time, list []scenes.Scene, flavor string) {
	if !a.seeded {
		ns := uint64(now.UnixNano())
		a.seed = uint32(ns) ^ uint32(ns>>32)
		a.start = now
		a.seeded = true
	}
	if len(a.order) == 0 || a.size != len(list) || a.flavor != flavor {
		a.order = a.buildOrder(list)
		a.size, a.flavor = len(list), flavor
		a.pos = 0
	}
}

func (a *animator) next(list []scenes.Scene) {
	a.last = list[a.order[a.pos]].ID
	a.cycle++
	a.pos++
	if a.pos >= len(a.order) {
		a.round++
		a.pos = 0
		a.order = a.buildOrder(list)
	}
}

// buildOrder is the order of one round: a shuffle drawn fresh each round, in
// which every scene plays once. The scene that just played never opens the
// next round.
func (a *animator) buildOrder(list []scenes.Scene) []int {
	n := len(list)
	order := make([]int, n)
	for i := range order {
		order[i] = i
	}
	for i := n - 1; i > 0; i-- {
		j := int(texteffect.Hash(a.seed, uint32(a.round), uint32(i)) % uint32(i+1))
		order[i], order[j] = order[j], order[i]
	}
	if n > 1 && list[order[0]].ID == a.last {
		order[0], order[n-1] = order[n-1], order[0]
	}
	return order
}

// program is the run of the scene showing now. Entrances and exits step
// through every kind with strides coprime to their counts, so consecutive
// scenes never repeat one and every kind turns up.
func (a *animator) program(list []scenes.Scene, o frameOpts) program {
	en := entrance((a.cycle*3 + int(a.seed%uint32(entranceCount))) % int(entranceCount))
	ex := exit((a.cycle*2 + int((a.seed>>8)%uint32(exitCount))) % int(exitCount))
	en, ex = allowed(en, ex, o.Policy.Effects)
	dwell := time.Duration(clampDwell(o.Policy.Dwell)) * time.Second
	pg := program{
		scene:   list[a.order[a.pos]],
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
func allowed(en entrance, ex exit, fx source.Effects) (entrance, exit) {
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

func clampDwell(d int) int {
	if d <= 0 {
		return source.DefaultDwell
	}
	return min(max(d, source.MinDwell), source.MaxDwell)
}

// settled is the still frame of a scene: its poster moment, nothing moving.
func settled(pg program) source.Frame {
	return source.Frame{
		Scene:   pg.scene.ID,
		Cycle:   pg.cycle,
		Seed:    pg.seed,
		P:       pg.scene.Poster,
		T:       pg.scene.Poster * pg.hold.Seconds(),
		Settled: true,
		Glow:    1,
	}
}

// at resolves the program t into it.
func (pg program) at(t time.Duration, fx source.Effects) source.Frame {
	f := source.Frame{
		Scene: pg.scene.ID,
		Cycle: pg.cycle,
		Seed:  pg.seed,
		P:     math.Min(1, float64(t)/float64(pg.visible())),
		T:     t.Seconds(),
		Glow:  1,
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

func (pg program) entering(f *source.Frame, t time.Duration) {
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

func (pg program) holding(f *source.Frame, t time.Duration, fx source.Effects) {
	f.Glow = 0.8 + 0.2*math.Cos(2*math.Pi*float64(t)/float64(glowBreathe))
	if !fx.Glitch() {
		return
	}
	// A few short signal glitches, each in its own stretch of the scene so
	// they never overlap: the picture tears and the fringes flare.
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

func (pg program) leaving(f *source.Frame, t time.Duration) {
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
