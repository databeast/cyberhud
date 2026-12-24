// Package highlight is the universal selection effect every display mode
// supports: a decoration (see package decorations) configured through the same
// highlight_* keys on every mode, and applied by the framework to the selected
// row of a navigable list. A mode that shows no list draws no highlight, so the
// keys are inert there.
//
// It has two effects, each a named type. The select effect plays once on the
// row the selection moves to. The idle effect runs continuously on the
// selected row once the select effect has finished. Both are pure functions of
// the time since the selection moved, so a frame is fully determined by that
// one duration. Slow panels never animate: they draw the selected row plain.
package highlight

import (
	"math"
	"time"

	"github.com/databeast/cyberhud/display/surface/texteffect"
)

// Select is a select effect name: what plays when the selection moves.
type Select string

// The select effects.
const (
	SelectNone       Select = "none"
	SelectDecrypt    Select = "decrypt"    // the label resolves out of scrambled glyphs
	SelectTypewriter Select = "typewriter" // the label types in left to right
	SelectFlicker    Select = "flicker"    // the label strikes like a neon tube
	SelectSweep      Select = "sweep"      // the highlight bar wipes in left to right
)

// Idle is an idle effect name: what runs on the selected row while it rests.
type Idle string

// The idle effects.
const (
	IdleNone    Idle = "none"
	IdlePulse   Idle = "pulse"   // the label breathes dimmer and back
	IdleFlicker Idle = "flicker" // the label stutters now and then
	IdleScan    Idle = "scan"    // a thin line crosses the highlight bar
)

// SelectNames is every select effect, none first.
func SelectNames() []string {
	return []string{string(SelectNone), string(SelectDecrypt), string(SelectTypewriter), string(SelectFlicker), string(SelectSweep)}
}

// IdleNames is every idle effect, none first.
func IdleNames() []string {
	return []string{string(IdleNone), string(IdlePulse), string(IdleFlicker), string(IdleScan)}
}

// Settings is a fully resolved highlight configuration.
type Settings struct {
	Select Select
	Idle   Idle
}

// Active reports whether either effect is on.
func (s Settings) Active() bool {
	return (s.Select != SelectNone && s.Select != "") || (s.Idle != IdleNone && s.Idle != "")
}

// Effect timing, tuned for a selection a user steps through by hand.
const (
	decryptDuration    = 400 * time.Millisecond
	typewriterDuration = 350 * time.Millisecond
	flickerDuration    = 500 * time.Millisecond
	sweepDuration      = 180 * time.Millisecond

	pulsePeriod = 2400 * time.Millisecond
	// pulseDepth is how far the pulse dims the label at its lowest.
	pulseDepth texteffect.Fade = 0.5

	idleFlickerPeriod = 4 * time.Second
	// idleFlickerBurst is the share of each period the stutter lasts.
	idleFlickerBurst = 0.15

	scanPeriod = 1600 * time.Millisecond
)

// Duration is how long a select effect plays; zero for none.
func (s Select) Duration() time.Duration {
	switch s {
	case SelectDecrypt:
		return decryptDuration
	case SelectTypewriter:
		return typewriterDuration
	case SelectFlicker:
		return flickerDuration
	case SelectSweep:
		return sweepDuration
	}
	return 0
}

// Row is how the selected row draws this frame.
type Row struct {
	// Text is the label to draw, transformed by the effect.
	Text string
	// Fade is the label's fade.
	Fade texteffect.Fade
	// Bar is the share of the highlight bar drawn, from the left: 1 is the
	// whole bar.
	Bar float64
	// Scan is the position of the scan line across the bar, 0 to 1, or a
	// negative value for no line.
	Scan float64
}

// Plain is the selected row with no effect.
func Plain(text string) Row { return Row{Text: text, Bar: 1, Scan: -1} }

// Apply is the selected row's look at since, the time since the selection
// moved to it. seed varies the scramble and stutter patterns between rows.
// fast is false on slow panels, which always draw the plain row.
func Apply(s Settings, text string, since time.Duration, fast bool, seed uint32) Row {
	row := Plain(text)
	if !fast || since < 0 {
		return row
	}
	if d := s.Select.Duration(); d > 0 && since < d {
		p := texteffect.ProgressOf(since, d)
		switch s.Select {
		case SelectDecrypt:
			row.Text = texteffect.Decrypt(text, p, seed)
		case SelectTypewriter:
			row.Text = texteffect.Typewriter(text, p)
		case SelectFlicker:
			row.Fade = texteffect.Flicker(p, seed)
		case SelectSweep:
			row.Bar = float64(p.Ease())
		}
		return row
	}
	// The idle effect starts when the select effect ends, at its calm phase.
	rest := since - s.Select.Duration()
	switch s.Idle {
	case IdlePulse:
		phase := cycle(rest, pulsePeriod)
		row.Fade = texteffect.Fade(float64(pulseDepth) * (1 - math.Cos(2*math.Pi*phase)) / 2)
	case IdleFlicker:
		if phase := cycle(rest, idleFlickerPeriod); phase < idleFlickerBurst {
			n := uint32(rest / idleFlickerPeriod)
			row.Fade = texteffect.Flicker(texteffect.Progress(phase/idleFlickerBurst), seed^n)
		}
	case IdleScan:
		row.Scan = cycle(rest, scanPeriod)
	}
	return row
}

// cycle is the phase of d in a repeating period, 0 to 1.
func cycle(d, period time.Duration) float64 {
	if period <= 0 || d < 0 {
		return 0
	}
	return float64(d%period) / float64(period)
}
