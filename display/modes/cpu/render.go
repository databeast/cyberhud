package cpu

import (
	"github.com/databeast/cyberhud/display/modes/cpu/source"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
)

// BuildView resolves the style for the panel and builds it from the latest
// reading the background sampler took. Rendering never samples.
func BuildView(hints textlayout.TextHints) style.ViewData {
	res := style.ResolveStyle(cpuRegistry, hints, "cpu", GetPolicy().Substyle)
	return res.Finish(res.Style.Build(source.Snapshot{Cores: source.Latest()}, res.Context(hints)))
}
