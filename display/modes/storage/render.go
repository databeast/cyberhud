package storage

import (
	"github.com/databeast/cyberhud/display/modes/modekit"
	"github.com/databeast/cyberhud/display/modes/storage/source"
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
		return modekit.Message(style.NewStyleContext(hints, style.NoDecor()), "Scanning...")
	}

	// Registry-based dispatch: configured → alias → fitness.
	res := style.ResolveStyle(storageRegistry, hints, "storage", pol.Substyle)
	vd := res.Finish(res.Style.Build(source.ViewOf(snap, pol), res.Context(hints)))
	if vd.Text.OffsetY < 0 {
		vd.Text.OffsetY = 0
	}
	return vd
}
