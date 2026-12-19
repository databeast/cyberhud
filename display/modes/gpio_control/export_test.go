package gpio_control

import (
	"github.com/databeast/cyberhud/display/modes/gpio_control/source"
	"github.com/databeast/cyberhud/display/style"
)

func Registry() *style.Registry[source.Data] { return gpioControlRegistry }
