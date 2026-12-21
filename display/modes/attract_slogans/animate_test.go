package attract_slogans

import (
	"strings"
	"testing"
	"time"

	"github.com/databeast/cyberhud/display/modes/attract_slogans/source"
)

var t0 = time.Date(2024, 1, 15, 12, 0, 0, 0, time.UTC)

func showOpts(list ...string) frameOpts {
	return frameOpts{Animate: true, Policy: source.DefaultPolicy(), Slogans: list}
}

// Playing the show forward visits every slogan once per round, and its frames
// at an instant do not depend on how often that instant is asked about.
func TestShowCyclesThroughEverySlogan(t *testing.T) {
	list := []string{"ALPHA", "BRAVO", "CHARLIE", "DELTA"}
	var a animator
	seen := map[string]bool{}
	last := -1
	for now := t0; now.Before(t0.Add(2 * time.Minute)); now = now.Add(50 * time.Millisecond) {
		f := a.frame(now, showOpts(list...))
		if again := a.frame(now, showOpts(list...)); again != f {
			t.Fatalf("frame at %v not idempotent", now)
		}
		if f.Cycle != last {
			last = f.Cycle
			if f.Cycle < len(list) {
				seen[f.Final] = true
			}
		}
	}
	if len(seen) != len(list) {
		t.Fatalf("first round showed %d of %d slogans: %v", len(seen), len(list), seen)
	}
}

// Consecutive slogans use different entrances and exits.
func TestEntrancesAndExitsVary(t *testing.T) {
	a := animator{}
	o := showOpts("ONE", "TWO", "THREE")
	a.seq.Begin(t0)
	a.keepOrder(3, o.Policy.Order)
	length := func() time.Duration { return a.program(o.Slogans, o).length() }
	prev := a.program(o.Slogans, o)
	now := t0
	for i := 0; i < 20; i++ {
		// One program's length on is the next cycle, as frame advances it.
		now = now.Add(length())
		a.seq.Advance(now, length, func() { a.next(3, o.Policy.Order) })
		pg := a.program(o.Slogans, o)
		if pg.enter == prev.enter || pg.exit == prev.exit {
			t.Fatalf("cycle %d repeats the previous entrance or exit", pg.cycle)
		}
		prev = pg
	}
}

// Every entrance ends on the slogan whole, and the text it shows on the way
// always lines up with the final slogan (same runes in place, or a prefix).
func TestEntrancesResolveToTheSlogan(t *testing.T) {
	text := "HACK THE\nPLANET!"
	for en := entrance(0); en < entranceCount; en++ {
		pg := program{text: text, runes: len([]rune(text)), seed: 9, enter: en, exit: exitDissolve,
			enterD: en.duration(15), hold: 3 * time.Second, exitD: time.Second, animate: true}
		for at := time.Duration(0); at <= pg.enterD; at += 20 * time.Millisecond {
			f := pg.at(at, source.Effects{})
			if !alignsWith(f.Text, text) {
				t.Fatalf("entrance %d at %v: %q does not line up with %q", en, at, f.Text, text)
			}
		}
		if f := pg.at(pg.enterD+time.Millisecond, source.Effects{}); f.Text != text || f.Fade != 0 || f.Collapse != 0 {
			t.Fatalf("entrance %d did not settle: %+v", en, f)
		}
	}
}

func alignsWith(shown, final string) bool {
	s, f := []rune(shown), []rune(final)
	if len(s) < len(f) {
		return strings.HasPrefix(final, shown)
	}
	if len(s) != len(f) {
		return false
	}
	for i := range f {
		if (f[i] == ' ' || f[i] == '\n') != (s[i] == ' ' || s[i] == '\n') {
			return false
		}
	}
	return true
}

// A slow panel holds one still slogan for at least slowDwell.
func TestSlowPanelHoldsStill(t *testing.T) {
	var a animator
	o := showOpts("ONE", "TWO")
	o.Animate = false
	first := a.frame(t0, o)
	if !first.Settled || first.Text != first.Final {
		t.Fatalf("slow frame not settled: %+v", first)
	}
	if f := a.frame(t0.Add(slowDwell-time.Millisecond), o); f.Cycle != first.Cycle {
		t.Fatal("slow panel changed slogan before slowDwell")
	}
	if f := a.frame(t0.Add(slowDwell), o); f.Cycle == first.Cycle {
		t.Fatal("slow panel never moved on")
	}
}

// Switching an effect off removes the kinds that rely on it.
func TestEffectSwitchesRemoveKinds(t *testing.T) {
	fx := source.Effects{NoCRT: true, NoGlitch: true}
	for en := entrance(0); en < entranceCount; en++ {
		for ex := exit(0); ex < exitCount; ex++ {
			e, x := allowed(en, ex, fx)
			if e == enterPowerOn || e == enterGlitch || x == exitPowerOff || x == exitGlitch {
				t.Fatalf("allowed(%d, %d) kept a switched-off kind: %d, %d", en, ex, e, x)
			}
		}
	}
}
