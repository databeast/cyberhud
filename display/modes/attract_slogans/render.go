package attract_slogans

import (
	"hash/fnv"
	"time"

	"github.com/databeast/cyberhud/display/modes/attract_slogans/source"
	kit "github.com/databeast/cyberhud/display/modes/attractkit"
	"github.com/databeast/cyberhud/display/region"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
)

// modeID is the mode's registry, catalog and command name.
const modeID = "attract_slogans"

// BuildView returns the view with no frame instant: the settled first slogan.
func BuildView(hints textlayout.TextHints) style.ViewData {
	return buildViewAt(hints, time.Time{}, &animator{})
}

// buildViewAt resolves the frame at now and hands it to the style.
func buildViewAt(hints textlayout.TextHints, now time.Time, a *animator) style.ViewData {
	p := GetPolicy()
	snap := resolveSnapshot(hints, now, a, p)
	s, reason := style.ResolveStyle(slogansRegistry, hints, modeID, p.Style)
	ctx := style.NewStyleContext(hints).WithFrameTime(now)
	vd := s.Build(snap, p, ctx)
	vd.StyleReport = style.ReportFor(s, reason, hints)
	return vd
}

// resolveSnapshot is the mode logic shared by BuildView and the cache key.
func resolveSnapshot(hints textlayout.TextHints, now time.Time, a *animator, p source.Policy) source.Snapshot {
	return source.Snapshot{Frame: a.frame(now, frameOpts{
		Animate: style.IsFastPanel(hints),
		Policy:  p,
		Slogans: source.Slogans(),
	})}
}


// frameCacheKey fingerprints the visible frame. On a fast panel the horizon
// and scanlines move every frame, so the key carries the frame tick and the
// region redraws each step. A slow panel's frame changes only with the slogan.
func frameCacheKey(f source.Frame, now time.Time, fast bool, p source.Policy) uint32 {
	h := fnv.New32a()
	kit.WriteTick(h, now, fast)
	_, _ = h.Write([]byte(f.Final))
	_, _ = h.Write([]byte(f.Text))
	return region.CalcRegionCacheKey(p.Fingerprint(), f.Cycle, h.Sum32())
}
