package image

import (
	"github.com/databeast/cyberhud/display/catalog/policykit"
	"github.com/databeast/cyberhud/display/modes/image/source"
)

// Fit is how an image fits the panel bounds.
type Fit = source.Fit

const (
	FitTruncate = source.FitTruncate
	FitScale    = source.FitScale
	FitStretch  = source.FitStretch
)

// Policy controls how images are scaled to fit the panel.
type Policy struct {
	Fit      Fit
	Substyle string // StyleDefault or StyleBordered
}

// DefaultPolicy returns the baseline image scaling policy.
func DefaultPolicy() Policy {
	return Policy{Fit: FitScale, Substyle: StyleDefault}
}

// policy is the mode's live policy. The set and clear sub-commands manage the
// image itself.
var policy = policykit.New(policykit.Spec[Policy]{
	Verb:    "image",
	Default: DefaultPolicy,
	Keys: []policykit.Key[Policy]{
		policykit.Field("fit", policykit.Enum(FitTruncate, FitScale, FitStretch), func(p *Policy) *Fit { return &p.Fit },
			"How the image should fit the panel bounds."),
		policykit.Field("substyle", policykit.Enum(allowedStyles...), func(p *Policy) *string { return &p.Substyle },
			"Presentation: default, or bordered with a frame."),
	},
	Usage: "image set <file|base64> <data> | image clear | image [fit=<truncate|scale|stretch>] [substyle=<default|bordered>]",
})

// SetPolicy updates the scaling policy for the current image.
func SetPolicy(p Policy) { policy.Set(p) }

// PolicySnapshot returns the current policy.
func PolicySnapshot() Policy { return policy.Get() }

// NormalizePolicy returns p as SetPolicy would store it.
func NormalizePolicy(p Policy) Policy { return policy.Normalize(p) }
