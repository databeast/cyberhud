package gpio

import (
	sharedcolor "github.com/databeast/cyberhud/display/style/color"
)

// Colors for pin level indication, sourced from the shared color package.
var (
	ColorHigh = sharedcolor.GPIOPalette.Active   // green for HIGH
	ColorLow  = sharedcolor.GPIOPalette.Inactive // grey for LOW
)
