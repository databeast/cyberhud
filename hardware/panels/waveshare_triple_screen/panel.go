package waveshare_triple_screen

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/hardware/driver"
	_ "github.com/databeast/cyberhud/hardware/driver/st7735s"
	_ "github.com/databeast/cyberhud/hardware/driver/st7789"
	"github.com/databeast/cyberhud/hardware/input"
	"github.com/databeast/cyberhud/hardware/panels"
)

func init() {
	panels.Register(panels.Definition{
		Name:        "waveshare-triple-screen",
		Description: "Waveshare Zero LCD HAT A triple-screen (main 1.3in ST7789 + dual 0.96in ST7735S)",
		Screens: []panels.Screen{
			{
				Name:       "main",
				Controller: "st7789",
				Wiring:     panels.Wiring{SPI: panels.SPI(1, 0), DC: panels.GPIO22, RST: panels.GPIO27, BL: panels.GPIO19},
				Policy:     panels.ModePolicy{Default: "menu"},
				Driver:     driver.DriverConfig{Width: 240, Height: 240, MADCTL: driver.MadctlMX},
				Position:   &panels.Position{X: 80, Y: 0},
				MirrorX:    true,
				PPI:        panels.CalcPPI(240, 240, 1.3),
				Orientations: map[driver.Orientation]driver.OrientationConfig{
					driver.OrientationNormal: {MADCTL: driver.MadctlMX, MirrorX: true},
					driver.OrientationFlip:   {MADCTL: driver.MadctlMY, YOffset: 80, MirrorX: true},
					driver.OrientationCW:     {MADCTL: driver.MadctlMV | driver.MadctlMX},
					driver.OrientationCCW:    {MADCTL: driver.MadctlMV | driver.MadctlMY},
				},
			},
			{
				Name:       "left-aux",
				Controller: "st7735s",
				Wiring:     panels.Wiring{SPI: panels.SPI(0, 0), DC: panels.GPIO4, RST: panels.GPIO24, BL: panels.GPIO13},
				Policy:     panels.ModePolicy{Default: "stemma"},
				Driver:     driver.DriverConfig{Width: 160, Height: 80, MADCTL: driver.MadctlMY | driver.MadctlMV | driver.MadctlBGR, XOffset: 1, YOffset: 26, InvertColors: true},
				Position:   &panels.Position{X: 0, Y: 0},
				Rotation:   panels.Rot90,
				PPI:        panels.CalcPPI(160, 80, 0.96),
				Orientations: map[driver.Orientation]driver.OrientationConfig{
					driver.OrientationNormal: {MADCTL: driver.MadctlMY | driver.MadctlMV | driver.MadctlBGR, XOffset: 1, YOffset: 26},
					driver.OrientationFlip:   {MADCTL: driver.MadctlMX | driver.MadctlMV | driver.MadctlBGR, XOffset: 1, YOffset: 26},
				},
			},
			{
				Name:       "right-aux",
				Controller: "st7735s",
				Wiring:     panels.Wiring{SPI: panels.SPI(0, 1), DC: panels.GPIO5, RST: panels.GPIO23, BL: panels.GPIO12},
				Policy:     panels.ModePolicy{Default: "gpio"},
				Driver:     driver.DriverConfig{Width: 160, Height: 80, MADCTL: driver.MadctlMY | driver.MadctlMV | driver.MadctlBGR, XOffset: 1, YOffset: 26, InvertColors: true},
				Position:   &panels.Position{X: 320, Y: 0},
				Rotation:   panels.Rot90,
				PPI:        panels.CalcPPI(160, 80, 0.96),
				Orientations: map[driver.Orientation]driver.OrientationConfig{
					driver.OrientationNormal: {MADCTL: driver.MadctlMY | driver.MadctlMV | driver.MadctlBGR, XOffset: 1, YOffset: 26},
					driver.OrientationFlip:   {MADCTL: driver.MadctlMX | driver.MadctlMV | driver.MadctlBGR, XOffset: 1, YOffset: 26},
				},
			},
		},
		Inputs: []input.Input{
			{ID: input.But1, Label: "KEY1", Pin: panels.GPIO25},
			{ID: input.But2, Label: "KEY2", Pin: panels.GPIO26},
		},

		// The main screen is on SPI1 (/dev/spidev1.0), which the Raspberry Pi
		// does not enable by default.
		BootConfig: []string{"dtoverlay=spi1-1cs"},
	})

	// Per-screen aliases (compound keys)
	style.RegisterAliases("waveshare-triple-screen/main", map[string]string{
		"dashboard": "color-fast-240x240",
		"clock":     "color-fast-240x240",
		"thermal":   "color-fast-240x240-overview",
		"ticker":    "color-fast-240x240",
		"wifi":      "color-fast-240x240",
		"gpio":      "color-fast-240x240",
		"serial":    "color-fast-240x240",
	})
	style.RegisterAliases("waveshare-triple-screen/left-aux", map[string]string{
		"stemma":  "color-fast-160x80",
		"gpio":    "color-fast-160x80",
		"thermal": "color-fast-160x80-minimal",
		"ticker":  "color-fast-160x80",
		"serial":  "color-fast-160x80",
	})
	style.RegisterAliases("waveshare-triple-screen/right-aux", map[string]string{
		"gpio":    "color-fast-160x80",
		"stemma":  "color-fast-160x80",
		"thermal": "color-fast-160x80-minimal",
		"ticker":  "color-fast-160x80",
		"serial":  "color-fast-160x80",
	})

	// Parent-level fallback aliases
	style.RegisterAliases("waveshare-triple-screen", map[string]string{
		"clock":  "color-fast-240x240",
		"serial": "color-fast-240x240",
	})
}
