package system

import (
	"image"

	"github.com/databeast/cyberhud/displaymodes/system/source"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
)

// buildSnapshot reads the host's identity. Tests replace it with a scripted one.
var buildSnapshot = source.BuildSnapshot

// BuildView returns the system mode view data, built by the style resolved for
// the panel and the policy's Substyle.
// The getIcon parameter resolves icon names to images (typically icons.Get).
func BuildView(hints textlayout.TextHints, getIcon func(name string) (*image.RGBA, bool)) style.ViewData {
	p := GetPolicy()

	snap := buildSnapshot(getIcon)

	// Registry-based dispatch: configured → alias → fitness.
	res := style.ResolveStyle(systemRegistry, hints, "system", p.Substyle)
	return res.Finish(res.Style.Build(snap, res.Context(hints)))
}
