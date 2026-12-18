package attract_slogans

import (
	"time"

	"github.com/databeast/cyberhud/display/modes/attract_slogans/source"
	kit "github.com/databeast/cyberhud/display/modes/attractkit"
	"github.com/databeast/cyberhud/display/surface/texteffect"
)

// Timing of the slogan show. Each slogan runs a program: an entrance, a hold,
// an exit and a short dark gap. Every effect is a pure function of the time
// into the program; the kit's sequencer only remembers which program is
// showing and when it began, and the animator which slogan comes next.
const (
	// gap is the dark pause between one slogan leaving and the next arriving.
	gap = 400 * time.Millisecond
	// holdBase and holdPerRune set the reading time: a slogan is held at least
	// the policy's dwell, and longer when it is long.
	holdBase    = 1500 * time.Millisecond
	holdPerRune = 100 * time.Millisecond
	// burstDur is one signal glitch while a slogan is held; maxBursts the most
	// a hold gets.
	burstDur  = 260 * time.Millisecond
	maxBursts = 2
	// cursorBlink is the half-period of the block cursor left after typing.
	cursorBlink = 530 * time.Millisecond
	// glowBreathe is the period of the halo's slow pulse while held.
	glowBreathe = 3200 * time.Millisecond
)

// slowDwell is the shortest a slow (e-paper) panel holds a slogan.
const slowDwell = kit.SlowDwell

// entrance is how a slogan arrives.
type entrance int

const (
	enterDecrypt  entrance = iota // resolves out of scrambled glyphs
	enterType                     // typed out behind a block cursor
	enterDissolve                 // dissolves in
	enterScan                     // drawn in behind a scanning beam
	enterPowerOn                  // a tube warming up: dot, line, picture
	enterIgnite                   // a neon tube striking
	enterGlitch                   // tears in through a breaking signal
	entranceCount
)

// exit is how a slogan leaves.
type exit int

const (
	exitDissolve exit = iota // dissolves away
	exitPowerOff             // the tube switches off: line, dot, dark
	exitGlitch               // tears apart
	exitScramble             // decays back into scrambled glyphs
	exitScan                 // wiped by a scanning beam
	exitCount
)

func (e entrance) duration(runes int) time.Duration {
	switch e {
	case enterType:
		return min(2800*time.Millisecond, 250*time.Millisecond+40*time.Millisecond*time.Duration(runes))
	case enterDissolve:
		return 900 * time.Millisecond
	case enterScan:
		return 1100 * time.Millisecond
	case enterPowerOn:
		return 800 * time.Millisecond
	case enterIgnite:
		return 1400 * time.Millisecond
	case enterGlitch:
		return 1000 * time.Millisecond
	}
	return 1200 * time.Millisecond // decrypt
}

func (e exit) duration() time.Duration {
	switch e {
	case exitPowerOff:
		return 700 * time.Millisecond
	case exitGlitch:
		return 650 * time.Millisecond
	case exitScan:
		return 900 * time.Millisecond
	}
	return 800 * time.Millisecond // dissolve, scramble
}

// program is one slogan's run.
type program struct {
	text    string
	runes   int
	cycle   int
	seed    uint32
	enter   entrance
	exit    exit
	enterD  time.Duration
	hold    time.Duration
	exitD   time.Duration
	animate bool
}

// length is the whole program, gap included. A slow panel holds the slogan
// still for the whole of it.
func (pg program) length() time.Duration {
	if !pg.animate {
		return pg.hold
	}
	return pg.enterD + pg.hold + pg.exitD + gap
}

// animator is the per-instance memory of the show: the kit's sequencer (seed,
// run and when it began) and the order slogans come in.
type animator struct {
	seq       kit.Sequencer
	order     []int
	orderKind string
	round     int
	pos       int // position in order of the slogan showing
}

// frameOpts is how a frame is resolved for one panel and policy.
type frameOpts struct {
	// Animate is false on a slow panel: settled frames only.
	Animate bool
	Policy  source.Policy
	Slogans []string
}

// frame resolves the show at now. It is idempotent for a given instant, so
// the cache key and BuildView can both call it in one frame. A zero now (no
// frame instant) is the settled first slogan and records nothing.
func (a *animator) frame(now time.Time, o frameOpts) source.Frame {
	list := o.Slogans
	if len(list) == 0 {
		return source.Frame{Cursor: -1, Settled: true}
	}
	if now.IsZero() {
		return settled(list[0], 0)
	}
	a.seq.Begin(now)
	a.keepOrder(len(list), o.Policy.Order)
	into := a.seq.Advance(now,
		func() time.Duration { return a.program(list, o).length() },
		func() { a.next(len(list), o.Policy.Order) })
	pg := a.program(list, o)
	if !o.Animate {
		return settled(pg.text, pg.cycle)
	}
	return pg.at(into, o.Policy.Effects)
}

// keepOrder keeps the order in step with the list and the policy.
func (a *animator) keepOrder(n int, kind string) {
	if len(a.order) != n || a.orderKind != kind {
		a.order = a.buildOrder(n, kind)
		a.orderKind = kind
		a.pos = 0
	}
}

func (a *animator) next(n int, kind string) {
	a.pos++
	if a.pos >= len(a.order) {
		a.round++
		a.pos = 0
		a.order = a.buildOrder(n, kind)
	}
}

