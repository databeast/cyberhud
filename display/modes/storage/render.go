package storage

import (
	"fmt"
	"strings"

	"github.com/databeast/cyberhud/display/modes/storage/source"
	"github.com/databeast/cyberhud/display/region"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
)

// buildView constructs a full style.ViewData for the storage mode, using the
// current policy and the provided TextHints for adaptive style resolution.
func buildView(hints textlayout.TextHints) style.ViewData {
	pol := GetPolicy()
	snap := source.CurrentSnapshot()

	// Rendering never samples: Activate primes the first sample and the loop
	// keeps it fresh. Until one lands (or on a platform with no filesystems to
	// report) there is nothing to show but a placeholder.
	if len(snap.Mounts) == 0 {
		return style.ViewData{Items: []string{"Scanning..."}}
	}

	// Registry-based dispatch: configured → alias → fitness.
	s, reason := style.ResolveStyle(storageRegistry, hints, "storage", pol.Substyle)

	ctx := style.NewStyleContext(hints)
	vd := s.Build(snap, pol, ctx)

	vd.StyleReport = style.ReportFor(s, reason, hints)
	if vd.OffsetY < 0 {
		vd.OffsetY = 0
	}
	return vd
}

// renderCacheKey returns a change-detection signature combining the mount usage
// values, a policy fingerprint, and the panel dimensions so two panels of
// different sizes produce distinct keys. Transfer rates change every second,
// so they are included only when the style resolved for this panel shows them;
// a style that does not is not redrawn on every rate tick.
func renderCacheKey(snap source.StorageSnapshot, hints textlayout.TextHints) uint32 {
	pol := GetPolicy()
	s, _ := style.ResolveStyle(storageRegistry, hints, "storage", pol.Substyle)
	rates := showsRates(s)
	var b strings.Builder
	for i, m := range snap.Mounts {
		if i > 0 {
			b.WriteByte(';')
		}
		b.WriteString(fmt.Sprintf("%s:%d/%d", m.Mountpoint, m.UsedBytes, m.TotalBytes))
		if rates {
			b.WriteString(fmt.Sprintf(":%.0f/%.0f", m.Read, m.Write))
		}
	}
	b.WriteByte('|')
	b.WriteString(pol.Fingerprint())
	b.WriteString(fmt.Sprintf("|%dx%d", hints.PixelWidth, hints.PixelHeight))
	return region.CalcRegionCacheKey(b.String())
}

// showsRates reports whether a style declares that it shows transfer rates.
func showsRates(s style.Style[source.StorageSnapshot, source.Policy]) bool {
	r, ok := style.Unwrap(s).(interface{ UsesRates() bool })
	return ok && r.UsesRates()
}
