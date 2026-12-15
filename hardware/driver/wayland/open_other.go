//go:build !linux

package wayland

import (
	"errors"

	"github.com/databeast/cyberhud/hardware/driver"
)

func open(driver.DriverConfig) (driver.DrawTarget, error) {
	return nil, errors.New("wayland: display output is only available on Linux")
}
