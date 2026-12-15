package system

import (
	"image"

	"github.com/databeast/cyberhud/display/modes/system/source"
	"github.com/databeast/cyberhud/display/region"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
)

// BuildView returns the system mode view data with sprites, adaptive font, and style support.
// The getIcon parameter resolves icon names to images (typically icons.Get).
func BuildView(hints textlayout.TextHints, getIcon func(name string) (image.Image, bool)) style.ViewData {
	p := GetPolicy()

	snap := source.BuildSnapshot(getIcon)

	// Registry-based dispatch: configured → alias → fitness.
	s, reason := style.ResolveStyle(systemRegistry, hints, "system", p.Substyle)

	// Construct StyleContext boundary and invoke the style's Build method.
	ctx := style.NewStyleContext(hints)
	result := s.Build(snap, p, ctx)

	return style.ViewData{
		Items:       result.Items,
		Sprites:     result.Sprites,
		Colors:      result.Colors,
		Tiers:       result.Tiers,
		FontIDs:     result.FontIDs,
		LineOffsets: result.LineOffsets,
		OffsetY:     result.OffsetY,
		StyleReport: style.ReportFor(s, reason, hints),
	}
}

// RenderCacheKey returns a change-detection signature for the current policy.
func RenderCacheKey() uint32 {
	return region.CalcRegionCacheKey(GetPolicy().Fingerprint())
}
