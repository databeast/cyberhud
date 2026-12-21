package systemd

import (
	"fmt"
	"time"

	"github.com/databeast/cyberhud/display/modes/systemd/source"
	"github.com/databeast/cyberhud/display/surface/texteffect"
)

// Timing of the boot-ladder animation. Every effect is a pure function of the
// frame instant measured against a transition time the animator records; the
// animator itself only remembers when things changed.
const (
	// introStagger delays each rung's entrance after the one above it.
	introStagger = 250 * time.Millisecond
	// introFade is how long a rung takes to fade in on entrance.
	introFade = 1200 * time.Millisecond
	// doneFadeDur is how long a reached rung takes to recede to doneFloor, so the
	// eye follows the ladder's leading edge and the history sinks away.
	doneFadeDur = 4 * time.Second
	// doneFloor is how far a reached rung recedes: barely perceptible, not gone.
	doneFloor texteffect.Fade = 0.85
	// monoDoneFloor is the floor on 1-bit panels. A dissolve at 15% coverage is
	// scattered dots, not text; 40% still reads as a dimmed word.
	monoDoneFloor texteffect.Fade = 0.6
	// decryptDur is how long a label takes to resolve out of scrambled glyphs,
	// on entrance and whenever its rung changes state.
	decryptDur = 600 * time.Millisecond
	// footerDecrypt is how long the finished-boot readout ("UP 12.3s" or
	// "BOOT OK") takes to resolve when the odometer count-up is not used
	// (boot time unknown, or the odometer effect off).
	footerDecrypt = 900 * time.Millisecond
	// countUpDur is how long the boot time takes to count up on the odometer.
	countUpDur = 1600 * time.Millisecond
	// outroFade is the fade-out at the end of the boot hold, finishing as the
	// runtime hands the region to the next mode.
	outroFade = 700 * time.Millisecond
	// rowSweepDur is the scanline pass across a rung as it is reached.
	rowSweepDur = 550 * time.Millisecond
	// panelSweepDur is the full-panel scanline pass when boot completes.
	panelSweepDur = 1100 * time.Millisecond
	// chromeReveal is how long the corner brackets take to extend on entrance.
	chromeReveal = 1500 * time.Millisecond
	// blinkPeriod is the active rung's marker blink cycle; it shows for
	// blinkOn of each period.
	blinkPeriod = 500 * time.Millisecond
	blinkOn     = 350 * time.Millisecond
)

// Rung markers. ASCII only: the panel fonts have no other glyphs.
const (
	markPending = "[ ]"
	markActive  = "[>]"
	markDone    = "[*]"
	markFailed  = "[!]"
)

// animator is the per-instance memory the boot-ladder animation needs: when it
// first saw the ladder, and when each rung entered its current state.
type animator struct {
	started    time.Time
	states     []source.StageState
	since      []time.Time
	completeAt time.Time
	// uptimeBase/uptimeAt anchor the T+ counter so it ticks every frame even
	// though the host is only sampled every few frames.
	uptimeBase time.Duration
	uptimeAt   time.Time
}

// observe records rung transitions seen at now. It is idempotent for an
// unchanged snapshot, so calling it more than once in a frame is harmless. A
// zero now records nothing.
func (a *animator) observe(snap source.Snapshot, now time.Time) {
	if now.IsZero() {
		return
	}
	if a.started.IsZero() {
		a.started = now
		a.uptimeBase, a.uptimeAt = snap.Uptime, now
	}
	if len(a.states) != len(snap.Stages) {
		a.states = make([]source.StageState, len(snap.Stages))
		a.since = make([]time.Time, len(snap.Stages))
		for i, s := range snap.Stages {
			a.states[i], a.since[i] = s.State, now
		}
	}
	for i, s := range snap.Stages {
		if a.states[i] != s.State {
			a.states[i], a.since[i] = s.State, now
		}
	}
	switch {
	case snap.BootComplete && a.completeAt.IsZero():
		a.completeAt = now
		if !snap.CompletedAt.IsZero() {
			a.completeAt = snap.CompletedAt
		}
	case !snap.BootComplete:
		a.completeAt = time.Time{}
	}
}

