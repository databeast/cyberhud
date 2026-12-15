package launch

import (
	"fmt"

	"github.com/databeast/cyberhud/display/modes/launch/source"
	"github.com/databeast/cyberhud/display/region"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
)

// BuildView resolves the launch style for the panel and lets it place the
// current output.
func BuildView(hints textlayout.TextHints) style.ViewData {
	snap := source.SnapshotNow()
	p := PolicySnapshot()
	s, reason := style.ResolveStyle(launchRegistry, hints, "launch", "")
	ctx := style.NewStyleContext(hints)
	vd := s.Build(snap, p, ctx)
	vd.StyleReport = style.ReportFor(s, reason, hints)
	return vd
}

// RenderCacheKey changes whenever the output, the run state or the command does.
func RenderCacheKey() uint32 {
	snap := source.SnapshotNow()
	return region.CalcRegionCacheKey(fmt.Sprintf("launch:%d:%t:%d:%s", snap.Sequence, snap.Running, len(snap.Lines), snap.Command))
}
