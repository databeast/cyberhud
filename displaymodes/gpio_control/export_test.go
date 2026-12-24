package gpio_control

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/gpio_control/source"
)

func Registry() *style.Registry[source.Data] { return gpioControlRegistry }
