package launch

import (
	"github.com/databeast/cyberhud/display/modes/launch/source"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
)

// BuildView resolves the launch style for the panel and lets it place the
// current output.
func BuildView(hints textlayout.TextHints) style.ViewData {
	res := style.ResolveStyle(launchRegistry, hints, "launch", "")
	return res.Finish(res.Style.Build(source.SnapshotNow(), res.Context(hints)))
}
