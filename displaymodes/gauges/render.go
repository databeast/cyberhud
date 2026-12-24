package gauges

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
	"github.com/databeast/cyberhud/displaymodes/gauges/source"
)

// BuildView resolves the style for the panel and builds it from the pushed
// gauges as they stand at this frame.
func BuildView(hints textlayout.TextHints) style.ViewData {
	res := style.ResolveStyle(gaugesRegistry, hints, "gauges", "")
	v := source.Resolve(store.Snapshot(), PolicySnapshot(), now())
	return res.Finish(res.Style.Build(v, res.Context(hints)))
}
