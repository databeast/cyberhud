package load

import (
	"time"

	"github.com/databeast/cyberhud/display/modes/load/source"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
)

// frameTick is the mode's animation step and its registered tick interval.
const frameTick = 50 * time.Millisecond

// BuildView renders the settled, unanimated frame (no frame instant), for
// callers outside a region.
func BuildView(hints textlayout.TextHints) style.ViewData {
	return buildViewAt(hints, time.Time{})
}

// buildViewAt resolves the style for the panel and builds it from the latest
// snapshot the background sampler produced, at frame instant now. Rendering
// never samples. Slow panels get the zero instant, so they never animate.
func buildViewAt(hints textlayout.TextHints, now time.Time) style.ViewData {
	if !style.IsFastPanel(hints) {
		now = time.Time{}
	}
	res := style.ResolveStyle(loadRegistry, hints, "load", "")
	return res.Finish(res.Style.Build(source.Latest(), res.Context(hints).WithFrameTime(now)))
}
