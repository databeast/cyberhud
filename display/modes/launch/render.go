package launch

import (
	"github.com/databeast/cyberhud/display/modes/launch/source"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
)

// snapshotNow reads the launched process's state. Tests replace it with a
// fixed state.
var snapshotNow = source.SnapshotNow

// BuildView resolves the launch style for the panel and lets it place the
// current output.
func BuildView(hints textlayout.TextHints) style.ViewData {
	res := style.ResolveStyle(launchRegistry, hints, "launch", "")
	return res.Finish(res.Style.Build(snapshotNow(), res.Context(hints)))
}
