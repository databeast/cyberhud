package source

import (
	"fmt"
	"time"

	"github.com/databeast/cyberhud/display/surface/texteffect"
)

// StageState is where one rung of the boot ladder currently stands.
type StageState int

const (
	// StagePending: the target has not started activating.
	StagePending StageState = iota
	// StageActive: the target is activating right now.
	StageActive
	// StageDone: the target is active.
	StageDone
	// StageFailed: the target failed (a required dependency failed).
	StageFailed
)

// Stage is one rung of the boot ladder.
type Stage struct {
	Unit  string // systemd unit name, e.g. "basic.target"
	Label string // display label, e.g. "multi-user"
	Short string // narrow-panel label, at most 5 characters, e.g. "multi"
	State StageState
}

// Snapshot is one boot-progress sample used for rendering and signatures.
type Snapshot struct {
	Desired      string
	Loading      string
	Loaded       string
	BootComplete bool
	// Progress fields for bar/pie styles.
	ActiveTargets int // Number of currently active targets
	TotalTargets  int // Total known targets

	// Stages is the boot ladder, in boot order. Every rung is present; each
	// carries its own state, so rungs reached before cyberhud started show Done.
	Stages []Stage
	// BootFailed is true when boot has not reached multi-user.target and a ladder
	// target has failed, i.e. the system will not come up on its own. A failed
	// unit on a system that did reach multi-user is not a boot failure.
	BootFailed bool
	// BootTime is the total time from kernel start to boot finish, zero until
	// systemd reports the boot as finished.
	BootTime time.Duration
	// CompletedAt is the frame instant at which completion was first observed;
	// the zero time while boot is in progress.
	CompletedAt time.Time
	// Uptime is time since kernel start at the sample, for the live T+ counter.
	Uptime time.Duration

	// Shutdown is the reboot, power-off or halt the host is carrying out, or
	// ShutdownNone. While it is set, Stages holds the one stage describing it
	// and BootComplete is false.
	Shutdown ShutdownKind

	// Frame is the animated presentation of this snapshot at one frame instant,
	// resolved by the mode's BuildView. Styles that animate place it; it is the
	// zero value for a bare poll.
	Frame Frame
}

// Frame is one fully-resolved animation frame of the boot ladder: every string
// and fade is final, so a style only places it.
type Frame struct {
	// Rows is one row per ladder rung, in boot order.
	Rows []FrameRow
	// Footer is the line under the ladder: the live T+ counter during boot, the
	// boot time once complete. Empty when there is nothing to show.
	Footer FrameRow
	// Complete mirrors Snapshot.BootComplete, for coloring.
	Complete bool
	// ActiveLit is the active rung's blink phase: true while its marker and pip
	// are lit.
	ActiveLit bool
	// ChromeRetract is how far the decorative chrome (corner brackets) is pulled
	// in: 1 before the entrance, 0 once shown, rising again in the outro.
	ChromeRetract texteffect.Progress
	// PanelSweep is the progress of a full-panel scanline pass played when boot
	// completes. 0 (the zero value) and 1 both draw nothing.
	PanelSweep texteffect.Progress
}

// FrameRow is one placed line of the ladder frame.
//
// A row carries every text variant a style may need, already animated (decrypt
// keeps each at its final length), so a style chooses the widest that fits
// without doing any animation itself:
//   - full:  Marker + " " + Label  (Text)
//   - short: Marker + " " + Short
//   - bare:  Short
//
// The footer has no marker: Text is its full form ("T+ 4.2s") and Short drops
// the prefix (" 4.2s").
type FrameRow struct {
	Text   string
	Marker string
	Label  string
	Short  string
	State  StageState
	Fade   texteffect.Fade
	// Sweep is the progress of a scanline pass over this row, played when the
	// rung is reached. 0 (the zero value) and 1 both draw nothing.
	Sweep texteffect.Progress
	// Count, when set, draws the row as a rolling odometer readout instead of
	// plain text. Text still holds the settled string, for measuring.
	Count *Count
}

// Count is a number shown on odometer wheels: Value is the (possibly
// mid-count) figure this frame, the rest fixes its format.
type Count struct {
	Prefix, Suffix string
	// ShortPrefix replaces Prefix in the short and bare forms.
	ShortPrefix string
	Decimals    int
	Digits         int
	BlankLeading   bool
	Value          float64
}

// BuildItems returns formatted boot-progress lines for panel rendering.
func BuildItems() []string {
	return BuildDefaultItems(PollSnapshot())
}

// Signature returns a stable key for boot-progress change detection.
func Signature(p Policy) string { return SignatureOf(PollSnapshot(), p) }

// SignatureOf is Signature for a snapshot already in hand, so a render path
// that has just polled does not poll again.
func SignatureOf(snap Snapshot, p Policy) string {
	return fmt.Sprintf("%t|%d|%s|%s|%s|%d/%d|%s|%t|%s|%s",
		snap.BootComplete, snap.Shutdown, snap.Desired, snap.Loading, snap.Loaded,
		snap.ActiveTargets, snap.TotalTargets,
		stageSignature(snap.Stages), snap.BootFailed, snap.BootTime,
		p.Fingerprint())
}

func stageSignature(stages []Stage) string {
	b := make([]byte, len(stages))
	for i, s := range stages {
		b[i] = byte('0' + int(s.State))
	}
	return string(b)
}
