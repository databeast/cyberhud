package load

import (
	"fmt"
	"time"

	"github.com/databeast/cyberhud/display/modes/load/source"
	"github.com/databeast/cyberhud/display/region"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
)

// frameTick is the mode's animation step: its registered tick interval, and
// the granularity the cache key sees the alarm pulse at.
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
	if !isFastPanel(hints) {
		now = time.Time{}
	}
	p := GetPolicy()
	s, reason := style.ResolveStyle(loadRegistry, hints, "load", p.Style)
	vd := s.Build(source.Latest(), p, style.NewStyleContext(hints).WithFrameTime(now))
	vd.StyleReport = style.ReportFor(s, reason, hints)
	return vd
}

// isFastPanel reports whether the panel refreshes fast enough to animate.
func isFastPanel(hints textlayout.TextHints) bool {
	return style.Capability(hints.Capability).Fast()
}

// RenderCacheKey fingerprints the latest snapshot with the policy (no frame
// instant: the settled frame).
func RenderCacheKey() uint32 {
	return frameCacheKey(source.Latest(), time.Time{}, false)
}

// frameCacheKey changes exactly when the rendered frame would: a new snapshot
// or policy, plus, while the machine is in alarm on a fast panel, every frame
// tick (the pulse moves). A calm box redraws once per reading.
func frameCacheKey(snap source.Snapshot, now time.Time, fast bool) uint32 {
	key := fmt.Sprintf("load:%+v", snap)
	if fast && snap.Machine.Alarm && !now.IsZero() {
		key += fmt.Sprintf("|t%d", now.UnixNano()/int64(frameTick))
	}
	return region.CalcRegionCacheKey(key, GetPolicy().Fingerprint())
}
