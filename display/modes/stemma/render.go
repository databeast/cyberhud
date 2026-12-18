package stemma

import (
	"image"

	"github.com/databeast/cyberhud/display/modes/modekit"
	"github.com/databeast/cyberhud/display/modes/stemma/source"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
)

// BuildView constructs a full style.ViewData for the Stemma mode, using the
// current policy and the provided TextHints for adaptive layout.
//
// The devices are first resolved into a source.Snapshot (row text, colors,
// status icons, counts); the style then only places it. getIcon resolves icon
// names to images (typically icons.Get). The warnings parameter carries
// hardware pin notices; when non-empty the first warning is prepended to the
// Items with a "WARN: " prefix.
//
// Dispatch is performed through the stemmaRegistry: lookup the active style
// by name, fall back to fitness if unregistered, and invoke Build.
func BuildView(devs []*source.Device, hints textlayout.TextHints, getIcon func(name string) (*image.RGBA, bool), warnings []string) style.ViewData {
	pol := GetPolicy()
	snap := source.NewSnapshot(devs, hints.Capability, getIcon)

	// Registry-based dispatch: configured -> alias -> fitness.
	res := style.ResolveStyle(stemmaRegistry, hints, "stemma", pol.Substyle)
	ctx := res.Context(hints)
	vd := res.Style.Build(snap, ctx)

	// Mode decides if warnings matter for its context.
	if len(warnings) > 0 {
		vd = modekit.WithBanner(ctx, vd, "WARN: "+warnings[0])
	}

	return res.Finish(vd)
}
