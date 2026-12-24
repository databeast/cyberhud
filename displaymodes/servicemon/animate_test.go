package servicemon

import (
	"testing"
	"time"

	"github.com/databeast/cyberhud/display/surface/texteffect"
	"github.com/databeast/cyberhud/displaymodes/servicemon/source"
	"github.com/databeast/cyberhud/runtime/host"
)

// t0 is the instant the tests' frames start at.
var t0 = time.Date(2030, 1, 1, 12, 0, 0, 0, time.UTC)

func status(port host.Port, up bool) source.Status {
	return source.Status{Spec: source.Spec{Proto: host.ProtoTCP, Port: port}, Up: up, Process: "proc"}
}

var fast = frameOpts{
	Animate: true,
	Dwell:   6 * time.Second,
	Effects: source.AllEffects(),
	Cells:   source.RowOpts{Proto: true, Process: true},
}

func TestPortsPresentAtStartSettleInPlace(t *testing.T) {
	var a animator
	sts := []source.Status{status(22, true), status(80, false)}
	a.observe(sts, t0)
	for _, r := range a.rows(sts, t0.Add(time.Second), fast) {
		if r.Tint != source.TintNone || r.Fade != texteffect.Visible || r.Sweep != 0 {
			t.Errorf("%s was already in its state at start but animates: %+v", r.Key, r)
		}
	}
}

func TestChangeOfStateAnimates(t *testing.T) {
	var a animator
	a.observe([]source.Status{status(22, true), status(80, false)}, t0)
	changed := []source.Status{status(22, true), status(80, true)}
	at := t0.Add(5 * time.Second)
	a.observe(changed, at)

	rows := a.rows(changed, at.Add(200*time.Millisecond), fast)
	if r := rows[0]; r.Tint != source.TintNone || r.Sweep != 0 {
		t.Errorf("an unchanged port animated: %+v", r)
	}
	r := rows[1]
	if r.Tint != source.TintUp {
		t.Errorf("a port that came up has tint %v, want TintUp", r.Tint)
	}
	if r.Sweep <= 0 || r.Sweep >= 1 {
		t.Errorf("sweep = %v, want mid-pass", r.Sweep)
	}
	if r.Fade == texteffect.Visible {
		t.Error("a port that just changed should still be fading in")
	}

	settled := a.rows(changed, at.Add(10*time.Second), fast)[1]
	if settled.Tint != source.TintNone || settled.Sweep != 0 || settled.Fade != texteffect.Visible {
		t.Errorf("effects should be over after 10s: %+v", settled)
	}
}

func TestGoingDownFlashesDown(t *testing.T) {
	var a animator
	a.observe([]source.Status{status(22, true)}, t0)
	down := []source.Status{status(22, false)}
	a.observe(down, t0.Add(time.Second))
	if r := a.rows(down, t0.Add(time.Second+100*time.Millisecond), fast)[0]; r.Tint != source.TintDown {
		t.Errorf("tint = %v, want TintDown", r.Tint)
	}
}

func TestSlowPanelsAndSwitchedOffEffectsDoNotAnimate(t *testing.T) {
	var a animator
	a.observe([]source.Status{status(22, false)}, t0)
	up := []source.Status{status(22, true)}
	a.observe(up, t0.Add(time.Second))
	now := t0.Add(time.Second + 100*time.Millisecond)

	slow := fast
	slow.Animate = false
	if r := a.rows(up, now, slow)[0]; r.Tint != source.TintNone || r.Sweep != 0 || r.Fade != texteffect.Visible {
		t.Errorf("slow panel animated: %+v", r)
	}
	off := fast
	off.Effects = source.Effects{NoDecrypt: true, NoFade: true, NoFlash: true, NoSweep: true, NoBrackets: true}
	if r := a.rows(up, now, off)[0]; r.Tint != source.TintNone || r.Sweep != 0 || r.Fade != texteffect.Visible {
		t.Errorf("effects switched off still animated: %+v", r)
	}
}

func TestPagingTurnsAndHoldsTheChangedPage(t *testing.T) {
	keys := []string{"a", "b", "c", "d", "e", "f"}
	var a animator
	a.observe(nil, t0)
	if p, _ := a.page(keys, 3, t0.Add(time.Second), fast); p != 0 {
		t.Errorf("page at 1s = %d, want 0", p)
	}
	if p, _ := a.page(keys, 3, t0.Add(7*time.Second), fast); p != 1 {
		t.Errorf("page at 7s = %d, want 1", p)
	}
	if p, _ := a.page(keys, 6, t0.Add(7*time.Second), fast); p != 0 {
		t.Errorf("a list that fits one page should stay on page 0, got %d", p)
	}

	a.pin, a.pinAt = "f", t0.Add(20*time.Second)
	if p, _ := a.page(keys, 3, t0.Add(21*time.Second), fast); p != 1 {
		t.Errorf("the page of a change should be held, got page %d", p)
	}
}
