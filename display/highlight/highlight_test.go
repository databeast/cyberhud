package highlight

import (
	"testing"
	"time"

	"github.com/databeast/cyberhud/display/surface/texteffect"
)

func TestSlowPanelDrawsPlainRow(t *testing.T) {
	s := Settings{Select: SelectDecrypt, Idle: IdlePulse}
	for _, since := range []time.Duration{0, 100 * time.Millisecond, 5 * time.Second} {
		if got := Apply(s, "System", since, false, 1); got != Plain("System") {
			t.Errorf("slow panel at %v = %+v, want plain", since, got)
		}
	}
}

func TestSelectEffectsSettleOnTheLabel(t *testing.T) {
	for _, sel := range []Select{SelectDecrypt, SelectTypewriter, SelectFlicker, SelectSweep} {
		s := Settings{Select: sel, Idle: IdleNone}
		if got := Apply(s, "System", sel.Duration(), true, 1); got != Plain("System") {
			t.Errorf("%s at its end = %+v, want plain", sel, got)
		}
	}
}

func TestSelectEffectsChangeTheRowWhilePlaying(t *testing.T) {
	mid := func(sel Select) Row {
		return Apply(Settings{Select: sel, Idle: IdleNone}, "System", sel.Duration()/4, true, 1)
	}
	if r := mid(SelectDecrypt); r.Text == "System" || len(r.Text) != len("System") {
		t.Errorf("decrypt mid-effect text = %q, want a scramble of the same length", r.Text)
	}
	if r := mid(SelectTypewriter); len(r.Text) >= len("System") {
		t.Errorf("typewriter mid-effect text = %q, want a prefix", r.Text)
	}
	if r := mid(SelectSweep); r.Bar <= 0 || r.Bar >= 1 {
		t.Errorf("sweep mid-effect bar = %v, want partial", r.Bar)
	}
}

func TestIdlePulseBreathes(t *testing.T) {
	s := Settings{Select: SelectNone, Idle: IdlePulse}
	if f := Apply(s, "x", 0, true, 1).Fade; f != texteffect.Visible {
		t.Errorf("pulse at rest start fade = %v, want visible", f)
	}
	if f := Apply(s, "x", pulsePeriod/2, true, 1).Fade; f < pulseDepth*0.99 {
		t.Errorf("pulse at half period fade = %v, want %v", f, pulseDepth)
	}
}

func TestIdleScanCrossesTheBar(t *testing.T) {
	s := Settings{Select: SelectNone, Idle: IdleScan}
	a := Apply(s, "x", scanPeriod/4, true, 1).Scan
	b := Apply(s, "x", scanPeriod/2, true, 1).Scan
	if a < 0 || b <= a || b > 1 {
		t.Errorf("scan positions %v then %v, want increasing within [0, 1]", a, b)
	}
}

func TestIdleWaitsForTheSelectEffect(t *testing.T) {
	s := Settings{Select: SelectSweep, Idle: IdleScan}
	if got := Apply(s, "x", SelectSweep.Duration()/2, true, 1).Scan; got >= 0 {
		t.Errorf("scan during the sweep = %v, want none", got)
	}
}
