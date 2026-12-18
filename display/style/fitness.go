package style

import (
	"github.com/databeast/cyberhud/display/catalog"
	"github.com/databeast/cyberhud/display/surface/textlayout"
)

// FitnessReporter is the minimal interface required by FitnessNotes.
// Any Style[M] satisfies this interface, allowing FitnessNotes to work
// with styles of any view model.
type FitnessReporter interface {
	Requirements() SurfaceRequirements
	Supports(hints textlayout.TextHints) Fitness
}

// FitnessNotes generates informational "note:" lines for unmet requirements.
// Returns nil when fitness is Full or Optimal. When Degraded or Unsupported,
// returns one note per constraint the panel misses (EvaluateFit's Fails).
func FitnessNotes(s FitnessReporter, hints textlayout.TextHints) []string {
	if s.Supports(hints) >= Full {
		return nil
	}
	var notes []string
	for _, f := range EvaluateFit(s.Requirements(), hints).Fails {
		notes = append(notes, f.Note())
	}
	return notes
}

// fitnessPostApply is the PostApply hook body shared by the registries: when
// "style" is among the applied keys, the notes for the style lookup finds,
// against the hints of each region the command applies to, with repeated
// notes reported once.
func fitnessPostApply(lookup func() FitnessReporter) func(appliedKeys []string, ctx catalog.CommandContext) []string {
	return func(appliedKeys []string, ctx catalog.CommandContext) []string {
		styleChanged := false
		for _, k := range appliedKeys {
			if k == "style" {
				styleChanged = true
				break
			}
		}
		if !styleChanged {
			return nil
		}
		s := lookup()
		if s == nil {
			return nil
		}
		var notes []string
		seen := map[string]bool{}
		for _, h := range ctx.Hints {
			for _, n := range FitnessNotes(s, h) {
				if !seen[n] {
					seen[n] = true
					notes = append(notes, n)
				}
			}
		}
		return notes
	}
}

// FitnessPostApply returns a PostApply hook for a mode's command handler.
// When the "style" key is among the applied keys, it looks up the currently
// selected style (via styleName) in the registry and generates fitness notes
// against the hints of each region the command applies to (ctx.Hints), with
// repeated notes reported once:
//
//	var fitnessNotesPostApply = modeRegistry.FitnessPostApply(
//		func() string { return GetPolicy().Style })
func (r *Registry[M]) FitnessPostApply(styleName func() string) func(appliedKeys []string, ctx catalog.CommandContext) []string {
	return fitnessPostApply(func() FitnessReporter {
		if s := r.Lookup(styleName()); s != nil {
			return s
		}
		return nil
	})
}

// Fitness indicates how well a style can render on a specific panel.
// Values encode both a tier (Unsupported/Degraded/Full/Optimal) and a
// tie-breaking score within each tier. Higher values are always better fits.
// Use the tier constants for threshold comparisons (e.g., fitness >= Full).
type Fitness int

const (
	Unsupported Fitness = 0    // Cannot render at all
	Degraded    Fitness = 1000 // Renders with visual loss
	Full        Fitness = 2000 // Meets all minimum requirements
	Optimal     Fitness = 3000 // Meets preferred dimensions and capability set
)

// EvaluateFitness is EvaluateFit's fitness. All display mode Supports()
// methods should delegate to this function.
func EvaluateFitness(reqs SurfaceRequirements, hints textlayout.TextHints) Fitness {
	return EvaluateFit(reqs, hints).Fitness
}

// TextFitness evaluates whether any font can satisfy the text-level
// constraints declared in reqs within the panel dimensions from hints.
// Returns Unsupported if no font can satisfy the constraints, Full otherwise.
// Returns Full (no-op) when both MinRows and MinCharsPerLine are 0.
func TextFitness(reqs SurfaceRequirements, hints textlayout.TextHints) Fitness {
	if len(textFails(reqs, hints)) > 0 {
		return Unsupported
	}
	return Full
}
