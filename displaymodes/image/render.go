package image

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/image/source"
	"github.com/databeast/cyberhud/displaymodes/image/styles"
)

// imageRegistry is the mode's styles: its sub-styles, default first.
var imageRegistry = style.NewRegistry[source.View](styles.DefaultStyle, styles.BorderedStyle)
