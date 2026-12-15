package systemd

import (
	"testing"
	"time"

	"github.com/databeast/cyberhud/display/modes/systemd/source"
	"github.com/databeast/cyberhud/display/surface/texteffect"
)

func ladderSnap(complete bool, states ...source.StageState) source.Snapshot {
	labels := []string{"local-fs", "sysinit", "basic", "network", "multi-user"}
	s := source.Snapshot{BootComplete: complete, BootTime: 7500 * time.Millisecond}
	for i, st := range states {
		s.Stages = append(s.Stages, source.Stage{Label: labels[i], State: st})
	}
	return s
}

func TestAnimatorSettledFrameIsPlain(t *testing.T) {
	var a animator
	snap := ladderSnap(false, source.StageDone, source.StageActive, source.StagePending)
	f := a.frame(snap, time.Time{}, true)
	want := []string{"[*] local-fs", "[>] sysinit", "[ ] basic"}
	for i, w := range want {
		if f.Rows[i].Text != w || f.Rows[i].Fade != texteffect.Visible {
			t.Errorf("row %d = %+v, want %q visible", i, f.Rows[i], w)
		}
	}
	if f.Footer.Text != "" {
		t.Errorf("unanimated in-progress footer = %q, want empty (no ticking on slow panels)", f.Footer.Text)
	}
}

func TestAnimatorEntranceResolvesAndSettles(t *testing.T) {
	var a animator
	t0 := time.Unix(1000, 0)
	snap := ladderSnap(false, source.StageDone, source.StageDone, source.StagePending)
	a.observe(snap, t0)
	f := a.frame(snap, t0, true)
	if f.Rows[0].Fade != texteffect.Gone {
		t.Errorf("first row at entrance start fade = %v, want Gone", f.Rows[0].Fade)
	}
	if f.Rows[2].Text == "[ ] basic" {
		t.Error("label should still be scrambled at entrance start")
	}
	later := t0.Add(2 * time.Second)
	a.observe(snap, later)
	f = a.frame(snap, later, true)
	if f.Rows[2].Text != "[ ] basic" || f.Rows[2].Fade != texteffect.Visible {
		t.Errorf("settled row = %+v", f.Rows[2])
	}
}

func TestAnimatorShutdownFrameHasNoBootCounter(t *testing.T) {
	var a animator
	t0 := time.Unix(1000, 0)
	snap := source.Snapshot{
		Shutdown: source.ShutdownReboot,
		Stages:   []source.Stage{source.ShutdownReboot.Stage()},
		Uptime:   90 * time.Second,
	}
	a.observe(snap, t0)
	later := t0.Add(2 * time.Second)
	a.observe(snap, later)
	f := a.frame(snap, later, true)
	if len(f.Rows) != 1 || (f.Rows[0].Text != "[>] rebooting..." && f.Rows[0].Text != "[ ] rebooting...") {
		t.Fatalf("rows = %+v, want the single rebooting stage", f.Rows)
	}
	if f.Footer.Text != "" || f.Footer.Count != nil {
		t.Errorf("shutdown footer = %+v, want empty", f.Footer)
	}
	if f.Complete {
		t.Error("a shutdown frame must not read as boot complete")
	}
}

func TestAnimatorStateChangeRescrambles(t *testing.T) {
	var a animator
	t0 := time.Unix(1000, 0)
	a.observe(ladderSnap(false, source.StageDone, source.StagePending), t0)
	t1 := t0.Add(3 * time.Second)
	snap := ladderSnap(false, source.StageDone, source.StageActive)
	a.observe(snap, t1)
	if got := a.frame(snap, t1, true).Rows[1].Text; got == "[>] sysinit" {
		t.Error("a rung that just changed state should re-resolve its label")
	}
	t2 := t1.Add(time.Second)
	a.observe(snap, t2)
	if got := a.frame(snap, t2, true).Rows[1].Text; got != "[>] sysinit" && got != "[ ] sysinit" {
		t.Errorf("resolved active rung = %q", got)
	}
}

func TestAnimatorReachedRungsRecedeSlowly(t *testing.T) {
	var a animator
	t0 := time.Unix(1000, 0)
	a.observe(ladderSnap(false, source.StageActive), t0)
	t1 := t0.Add(5 * time.Second)
	snap := ladderSnap(false, source.StageDone)
	a.observe(snap, t1)
	if f := a.frame(snap, t1, true).Rows[0].Fade; f != texteffect.Visible {
		t.Errorf("just-reached rung fade = %v, want Visible", f)
	}
	mid := a.frame(snap, t1.Add(doneFadeDur/2), true).Rows[0].Fade
	if mid <= 0 || mid >= doneFloor {
		t.Errorf("halfway fade = %v, want between 0 and %v", mid, doneFloor)
	}
	if f := a.frame(snap, t1.Add(2*doneFadeDur), true).Rows[0].Fade; f != doneFloor {
		t.Errorf("settled reached rung fade = %v, want floor %v", f, doneFloor)
	}
}

