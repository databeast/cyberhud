package style

import "github.com/databeast/cyberhud/display/surface/textlayout"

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

