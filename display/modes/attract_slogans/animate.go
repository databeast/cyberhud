package attract_slogans

import (
	"math"
	"time"

	"github.com/databeast/cyberhud/display/modes/attract_slogans/source"
	kit "github.com/databeast/cyberhud/display/modes/attractkit"
	"github.com/databeast/cyberhud/display/surface/texteffect"
)

// Timing of the slogan show. Each slogan runs a program: an entrance, a hold,
// an exit and a short dark gap. Every effect is a pure function of the time
// into the program; the animator only remembers when the current one began.
const (
	// gap is the dark pause between one slogan leaving and the next arriving.
	gap = 400 * time.Millisecond
	// holdBase and holdPerRune set the reading time: a slogan is held at least
	// the policy's dwell, and longer when it is long.
	holdBase    = 1500 * time.Millisecond
	holdPerRune = 100 * time.Millisecond
	// slowDwell is the shortest a slow (e-paper) panel holds a slogan: every
	// change costs it a full refresh.
	slowDwell = 30 * time.Second
	// burstDur is one signal glitch while a slogan is held; maxBursts the most
	// a hold gets.
	burstDur  = 260 * time.Millisecond
	maxBursts = 2
	// tearStep is how often a tear jumps to a new pattern.
	tearStep = 45 * time.Millisecond
	// cursorBlink is the half-period of the block cursor left after typing.
	cursorBlink = 530 * time.Millisecond
	// glowBreathe is the period of the halo's slow pulse while held.
	glowBreathe = 3200 * time.Millisecond
	// maxCatchUp bounds how many programs the animator steps through to catch
	// up after a long pause; beyond it, it restarts at the frame instant.
	maxCatchUp = 64
)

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

// animator is the per-instance memory of the show: the order slogans come in,
// which one is showing, and when its program began.
type animator struct {
	seeded    bool
	seed      uint32
	order     []int
	orderKind string
	round     int
	pos       int       // position in order of the slogan showing
	cycle     int       // slogans shown so far
	start     time.Time // when the showing slogan's program began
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
	a.begin(now, len(list), o.Policy.Order)
	pg := a.program(list, o)
	for guard := 0; now.Sub(a.start) >= pg.length(); guard++ {
		if guard >= maxCatchUp {
			a.start = now
			break
		}
		a.start = a.start.Add(pg.length())
		a.next(len(list), o.Policy.Order)
		pg = a.program(list, o)
	}
	if !o.Animate {
		return settled(pg.text, pg.cycle)
	}
	return pg.at(now.Sub(a.start), o.Policy.Effects)
}

// begin seeds the show from the first frame instant (so hardware shows vary
// and a snapshot's fixed clock gives a fixed show) and keeps the order in
// step with the list and the policy.
func (a *animator) begin(now time.Time, n int, kind string) {
	if !a.seeded {
		ns := uint64(now.UnixNano())
		a.seed = uint32(ns) ^ uint32(ns>>32)
		a.start = now
		a.seeded = true
	}
	if len(a.order) != n || a.orderKind != kind {
		a.order = a.buildOrder(n, kind)
		a.orderKind = kind
		a.pos = 0
	}
}

func (a *animator) next(n int, kind string) {
	a.cycle++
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
		j := int(texteffect.Hash(a.seed, uint32(a.round), uint32(i)) % uint32(i+1))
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
	en := entrance((a.cycle*3 + int(a.seed%uint32(entranceCount))) % int(entranceCount))
	ex := exit((a.cycle*2 + int((a.seed>>8)%uint32(exitCount))) % int(exitCount))
	en, ex = allowed(en, ex, o.Policy.Effects)
	dwell := time.Duration(clampDwell(o.Policy.Dwell)) * time.Second
	pg := program{
		text:    text,
		runes:   runes,
		cycle:   a.cycle,
		seed:    texteffect.Hash(a.seed, uint32(a.cycle), 0x5106),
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

// tearSeed is the tear pattern at t: it jumps every tearStep.
func (pg program) tearSeed(t time.Duration, salt uint32) uint32 {
	return texteffect.Hash(pg.seed, salt, uint32(t/tearStep))
}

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
		f.Fade = texteffect.FadeIn(p.Ease())
		f.Glow = float64(p)
	case enterScan:
		f.ScanMode = source.ScanReveal
		f.Scan = p
	case enterPowerOn:
		f.Collapse = 1 - p
	case enterIgnite:
		f.Fade = texteffect.Flicker(p, pg.seed)
		f.Glow = f.Fade.Opacity() * float64(p)
	case enterGlitch:
		f.Tear = 1 - float64(p.Ease())
		f.Chroma = 1 - float64(p)
		f.TearSeed = pg.tearSeed(t, 0xE1)
		f.Text = texteffect.Decrypt(pg.text, p*1.5, pg.seed)
		f.Fade = texteffect.Flicker(p, pg.seed^0xE1)
	}
}

func (pg program) holding(f *source.Frame, t time.Duration, fx source.Effects) {
	f.Glow = 0.8 + 0.2*math.Cos(2*math.Pi*float64(t)/float64(glowBreathe))
	if pg.enter == enterType {
		f.Cursor = pg.runes
		f.CursorLit = (t/cursorBlink)%2 == 0
	}
	if !fx.Glitch() {
		return
	}
	// A few short signal glitches, each in its own stretch of the hold so they
	// never overlap: the text tears, fringes flare, the tail scrambles.
	n := int(texteffect.Hash(pg.seed, 0xB0, 0) % (maxBursts + 1))
	for i := 0; i < n; i++ {
		r := float64(texteffect.Hash(pg.seed, 0xB1, uint32(i))%1000) / 1000
		at := time.Duration(float64(pg.hold) * (0.15 + 0.7*(float64(i)+0.8*r)/float64(n)))
		if t < at || t >= at+burstDur {
			continue
		}
		k := 1 - math.Abs(2*float64(t-at)/float64(burstDur)-1) // 0 → 1 → 0
		f.Tear = k * (0.5 + 0.5*r)
		f.Chroma = k
		f.TearSeed = pg.tearSeed(t, 0xB2+uint32(i))
		f.Text = texteffect.Decrypt(pg.text, texteffect.Progress(1-0.35*k), pg.seed+uint32(i))
	}
}

func (pg program) leaving(f *source.Frame, t time.Duration) {
	p := texteffect.ProgressOf(t, pg.exitD)
	switch pg.exit {
	case exitDissolve:
		f.Fade = texteffect.FadeOut(p.Ease())
		f.Glow = 1 - float64(p)
	case exitPowerOff:
		f.Collapse = p
	case exitGlitch:
		f.Tear = float64(p)
		f.Chroma = float64(p)
		f.TearSeed = pg.tearSeed(t, 0xE2)
		f.Text = texteffect.Decrypt(pg.text, 1-p*0.8, pg.seed^0xE2)
		f.Fade = texteffect.FadeOut((p - 0.55) / 0.45)
	case exitScramble:
		f.Text = texteffect.Decrypt(pg.text, 1-p, pg.seed^0x5C)
		f.Fade = texteffect.FadeOut((p - 0.6) / 0.4)
	case exitScan:
		f.ScanMode = source.ScanErase
		f.Scan = p
	}
}
