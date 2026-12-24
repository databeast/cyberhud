// Package source holds the image mode's view model: what its styles draw.
package source

import "image"

// Fit is how an image fits the panel bounds.
type Fit string

const (
	FitTruncate Fit = "truncate"
	FitScale    Fit = "scale"
	FitStretch  Fit = "stretch"
)

// View is the image mode's frame, resolved from its state and policy: the
// image and how it fits, or the line shown when there is none.
type View struct {
	// Image is the image shown; nil for none.
	Image image.Image
	Fit   Fit
	// Empty is the line shown when there is no image.
	Empty string
}
