package pager

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/databeast/cyberhud/display/surface/texteffect"
	"github.com/databeast/cyberhud/displaymodes/pager/source"
	"github.com/databeast/cyberhud/internal/snapshot"
)

// TestPagerSubstylePins guards the snapshot tests: pinning a style's
// sub-style on its own panel must select that style.
func TestPagerSubstylePins(t *testing.T) {
	snapshot.AssertSubstylePins(t, "pager", pagerRegistry)
}

// Technical lorem ipsum: fragments combined by sampleLines into
// log-like prose, so snapshots show plausible, varied-length content with no
// line-number prefix the mode could be mistaken for adding.
var (
	loremSubjects = []string{
		"scheduler", "block layer", "netfilter", "dma engine", "i2c bus",
		"page cache", "watchdog", "tty driver", "clock tree", "gpio chip",
		"firmware loader", "irq handler", "spi controller", "thermal zone",
	}
	loremEvents = []string{
		"registered", "deferred probe", "timed out waiting for", "reset",
		"remapped", "negotiated link with", "flushed pending writes to",
		"reclaimed idle pages from", "rejected malformed request from",
		"entered low power state after", "recovered from stall on",
	}
	loremObjects = []string{
		"ring buffer", "mmio region", "upstream bridge", "device tree node",
		"descriptor queue", "bounce buffer", "interrupt vector",
		"voltage regulator", "shared mutex", "peer endpoint", "boot partition",
	}
	loremTails = []string{
		"(retry 3 of 5)", "after 120 ms", "[ok]", "at offset 0x7f40",
		"with errno -110", "on cpu 2", "(deferred)", "in 4.2 ms",
		"using 64 byte alignment", "- continuing",
	}
)

// sampleLines generates count lines of deterministic technical lorem ipsum
// for snapshot rendering. Each fragment list is indexed with a different
// stride, so adjacent lines differ in length and wording.
func sampleLines(count int) []byte {
	var data []byte
	for i := 0; i < count; i++ {
		line := fmt.Sprintf("%s %s %s %s",
			loremSubjects[i%len(loremSubjects)],
			loremEvents[(i*3+1)%len(loremEvents)],
			loremObjects[(i*5+2)%len(loremObjects)],
			loremTails[(i*7+3)%len(loremTails)])
		data = append(data, []byte(line+"\n")...)
	}
	return data
}

// prepareBuffer sets a policy pinned to the sub-style sub and fills the
// buffer with this test's content. lineTime is the policy's per-line
// reading time, or 0 to keep the default.
func prepareBuffer(sub string, lineTime time.Duration) func() {
	return func() {
		pol := DefaultPolicy()
		// A path that cannot exist: the reader retries at scan_ms and never
		// ingests, so buffer content comes only from this test and the
		// snapshot stays deterministic. A non-empty source is still required
		// to get past the no-source view.
		pol.Source = filepath.Join(os.TempDir(), "cyberhud-pager-snapshot-absent")
		// max_lines must exceed the visible row count of the largest panel,
		// or the slow path never sees a full page and falls back to its
		// max_wait_s partial-page timeout.
		pol.MaxLines = 200
		if lineTime != 0 {
			pol.LineTime = lineTime
		}
		// Pin the style under capture. Fitness alone resolves a panel to its
		// plain style, so a sub-style (e.g. -typer) would otherwise be
		// rendered as its plain sibling.
		pol.Substyle = sub
		SetPolicy(pol)

		_, buf, _, _ := source.ActiveStateSnapshot()
		if buf != nil {
			buf.Ingest(sampleLines(120))
		}
	}
}

// snapshotMode is pager's snapshots: every style at exactly the geometry it
// declares, and the smooth-scroll path as GIFs. Animation state is advanced
// only by the production tick path, driven by the frame clock; the test
// configures policy and buffer content and nothing else.
func snapshotMode() snapshot.Mode {
	styles := snapshot.FromRegistry(pagerRegistry)
	return snapshot.Mode{
		ID:              "pager",
		Styles:          styles,
		GalleryFragment: true,
		Reset:           func() { SetPolicy(DefaultPolicy()) },
		// Page cadence is max(3000ms, visible_rows × line_time_ms). Left at
		// the 1000ms default, a 40-row panel would need 40 simulated seconds
		// to reach its first settled page; line_time_ms at its minimum pins
		// cadence at the 3000ms floor for every panel.
		Prepare: func(s snapshot.StyleInfo) func() { return prepareBuffer(s.Substyle, time.Millisecond) },
		Options: func(snapshot.StyleInfo) []snapshot.SnapshotOption {
			return []snapshot.SnapshotOption{
				// A handful of passes is enough for the smooth-scroll path to
				// accumulate a visible offset. The page-transition path needs
				// far longer, and is handled by the readiness predicate.
				snapshot.WithFrameCount(4),
				// The fast scroll path caps per-frame delta at 80ms. The page
				// path must also cover a multi-second cadence before capture.
				snapshot.WithFrameInterval(80 * time.Millisecond),
				snapshot.WithReadyWhen(pagerHasVisibleContent),
			}
		},
		GIFs: scrollGIFs(styles),
	}
}

func TestSnapshotsPNG(t *testing.T) { snapshot.Run(t, snapshotMode()) }

func TestSnapshotsGIF(t *testing.T) { snapshot.RunGIFs(t, snapshotMode()) }

// pagerHasVisibleContent reports whether the pager has reached a state whose
// rendered frame shows content.
//
// Which condition applies depends on the path the panel took. The smooth-scroll
// path is ready once its offset has advanced. The page-transition path is ready
// once it settles back to idle at full opacity holding a non-empty page, since
// a mid-fade frame is a partially transparent snapshot of a transition rather
// than a representative still.
func pagerHasVisibleContent() bool {
	_, _, scroll, page := source.ActiveStateSnapshot()

	switch {
	case scroll != nil:
		return scroll.OffsetPx() > 0
	case page != nil:
		if page.Phase() != source.PhaseIdle || page.Fade() != texteffect.Visible {
			return false
		}
		for _, line := range page.CurrentPage() {
			if strings.TrimSpace(line) != "" {
				return true
			}
		}
		return false
	default:
		return true
	}
}

// scrollGIFs record the smooth-scroll path on each fast-refresh class, fed
// the same deterministic buffer content as the PNGs. The page transition
// path belongs to slow panels, which are not animated.
//
// Each standard GIF style is recorded plain (scroll) and as its -typer and
// -smooth sub-styles, and every -smooth sub-style is recorded on its own
// panel. Every capture pins its own style in policy: fitness alone would
// resolve a sub-style to its plain sibling.
func scrollGIFs(styles []snapshot.StyleInfo) []snapshot.GIFSpec {
	byName := make(map[string]snapshot.StyleInfo, len(styles))
	for _, s := range styles {
		byName[s.Name] = s
	}
	var out []snapshot.GIFSpec
	seen := map[string]bool{}
	add := func(n string) {
		s, ok := byName[n]
		if !ok || seen[n] || !s.Capability.Fast() {
			return
		}
		seen[n] = true
		out = append(out, snapshot.GIFSpec{Style: n, Options: []snapshot.SnapshotOption{
			snapshot.WithPreRender(prepareBuffer(s.Substyle, 0)),
		}})
	}
	for _, n := range snapshot.StandardGIFStyles {
		add(n)
		add(n + "-typer")
		add(n + "-smooth")
	}
	// The smooth sub-style is the pager's showcase animation: record it on
	// every fast panel, not just the standard sample.
	for _, s := range styles {
		if strings.HasSuffix(s.Name, "-smooth") {
			add(s.Name)
		}
	}
	return out
}
