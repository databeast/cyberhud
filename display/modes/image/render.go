package image

import (
	"github.com/databeast/cyberhud/display/modes/image/source"
	"github.com/databeast/cyberhud/display/modes/image/styles"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
)

// imageRegistry is the mode's styles: its sub-styles, default first.
var imageRegistry = style.NewRegistry[source.View](styles.DefaultStyle, styles.BorderedStyle)

// ScaledDimensions and ScaleToFit are the styles' aspect-preserving fit.
type ScaledDimensions = styles.ScaledDimensions

var ScaleToFit = styles.ScaleToFit

// BuildView is the frame for the panel in hints: the current image under the
// policy's fit, in the policy's sub-style.
func BuildView(hints textlayout.TextHints) style.ViewData {
	img, p := Current()
	v := source.View{Image: img, Fit: p.Fit}
	if img == nil {
		v.Empty = noImage
	}
	res := style.ResolveStyle(imageRegistry, hints, "image", p.Substyle)
	return res.Finish(res.Style.Build(v, res.Context(hints)))
}
