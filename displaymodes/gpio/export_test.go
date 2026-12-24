package gpio

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/gpio/source"
)

func Registry() *style.Registry[source.GpioSnapshot] { return gpioRegistry }
