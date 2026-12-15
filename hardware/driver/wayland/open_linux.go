//go:build linux

package wayland

import (
	"errors"
	"log"
	"os"
	"path/filepath"

	"github.com/databeast/cyberhud/hardware/driver"
)

// open starts cage and opens a full-screen window on it. If WAYLAND_DISPLAY
// is already set, cyberhud is running inside a compositor someone else
// started (by hand, for debugging) and joins that one instead.
func open(cfg driver.DriverConfig) (driver.DrawTarget, error) {
	if socket, ok, err := existingDisplay(); err != nil {
		return nil, err
	} else if ok {
		log.Printf("wayland: WAYLAND_DISPLAY is set; joining the compositor at %s instead of starting cage", socket)
		return newOutput(socket, cfg)
	}

	cage, socket, err := startCage()
	if err != nil {
		return nil, err
	}
	out, err := newOutput(socket, cfg)
	if err != nil {
		cage.stop()
		return nil, err
	}
	out.cage = cage
	return out, nil
}

// existingDisplay returns the socket of the compositor named by
// WAYLAND_DISPLAY, which is a path or a name inside XDG_RUNTIME_DIR.
func existingDisplay() (string, bool, error) {
	name := os.Getenv("WAYLAND_DISPLAY")
	if name == "" {
		return "", false, nil
	}
	if filepath.IsAbs(name) {
		return name, true, nil
	}
	dir := os.Getenv("XDG_RUNTIME_DIR")
	if dir == "" {
		return "", false, errors.New("wayland: WAYLAND_DISPLAY is set but XDG_RUNTIME_DIR is not, so its socket cannot be found")
	}
	return filepath.Join(dir, name), true, nil
}
