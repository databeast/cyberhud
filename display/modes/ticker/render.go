package ticker

import (
	"time"

	"github.com/databeast/cyberhud/display/modes/modekit"
	"github.com/databeast/cyberhud/display/modes/ticker/source"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
)

// BuildView returns the ticker mode view data with border frame sprites and per-line font selection.
// Font resolution is handled entirely through the tier catalog via hints.Face.
// now is the frame instant from the hosting region's clock.
func BuildView(hints textlayout.TextHints, now time.Time) style.ViewData {
	// Registry-based dispatch: configured → alias → fitness.
	res := style.ResolveStyle(tickerRegistry, hints, "ticker", "")

	// Get scroll offset first (acquires lock), then feed snapshot (acquires lock separately).
	scrollOffset := source.CheckAdvance(hints, now)
	snap := source.TickerSnapshot{
		Directives:   source.FeedSnapshot(),
		Policy:       PolicySnapshot(),
		ScrollOffset: scrollOffset,
		StripSprites: source.RenderStripSprites(), // acquires read lock on feedState
		Hints:        hints,
	}

	ctx := res.Context(hints).WithFrameTime(now)
	vd := res.Finish(res.Style.Build(source.ViewOf(snap), ctx))

	// Guard: show at least one line of text UNLESS there are sprites being
	// rendered (horizontal scrolling).
	if modekit.BlankText(vd) && len(vd.Sprites) == 0 {
		vd.Text = modekit.Message(ctx, "(ticker idle)").Text
	}
	return vd
}
