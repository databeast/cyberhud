package style

import (
	"regexp"

	"github.com/databeast/cyberhud/display/surface/textlayout"
)

// gridName matches a panel-grid style name, <capability>-<W>x<H>, with an
// optional -<substyle> suffix captured in group 1.
var gridName = regexp.MustCompile(`^(?:color|grayscale|mono)-(?:fast|slow)-\d+x\d+(?:-(.+))?$`)

// SubstyleOf returns the sub-style a style belongs to, from its name:
//
//   - a panel-grid name with a suffix, "color-fast-240x240-overview", belongs
//     to the sub-style after the dimensions, "overview";
//   - a plain panel-grid name, "color-fast-240x240", belongs to none, "";
//   - any other name, such as menu's "framed", is a named style and is its
//     own sub-style.
//
// A sub-style is a presentation the user chooses for a mode. Which concrete
// style of that sub-style draws a region is always decided per region, from
// the region's size and capability (see [ResolveStyle]).
func SubstyleOf(name string) string {
	name = normalizeName(name)
	if m := gridName.FindStringSubmatch(name); m != nil {
		return m[1]
	}
	return name
}

// Substyles returns the distinct sub-styles of the registry's styles in
// registration order, without the empty sub-style of plain styles. A mode
// whose registry returns none has no sub-style to choose.
func (r *StyleRegistry[S, P]) Substyles() []string {
	seen := map[string]bool{}
	var out []string
	for _, s := range r.styles {
		sub := SubstyleOf(s.Name())
		if sub == "" || seen[sub] {
			continue
		}
		seen[sub] = true
		out = append(out, sub)
	}
	return out
}

// NormalizeSubstyle returns sub lowercased and trimmed when it is one of the
// registry's sub-styles, and "" (automatic) otherwise. Policy normalization
// uses it so an unknown value falls back to the automatic choice.
func (r *StyleRegistry[S, P]) NormalizeSubstyle(sub string) string {
	sub = normalizeName(sub)
	for _, s := range r.Substyles() {
		if s == sub {
			return sub
		}
	}
	return ""
}

// bestOfSubstyle returns the style of sub-style sub that fits hints best, and
// its fitness. Ties go to the first registered, as in fitness fallback. It
// returns nil when the registry has no style of that sub-style.
func (r *StyleRegistry[S, P]) bestOfSubstyle(sub string, hints textlayout.TextHints) (Style[S, P], Fitness) {
	var best Style[S, P]
	var bestFit Fitness
	for _, s := range r.styles {
		if SubstyleOf(s.Name()) != sub {
			continue
		}
		if f := s.Supports(hints); best == nil || f > bestFit {
			best, bestFit = s, f
		}
	}
	return best, bestFit
}