// buildOrder is the order of one round: list order, or a shuffle drawn fresh
// for each round.
func (a *animator) buildOrder(n int, kind string) []int {
	order := make([]int, n)
	for i := range order {
		order[i] = i
	}
	if kind == "sequential" {
		return order
	}
	for i := n - 1; i > 0; i-- {
		j := int(texteffect.Hash(a.seq.Seed(), uint32(a.round), uint32(i)) % uint32(i+1))
		order[i], order[j] = order[j], order[i]
	}
	return order
}

// program is the run of the slogan showing now. Entrances and exits step
// through every kind with strides coprime to their counts, so consecutive
// slogans never repeat one and every kind turns up.
func (a *animator) program(list []string, o frameOpts) program {
	text := list[a.order[a.pos]]
	runes := len([]rune(text))
	seed, cycle := a.seq.Seed(), a.seq.Cycle()
	en := entrance((cycle*3 + int(seed%uint32(entranceCount))) % int(entranceCount))
	ex := exit((cycle*2 + int((seed>>8)%uint32(exitCount))) % int(exitCount))
	en, ex = allowed(en, ex, o.Policy.Effects)
	dwell := time.Duration(clampDwell(o.Policy.Dwell)) * time.Second
	pg := program{
		text:    text,
		runes:   runes,
		cycle:   cycle,
		seed:    texteffect.Hash(seed, uint32(cycle), 0x5106),
		enter:   en,
		exit:    ex,
		enterD:  en.duration(runes),
		hold:    max(dwell, holdBase+holdPerRune*time.Duration(runes)),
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
			en = enterDecrypt
		}
		if ex == exitGlitch {
			ex = exitScramble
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

// settled is the still frame of a slogan.
func settled(text string, cycle int) source.Frame {
	return source.Frame{Final: text, Text: text, Cycle: cycle, Settled: true, Cursor: -1, Signal: kit.Signal{Glow: 1}}
}

// at resolves the program t into it.
func (pg program) at(t time.Duration, fx source.Effects) source.Frame {
	f := source.Frame{Final: pg.text, Text: pg.text, Cycle: pg.cycle, Cursor: -1, Signal: kit.Signal{Glow: 1}}
	visible := pg.enterD + pg.hold + pg.exitD
	f.Scroll = texteffect.ProgressOf(t, visible)
	switch {
	case t < pg.enterD:
		pg.entering(&f, t)
	case t < pg.enterD+pg.hold:
		pg.holding(&f, t-pg.enterD, fx)
	case t < visible:
		pg.leaving(&f, t-pg.enterD-pg.hold)
	default:
		f.Text = ""
		f.Fade = texteffect.Gone
	}
	return f
}

// entering is the slogan arriving: the kit's transitions for the picture,
// with the text decrypting, typing or scanning in on top.
func (pg program) entering(f *source.Frame, t time.Duration) {
	p := texteffect.ProgressOf(t, pg.enterD)
	switch pg.enter {
	case enterDecrypt:
		f.Text = texteffect.Decrypt(pg.text, p, pg.seed)
		f.Fade = texteffect.FadeIn(p * 4)
		f.Glow = float64(p)
	case enterType:
		f.Text = texteffect.Typewriter(pg.text, p)
		f.Cursor = texteffect.RevealCount(pg.runes, p)
		f.CursorLit = true
	case enterDissolve:
		kit.DissolveIn(&f.Signal, p)
	case enterScan:
		f.ScanMode = source.ScanReveal
		f.Scan = p
	case enterPowerOn:
		kit.PowerOn(&f.Signal, p)
	case enterIgnite:
		kit.Ignite(&f.Signal, p, pg.seed)
	case enterGlitch:
		kit.TearIn(&f.Signal, p, pg.seed, t)
		f.Text = texteffect.Decrypt(pg.text, p*1.5, pg.seed)
	}
}

// holding is the slogan held: the halo breathes, a typed slogan keeps its
// cursor blinking, and with glitch on a few short signal glitches tear it and
// scramble its tail.
func (pg program) holding(f *source.Frame, t time.Duration, fx source.Effects) {
	f.Glow = kit.Breathe(t, glowBreathe)
	if pg.enter == enterType {
		f.Cursor = pg.runes
		f.CursorLit = (t/cursorBlink)%2 == 0
	}
	if !fx.Glitch() {
		return
	}
	if k, i, ok := kit.Bursts(&f.Signal, pg.seed, pg.hold, t, burstDur, maxBursts, 0.15, 0.85, 0.5); ok {
		f.Text = texteffect.Decrypt(pg.text, texteffect.Progress(1-0.35*k), pg.seed+uint32(i))
	}
}

// leaving is the slogan going: the kit's transitions for the picture, with
// the text scrambling or scanning out on top.
func (pg program) leaving(f *source.Frame, t time.Duration) {
	p := texteffect.ProgressOf(t, pg.exitD)
	switch pg.exit {
	case exitDissolve:
		kit.DissolveOut(&f.Signal, p)
	case exitPowerOff:
		kit.PowerOff(&f.Signal, p)
	case exitGlitch:
		kit.TearOut(&f.Signal, p, pg.seed, t)
		f.Text = texteffect.Decrypt(pg.text, 1-p*0.8, pg.seed^0xE2)
	case exitScramble:
		f.Text = texteffect.Decrypt(pg.text, 1-p, pg.seed^0x5C)
		f.Fade = texteffect.FadeOut((p - 0.6) / 0.4)
	case exitScan:
		f.ScanMode = source.ScanErase
		f.Scan = p
	}
}
