package systemd

import (
	"hash/fnv"
	"math"
	"time"

	"github.com/databeast/cyberhud/display/modes/systemd/source"
	"github.com/databeast/cyberhud/display/region"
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
// animation frame, and hands both to the style.
func buildViewAt(hints textlayout.TextHints, now time.Time, a *animator) style.ViewData {
	snap := resolveSnapshot(hints, now, a)
	p := GetPolicy()
	s, reason := style.ResolveStyle(systemdRegistry, hints, "systemd", p.Style)
	ctx := style.NewStyleContext(hints).WithFrameTime(now)
	svd := s.Build(snap, p, ctx)
	svd.StyleReport = style.ReportFor(s, reason, hints)
	return svd
}

// resolveSnapshot is the mode logic shared by BuildView and the cache key: poll,
// record transitions, resolve the frame.
func resolveSnapshot(hints textlayout.TextHints, now time.Time, a *animator) source.Snapshot {
	snap := source.PollSnapshotAt(now)
	a.observe(snap, now)
	floor := doneFloor
	if style.Capability(hints.Capability).FadeStyle() == texteffect.Dissolve {
		floor = monoDoneFloor
	}
	snap.Frame = a.frameWith(snap, now, frameOpts{
		Animate: isFastPanel(hints),
		Floor:   floor,
		Effects: GetPolicy().Effects,
	})
	return snap
}

// isFastPanel reports whether the panel refreshes fast enough to animate.
// Slow (e-paper) panels get the settled frame only.
func isFastPanel(hints textlayout.TextHints) bool {
	return style.Capability(hints.Capability).Fast()
}

// frameTick is the mode's animation step: its registered tick interval, and the
// granularity the cache key sees the moving backdrop at.
const frameTick = 33 * time.Millisecond

func RenderCacheKey() uint32 {
	return region.CalcRegionCacheKey(source.Signature(GetPolicy()))
}

// frameCacheKey fingerprints everything visible in an animation frame: the boot
// signature plus every row's text and quantized fade. It changes exactly when
// the rendered frame would, so the region re-renders each animation step and
// skips frames where nothing moved.
//
// On a fast panel the backdrop moves every frame, so the key also carries the
// frame tick there; a slow panel's backdrop is settled and adds nothing.
func frameCacheKey(snap source.Snapshot, now time.Time, fast bool) uint32 {
	h := fnv.New32a()
	if fast && !now.IsZero() {
		tick := now.UnixNano() / int64(frameTick)
		_, _ = h.Write([]byte{byte(tick), byte(tick >> 8), byte(tick >> 16), byte(tick >> 24)})
	}
	write := func(r source.FrameRow) {
		_, _ = h.Write([]byte(r.Text))
		_, _ = h.Write([]byte{byte(r.State), byte(math.Round(r.Fade.Opacity() * 32)), 0})
	}
	for _, r := range snap.Frame.Rows {
		write(r)
	}
	write(snap.Frame.Footer)
	return region.CalcRegionCacheKey(source.SignatureOf(snap, GetPolicy()), h.Sum32())
}
