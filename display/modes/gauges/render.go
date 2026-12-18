package gauges

import (
	"github.com/databeast/cyberhud/display/modes/gauges/source"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
)

// BuildView selects a style and renders the current gauges snapshot.
func BuildView(hints textlayout.TextHints) style.ViewData {
	res := style.ResolveStyle(gaugesRegistry, hints, "gauges", "")
	v := source.View{Gauges: sourceSnapshot(), Settings: source.SettingsOf(PolicySnapshot())}
	return res.Finish(res.Style.Build(v, res.Context(hints)))
}