// frame resolves the ladder at now. With animate false (a slow panel, or no
// frame instant) it returns the settled final frame: no scramble, no fades, no
// ticking counter.
func (a *animator) frame(snap source.Snapshot, now time.Time, animate bool) source.Frame {
	return a.frameWith(snap, now, frameOpts{Animate: animate, Floor: doneFloor, Effects: source.AllEffects()})
}

// frameOpts is how a frame is resolved for one panel and policy.
type frameOpts struct {
	// Animate is false on a slow panel: the settled frame, no effects at all.
	Animate bool
	// Floor is how far reached rungs recede (see doneFloor/monoDoneFloor).
	Floor texteffect.Fade
	// Effects are the policy's per-effect switches.
	Effects source.Effects
}

// frameWith resolves the ladder at now for one panel and policy.
func (a *animator) frameWith(snap source.Snapshot, now time.Time, o frameOpts) source.Frame {
	f := source.Frame{Complete: snap.BootComplete, ActiveLit: true}
	animate := o.Animate && !now.IsZero() && !a.started.IsZero()
	fx := o.Effects
	if animate && fx.Blink() {
		f.ActiveLit = now.Sub(a.started)%blinkPeriod < blinkOn
	}

	outro := texteffect.Visible
	if animate && fx.Fade() && snap.BootComplete && !a.completeAt.IsZero() {
		start := a.completeAt.Add(source.BootHold - outroFade)
		outro = texteffect.FadeOut(texteffect.NewProgress(now, start, outroFade))
	}

	for i, st := range snap.Stages {
		row := source.FrameRow{State: st.State, Marker: marker(st.State), Label: st.Label, Short: st.Short}
		if animate {
			row.Marker, row.Label, row.Short = a.animateRow(i, st, now, f.ActiveLit, fx.Decrypt())
			enter := a.started.Add(time.Duration(i) * introStagger)
			if fx.Fade() {
				intro := texteffect.FadeIn(texteffect.NewProgress(now, enter, introFade))
				row.Fade = maxFade(maxFade(intro, a.doneFade(i, st, now, enter, o.Floor)), outro)
			}
			if fx.Sweep() {
				row.Sweep = a.reachedSweep(i, st, now, enter)
			}
		}
		row.Text = row.Marker + " " + row.Label
		f.Rows = append(f.Rows, row)
	}

	f.Footer = a.footer(snap, now, animate, outro, fx)

	// Chrome extends out of the corners on entrance and draws back in with the
	// outro. The settled frame shows it fully.
	if animate {
		in := 1 - texteffect.NewProgress(now, a.started, chromeReveal).Ease()
		f.ChromeRetract = max(in, texteffect.Progress(outro))
		if fx.Sweep() && snap.BootComplete && !a.completeAt.IsZero() {
			f.PanelSweep = texteffect.NewProgress(now, a.completeAt, panelSweepDur)
		}
	}
	return f
}

// reachedSweep is the scanline pass over a rung that has just been reached. It
// plays only for a rung reached after its entrance, so rungs already done when
// the mode started do not all flash at once.
func (a *animator) reachedSweep(i int, st source.Stage, now, enter time.Time) texteffect.Progress {
	if st.State != source.StageDone || i >= len(a.since) || !a.since[i].After(enter.Add(introFade)) {
		return 0
	}
	return texteffect.NewProgress(now, a.since[i], rowSweepDur)
}

// animateRow is one rung's text at now: the marker (blinking while the rung is
// active) and both labels resolving out of scramble after the rung's entrance
// or its last state change, whichever is later. The blink is one shared phase
// (lit), so the marker and the pips of a compact layout blink together.
func (a *animator) animateRow(i int, st source.Stage, now time.Time, lit, decrypt bool) (mark, label, short string) {
	mark = marker(st.State)
	if st.State == source.StageActive && !lit {
		mark = markPending
	}
	if !decrypt {
		return mark, st.Label, st.Short
	}
	from := a.started.Add(time.Duration(i) * introStagger)
	if i < len(a.since) && a.since[i].After(from) {
		from = a.since[i]
	}
	p := texteffect.NewProgress(now, from, decryptDur)
	seed := uint32(i+1) * 7919
	return mark, texteffect.Decrypt(st.Label, p, seed), texteffect.Decrypt(st.Short, p, seed)
}

