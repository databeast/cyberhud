// Package styles places the image mode's frame: the picture, already fitted
// to the panel, inside any border frame, or a line saying there is none.
package styles

import (
	"image"

	"github.com/databeast/cyberhud/display/border"
	"github.com/databeast/cyberhud/display/decorations"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
	"github.com/databeast/cyberhud/display/widgets"
	"github.com/databeast/cyberhud/displaymodes/image/source"
)

// def is an image style: a named presentation (the mode's sub-styles) and
// its decoration defaults. Every one fits any panel.
type def struct {
	id    style.ID
	decor decorations.Defaults
}

var _ style.Style[source.View] = def{}

func (d def) ID() style.ID                             { return d.id }
func (d def) Requirements() style.SurfaceRequirements  { return d.id.Requirements() }
func (d def) DecorationDefaults() decorations.Defaults { return d.decor }
func (d def) Supports(h textlayout.TextHints) style.Fitness {
	return style.EvaluateFitness(d.Requirements(), h)
}

// Build places the frame clear of the border frame.
func (d def) Build(v source.View, ctx style.StyleContext) style.ViewData {
	if v.Frame == nil {
		return style.PlainText(v.Empty)
	}
	inset := ctx.Decor().Border.Inset()
	b := v.Frame.Bounds()
	bounds := image.Rect(inset, inset, inset+b.Dx(), inset+b.Dy())
	return style.ViewData{Sprites: []widgets.Sprite{{
		Image: v.Frame,
		Place: widgets.Scaled(bounds),
		Label: "image",
	}}}
}

// DefaultStyle draws the image alone.
var DefaultStyle = def{id: style.ID{Named: "default"}}

// BorderedStyle draws the image in a sharp border frame.
var BorderedStyle = def{id: style.ID{Named: "bordered"}, decor: border.On("sharp")}
