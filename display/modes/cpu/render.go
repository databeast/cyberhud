package cpu

import (
	"fmt"

	"github.com/databeast/cyberhud/display/modes/cpu/source"
	"github.com/databeast/cyberhud/display/region"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
)

// BuildView resolves the style for the panel and builds it from the latest
// reading the background sampler took. Rendering never samples.
func BuildView(hints textlayout.TextHints) style.ViewData {
	p := GetPolicy()
	s, reason := style.ResolveStyle(cpuRegistry, hints, "cpu", p.Substyle)
	vd := s.Build(source.Snapshot{Cores: source.Latest()}, p, style.NewStyleContext(hints))
	vd.StyleReport = style.ReportFor(s, reason, hints)
	return vd
}

// RenderCacheKey fingerprints the latest reading with the policy, so the
// region redraws when the sampler stores a new reading or the policy changes.
func RenderCacheKey() uint32 {
	return region.CalcRegionCacheKey(fmt.Sprintf("cores:%v", source.Latest()), GetPolicy().Fingerprint())
}
