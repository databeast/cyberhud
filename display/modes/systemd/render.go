package systemd

import (
	"image/color"
	"time"

	"github.com/databeast/cyberhud/display/modes/systemd/source"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/texteffect"
	"github.com/databeast/cyberhud/display/surface/textlayout"
)

// BuildView returns the systemd mode view data by delegating to the appropriate
// style builder based on the active policy. It has no frame instant, so it
// renders the settled, unanimated frame.
func BuildView(hints textlayout.TextHints) style.ViewData {
	return buildViewAt(hints, time.Time{}, &animator{})
}

// buildViewAt samples boot state at the frame instant now, resolves the
// animation frame, and hands the resolved view to the style.
func buildViewAt(hints textlayout.TextHints, now time.Time, a *animator) style.ViewData {
	snap := resolveSnapshot(hints, now, a)
	res := style.ResolveStyle(systemdRegistry, hints, "systemd", "")
	ctx := res.Context(hints).WithFrameTime(now)
	return res.Finish(res.Style.Build(viewFrom(snap, GetPolicy()), ctx))
}

// completeAccent is the color of a finished boot, whatever the accent.
var completeAccent = color.RGBA{R: 0x00, G: 0xFF, B: 0x00, A: 0xFF}

// viewFrom resolves policy into the values the styles place: the accent, the
// finished-boot color, and whether the brackets are drawn.
func viewFrom(snap source.Snapshot, pol source.Policy) source.View {
	return source.View{
		Frame:          snap.Frame,
		Accent:         pol.ColorAccent.RGBA(),
		CompleteAccent: completeAccent,
		Brackets:       pol.Effects.Brackets(),
	}
}

// resolveSnapshot is the mode logic behind BuildView: poll, record
// transitions, resolve the frame.
func resolveSnapshot(hints textlayout.TextHints, now time.Time, a *animator) source.Snapshot {
	snap := source.PollSnapshotAt(now)
	a.observe(snap, now)
	floor := doneFloor
	if texteffect.FadeStyleFor(hints.Capability) == texteffect.Dissolve {
		floor = monoDoneFloor
	}
	snap.Frame = a.frameWith(snap, now, frameOpts{
		Animate: style.IsFastPanel(hints),
		Floor:   floor,
		Effects: GetPolicy().Effects,
	})
	return snap
}

// frameTick is the mode's animation step and its registered tick interval.
const frameTick = 33 * time.Millisecond