// doneFade slowly recedes a reached rung toward doneFloor. It starts when the
// rung was reached, or once its entrance has finished for a rung that was
// already reached when the mode started, so it never fights the fade-in.
func (a *animator) doneFade(i int, st source.Stage, now, enter time.Time, floor texteffect.Fade) texteffect.Fade {
	if st.State != source.StageDone || i >= len(a.since) {
		return texteffect.Visible
	}
	from := enter.Add(introFade)
	if a.since[i].After(from) {
		from = a.since[i]
	}
	return floor * texteffect.Fade(texteffect.NewProgress(now, from, doneFadeDur).Ease())
}

// footer is the line under the ladder: a live T+ counter while booting, the
// resolved boot time once complete, nothing while the host shuts down.
func (a *animator) footer(snap source.Snapshot, now time.Time, animate bool, outro texteffect.Fade, fx source.Effects) source.FrameRow {
	if snap.Shutdown != source.ShutdownNone {
		// A T+ boot counter has no meaning while the host goes down.
		return source.FrameRow{}
	}
	if snap.BootComplete {
		text, short := "BOOT OK", "OK"
		if snap.BootTime > 0 {
			text = fmt.Sprintf("UP %.1fs", snap.BootTime.Seconds())
			short = fmt.Sprintf("%.1fs", snap.BootTime.Seconds())
		}
		row := source.FrameRow{Text: text, Short: short, State: source.StageDone}
		if animate && !a.completeAt.IsZero() {
			row.Fade = outro
			if snap.BootTime > 0 && fx.Odometer() {
				// The boot time counts up on odometer wheels from zero.
				final := snap.BootTime.Seconds()
				p := texteffect.NewProgress(now, a.completeAt, countUpDur).Ease()
				row.Count = &source.Count{
					Prefix: "UP ", Suffix: "s", Decimals: 1,
					Digits: len(fmt.Sprintf("%d", int(final))),
					Value:  final * float64(p),
				}
			} else if fx.Decrypt() {
				p := texteffect.NewProgress(now, a.completeAt, footerDecrypt)
				row.Text = texteffect.Decrypt(text, p, 0xB007)
				row.Short = texteffect.Decrypt(short, p, 0xB007)
			}
		}
		return row
	}
	if !animate {
		// A ticking counter would refresh a slow panel every frame.
		return source.FrameRow{}
	}
	up := a.uptimeBase + now.Sub(a.uptimeAt)
	state := source.StageActive
	if snap.BootFailed {
		state = source.StageFailed
	}
	row := source.FrameRow{
		Text:  fmt.Sprintf("T+%4.1fs", up.Seconds()),
		Short: fmt.Sprintf("%4.1fs", up.Seconds()),
		State: state,
	}
	if fx.Fade() {
		enter := a.started.Add(time.Duration(len(snap.Stages)) * introStagger)
		row.Fade = texteffect.FadeIn(texteffect.NewProgress(now, enter, introFade))
	}
	if fx.Odometer() {
		// The live counter turns on odometer wheels: tenths spin, carries roll.
		row.Count = &source.Count{
			Prefix: "T+", Suffix: "s", Decimals: 1, Digits: 2, BlankLeading: true,
			Value: up.Seconds(),
		}
	}
	return row
}

func marker(s source.StageState) string {
	switch s {
	case source.StageActive:
		return markActive
	case source.StageDone:
		return markDone
	case source.StageFailed:
		return markFailed
	default:
		return markPending
	}
}

func maxFade(a, b texteffect.Fade) texteffect.Fade {
	if a > b {
		return a
	}
	return b
}