func TestAnimatorSweepsReachedRungAndCompletion(t *testing.T) {
	var a animator
	t0 := time.Unix(1000, 0)
	first := ladderSnap(false, source.StageDone, source.StageActive)
	a.observe(first, t0)
	if s := a.frame(first, t0.Add(3*time.Second), true).Rows[0].Sweep; s != 0 {
		t.Errorf("rung already done at start must not sweep, got %v", s)
	}
	t1 := t0.Add(5 * time.Second)
	done := ladderSnap(true, source.StageDone, source.StageDone)
	a.observe(done, t1)
	mid := a.frame(done, t1.Add(rowSweepDur/2), true)
	if mid.Rows[1].Sweep <= 0 || mid.Rows[1].Sweep >= 1 {
		t.Errorf("just-reached rung sweep = %v, want mid-pass", mid.Rows[1].Sweep)
	}
	if mid.PanelSweep <= 0 || mid.PanelSweep >= 1 {
		t.Errorf("completion panel sweep = %v, want mid-pass", mid.PanelSweep)
	}
	if f := a.frame(done, t1.Add(2*time.Second), true); f.Rows[1].Sweep != 1 || f.PanelSweep != 1 {
		t.Errorf("sweeps must finish: row %v panel %v", f.Rows[1].Sweep, f.PanelSweep)
	}
}

func TestAnimatorEffectsCanBeSwitchedOff(t *testing.T) {
	var off source.Effects
	for _, k := range source.EffectKeys {
		k.Set(&off, false)
	}
	var a animator
	t0 := time.Unix(1000, 0)
	a.observe(ladderSnap(false, source.StageDone, source.StagePending), t0)
	t1 := t0.Add(3 * time.Second)
	snap := ladderSnap(false, source.StageDone, source.StageActive)
	a.observe(snap, t1)
	for _, at := range []time.Time{t0, t1.Add(100 * time.Millisecond), t1.Add(400 * time.Millisecond)} {
		f := a.frameWith(snap, at, frameOpts{Animate: true, Floor: doneFloor, Effects: off})
		if f.Rows[1].Text != "[>] sysinit" {
			t.Errorf("decrypt and blink off: row text = %q at %v", f.Rows[1].Text, at.Sub(t0))
		}
		for _, r := range f.Rows {
			if r.Fade != texteffect.Visible || r.Sweep != 0 {
				t.Errorf("fade and sweep off: row %+v", r)
			}
		}
		if f.Footer.Count != nil || f.Footer.Fade != texteffect.Visible {
			t.Errorf("odometer and fade off: footer %+v", f.Footer)
		}
		if !f.ActiveLit {
			t.Error("blink off: the active marker must stay lit")
		}
	}
	done := ladderSnap(true, source.StageDone, source.StageDone)
	a.observe(done, t1.Add(time.Second))
	f := a.frameWith(done, t1.Add(1500*time.Millisecond), frameOpts{Animate: true, Floor: doneFloor, Effects: off})
	if f.PanelSweep != 0 || f.Footer.Text != "UP 7.5s" || f.Footer.Count != nil {
		t.Errorf("completion with effects off: panel sweep %v footer %+v", f.PanelSweep, f.Footer)
	}
}

func TestAnimatorChromeExtendsAndRetracts(t *testing.T) {
	var a animator
	t0 := time.Unix(1000, 0)
	snap := ladderSnap(true, source.StageDone)
	a.observe(snap, t0)
	if r := a.frame(snap, t0, true).ChromeRetract; r != 1 {
		t.Errorf("chrome at entrance start = %v, want fully retracted", r)
	}
	if r := a.frame(snap, t0.Add(3*time.Second), true).ChromeRetract; r != 0 {
		t.Errorf("chrome mid-hold = %v, want fully shown", r)
	}
	if r := a.frame(snap, t0.Add(source.BootHold), true).ChromeRetract; r != 1 {
		t.Errorf("chrome at end of hold = %v, want retracted", r)
	}
	if r := a.frame(snap, time.Time{}, true).ChromeRetract; r != 0 {
		t.Errorf("settled frame chrome = %v, want shown", r)
	}
}

func TestAnimatorCompletionFooterAndOutro(t *testing.T) {
	var a animator
	t0 := time.Unix(1000, 0)
	done := ladderSnap(true, source.StageDone, source.StageDone)
	a.observe(done, t0)
	if f := a.frame(done, t0.Add(2*time.Second), true); f.Footer.Text != "UP 7.5s" || f.Footer.Fade != texteffect.Visible {
		t.Errorf("footer mid-hold = %+v", f.Footer)
	}
	if c := a.frame(done, t0.Add(countUpDur/2), true).Footer.Count; c == nil || c.Value <= 0 || c.Value >= 7.5 {
		t.Errorf("boot time mid count-up = %+v, want between 0 and 7.5", c)
	}
	if c := a.frame(done, t0.Add(2*countUpDur), true).Footer.Count; c == nil || c.Value != 7.5 {
		t.Errorf("boot time after count-up = %+v, want 7.5", c)
	}
	end := a.frame(done, t0.Add(source.BootHold), true)
	if end.Footer.Fade != texteffect.Gone || end.Rows[0].Fade != texteffect.Gone {
		t.Errorf("at the end of the hold everything should be faded out: %+v", end)
	}
}
