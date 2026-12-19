package gpio

import (
	"github.com/databeast/cyberhud/display/modes/gpio/source"
	"github.com/databeast/cyberhud/display/style"
)

func Registry() *style.Registry[source.GpioSnapshot] { return gpioRegistry }
