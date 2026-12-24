package vumeter

import (
	"time"

	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
	"github.com/databeast/cyberhud/displaymodes/vumeter/source"
)

// BuildView returns the vumeter view for hints. It has no frame instant, so
// it draws the reading as it is, with no smoothing or peak hold.
func BuildView(hints textlayout.TextHints) style.ViewData {
	return buildViewAt(hints, time.Time{}, &ballistics{})
}

// buildViewAt resolves the latest reading into the channels a style draws,
// as of the frame instant now, then builds the style for the panel from it.
// Rendering never touches the audio server: the source's background
// connection holds the latest reading.
func buildViewAt(hints textlayout.TextHints, now time.Time, b *ballistics) style.ViewData {
	status, raw := source.Latest()
	snap := source.Snapshot{Status: status}
	if status != source.StatusUnavailable {
		snap.Channels = b.resolve(now, raw, style.IsFastPanel(hints))
	}
	res := style.ResolveStyle(vumeterRegistry, hints, "vumeter", GetPolicy().Substyle)
	ctx := res.Context(hints).WithFrameTime(now)
	return res.Finish(res.Style.Build(snap, ctx))
}

// frameTick is the mode's render cadence: about the rate readings arrive at,
// so each reading is drawn once.
const frameTick = 40 * time.Millisecond
