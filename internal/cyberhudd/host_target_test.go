package cyberhudd

import (
	"errors"
	"image"
	"strings"
	"testing"

	"github.com/databeast/cyberhud/hardware/driver"
	"github.com/databeast/cyberhud/hardware/panelcap"
	"github.com/databeast/cyberhud/hardware/panels"
)

// closingTarget is a host draw target that records being closed.
type closingTarget struct {
	sizedDrawTarget
	closed bool
}

func (c *closingTarget) Close() error {
	c.closed = true
	return nil
}

func TestInitDisplayTargets_HostPathTaken(t *testing.T) {
	target := &closingTarget{sizedDrawTarget: sizedDrawTarget{bounds: image.Rect(0, 0, 480, 800)}}
	var gotCfg driver.DriverConfig
	registerTestDriver(t, driver.Definition{
		ID:         "test-host-path",
		Capability: panelcap.ColorFast,
		NewHost: func(cfg driver.DriverConfig) (driver.DrawTarget, error) {
			gotCfg = cfg
			return target, nil
		},
	})

	profile := panels.Definition{
		Name:    "test-host-panel",
		Screens: []panels.Screen{{Controller: "test-host-path", Driver: driver.DriverConfig{Width: 480, Height: 800}}},
	}
	positions, cleanup, controller, err := initDisplayTargets(profile, "")
	if err != nil {
		t.Fatalf("initDisplayTargets: %v", err)
	}
	if controller != "test-host-path" {
		t.Errorf("controller = %q", controller)
	}
	if gotCfg.Width != 480 || gotCfg.Height != 800 {
		t.Errorf("factory got config %+v", gotCfg)
	}
	if len(positions) != 1 || positions[0].Name != "main" || positions[0].Bounds != image.Rect(0, 0, 480, 800) {
		t.Errorf("positions = %+v", positions)
	}
	cleanup()
	if !target.closed {
		t.Error("cleanup did not close the host target")
	}
}

func TestInitDisplayTargets_HostFactoryError(t *testing.T) {
	registerTestDriver(t, driver.Definition{
		ID:         "test-host-error",
		Capability: panelcap.ColorFast,
		NewHost: func(driver.DriverConfig) (driver.DrawTarget, error) {
			return nil, errors.New("no compositor")
		},
	})
	_, _, _, err := initDisplayTargets(panels.Definition{Name: "p", Screens: []panels.Screen{{Controller: "test-host-error"}}}, "")
	if err == nil || !strings.Contains(err.Error(), "no compositor") {
		t.Errorf("err = %v, want the factory error", err)
	}
}

func TestInitDisplayTargets_HostDriverRejectedOnMultiScreen(t *testing.T) {
	registerTestDriver(t, driver.Definition{
		ID:         "test-host-multi",
		Capability: panelcap.ColorFast,
		NewHost: func(driver.DriverConfig) (driver.DrawTarget, error) {
			return &sizedDrawTarget{bounds: image.Rect(0, 0, 10, 10)}, nil
		},
	})
	profile := panels.Definition{
		Name:    "p",
		Screens: []panels.Screen{
			{Name: "main", Controller: "test-host-multi"},
			{Name: "aux", Controller: "test-host-multi"},
		},
	}
	_, _, _, err := initDisplayTargets(profile, "")
	if err == nil || !strings.Contains(err.Error(), "multi-screen") {
		t.Errorf("err = %v, want a multi-screen rejection", err)
	}
}

func TestHyperPixelPanelRegistered(t *testing.T) {
	def, err := panels.Get("pimoroni-hyperpixel-4.0")
	if err != nil {
		t.Fatal(err)
	}
	if def.Primary().Controller != "wayland" || def.Primary().Driver.Width != 480 || def.Primary().Driver.Height != 800 || def.Primary().Geometry().Capability.Mono() {
		t.Errorf("definition = %+v", def)
	}
	if def.PPI < 230 || def.PPI > 236 {
		t.Errorf("PPI = %.1f, want about 233", def.PPI)
	}
	drv, ok := driver.Get("wayland")
	if !ok || drv.NewHost == nil {
		t.Fatal("wayland driver is not registered as a host driver")
	}
}
