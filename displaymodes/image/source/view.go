// Package source holds the image mode's view model and the pure picture work
// behind it: decoding, fitting a picture to the panel and blending two
// pictures for a slideshow transition.
package source

import "image"

// View is the image mode's frame, resolved from its state and policy: the
// picture to draw, already fitted to the panel (and blended with the previous
// one during a transition), or the line shown when there is none.
type View struct {
	// Frame is the picture to place, at the size of the panel inside any
	// border frame; nil for none.
	Frame *image.RGBA
	// Empty is the line shown when there is no picture.
	Empty string
}

// Order is how the next picture of a slideshow is picked.
type Order string

const (
	// OrderSequential shows the pictures in list order.
	OrderSequential Order = "sequential"
	// OrderShuffle shows every picture once per round, in a fresh order each
	// round.
	OrderShuffle Order = "shuffle"
)
