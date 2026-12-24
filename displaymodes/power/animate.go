package power

import (
	"fmt"
	"time"

	"github.com/databeast/cyberhud/display/surface/texteffect"
	"github.com/databeast/cyberhud/displaymodes/power/source"
)

// Timing of the mode's animation. Every effect is a pure function of the frame
// instant measured against a transition time the animator records; the
// animator only remembers when things changed.
const (
	// chromeReveal is how long the corner brackets take to extend on entrance.
	chromeReveal = 1500 * time.Millisecond
	// decryptDur is how long the headline takes to resolve out of scrambled
	// glyphs, on entrance and whenever it changes.
	decryptDur = 600 * time.Millisecond
	// headlineSweepDur is the scanline pass over the headline when it changes.
	headlineSweepDur = 550 * time.Millisecond
	// panelSweepDur is the full-panel scanline pass when a power event
	// arrives.
	panelSweepDur = 1100 * time.Millisecond
	// blinkPeriod is the blink cycle of the critical glyph and of the pip being
	// filled; they show for blinkOn of each period.
	blinkPeriod = 500 * time.Millisecond
	blinkOn     = 350 * time.Millisecond
	// headlineSeed seeds the headline's scramble.
	headlineSeed = 0xB007
)

// animator is the per-instance memory the animation needs: when it started,
// when the headline last changed, and the newest power event it has seen.
type animator struct {
	started       time.Time
	headlineKey   string
	headlineSince time.Time
	newestEvent   time.Time
	eventSince    time.Time
}

// apply resolves the animation for view v at now and writes it into v: the
// frame, and the headline's text mid-scramble. With animate false (a slow
// panel, or no frame instant) v keeps its settled frame.
func (a *animator) apply(v *source.View, snap source.Snapshot, now time.Time, animate bool) {
	if !animate || now.IsZero() || v.Empty != "" {
		return
	}
	first := a.started.IsZero()
	if first {
		a.started = now
		a.headlineSince = now
	}

	if key := headlineKey(*v); key != a.headlineKey {
		a.headlineKey = key
		a.headlineSince = now
	}

	// A power event newer than any this animator has seen plays a sweep. The
	// kernel log's history, there when the mode first appears, does not.
	if len(snap.Events) > 0 {
		if newest := snap.Events[0].When; newest.After(a.newestEvent) {
			if !first {
				a.eventSince = now
			}
			a.newestEvent = newest
		}
	}

	f := source.Frame{
		ChromeRetract: 1 - texteffect.NewProgress(now, a.started, chromeReveal).Ease(),
		Unlit:         now.Sub(a.started)%blinkPeriod >= blinkOn,
	}
	if a.headlineSince.After(a.started) {
		f.HeadlineSweep = texteffect.NewProgress(now, a.headlineSince, headlineSweepDur)
	}
	if !a.eventSince.IsZero() {
		f.PanelSweep = texteffect.NewProgress(now, a.eventSince, panelSweepDur)
	}
	v.Frame = f

	p := texteffect.NewProgress(now, a.headlineSince, decryptDur)
	v.Headline.Text = texteffect.Decrypt(v.Headline.Text, p, headlineSeed)
	v.Headline.Short = texteffect.Decrypt(v.Headline.Short, p, headlineSeed)
}

// headlineKey identifies the headline for change detection. The battery view's
// headline carries a voltage that moves with every reading, so only its
// severity counts as a change there.
func headlineKey(v source.View) string {
	if v.Sub == source.SubBattery {
		return fmt.Sprint(v.Headline.Severity)
	}
	return fmt.Sprint(v.Headline.Severity, v.Headline.Text)
}
