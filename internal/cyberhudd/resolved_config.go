package cyberhudd

import (
	"encoding/json"
	"flag"
	"fmt"
	"strings"
	"time"

	"github.com/databeast/cyberhud/display/region"
	"github.com/databeast/cyberhud/hardware/panels"
)

// ResolvedConfig is the daemon's effective configuration: the command-line
// flags, with the config file filling in every flag that was not given (Req
// 34.1). The merge, "config dump" and the panel overrides all come from it.
type ResolvedConfig struct {
	Socket   string
	I2C      string // comma-separated bus paths
	Scan     time.Duration
	Display  DisplayConfig
	Policies map[string]json.RawMessage // mode ID → saved policy, from the file
}

// DisplayConfig is the display part of ResolvedConfig. An int of -1 means
// "use the panel's own value", as for the flags.
type DisplayConfig struct {
	Disabled bool
	NoInput  bool
	Panel    string
	PPI      float64 // 0: no override

	Width, Height    int
	XOffset, YOffset int
	MADCTL           string
	Rotate           string // "true", "false", or "" (panel default)

	// Orientation applies to every screen; ScreenOrientations, by screen
	// name, comes from the per-screen form of display.orientation.
	Orientation        string
	ScreenOrientations map[string]string
	Layout             map[string][]region.SliceConfig

	DC, RST, BL, Busy string
	Inputs            InputPins
}

// InputPins are the input GPIO pin overrides.
type InputPins struct {
	Key1, Key2, Key3             string
	Up, Down, Left, Right, Press string
}

// daemonFlags are the parsed command-line flags that ResolvedConfig merges.
type daemonFlags struct {
	socket, i2c                     *string
	scan                            *time.Duration
	noDisplay, noInput              *bool
	panel                           *string
	width, height, xOffset, yOffset *int
	madctl, rotate                  *string
	ppi                             *float64
	dc, rst, bl, busy               *string
	key1, key2, key3                *string
	up, down, left, right, press    *string
}

// seenFlags returns the names of the flags given on the command line.
func seenFlags() map[string]bool {
	seen := map[string]bool{}
	flag.Visit(func(f *flag.Flag) { seen[f.Name] = true })
	return seen
}

// resolveConfig merges flags and file: a flag given on the command line wins,
// otherwise a value the file sets, otherwise the flag's default.
func resolveConfig(f daemonFlags, seen map[string]bool, file *fileConfig) (ResolvedConfig, error) {
	c := ResolvedConfig{
		Socket: *f.socket,
		I2C:    *f.i2c,
		Scan:   *f.scan,
		Display: DisplayConfig{
			Disabled: *f.noDisplay,
			NoInput:  *f.noInput,
			Panel:    strings.TrimSpace(*f.panel),
			PPI:      *f.ppi,
			Width:    *f.width, Height: *f.height,
			XOffset: *f.xOffset, YOffset: *f.yOffset,
			MADCTL: *f.madctl, Rotate: *f.rotate,
			DC: *f.dc, RST: *f.rst, BL: *f.bl, Busy: *f.busy,
			Inputs: InputPins{
				Key1: *f.key1, Key2: *f.key2, Key3: *f.key3,
				Up: *f.up, Down: *f.down, Left: *f.left, Right: *f.right, Press: *f.press,
			},
		},
	}
	if file == nil {
		return c, nil
	}

	str := func(name string, dst *string, v string) {
		if v = strings.TrimSpace(v); !seen[name] && v != "" {
			*dst = v
		}
	}
	num := func(name string, dst *int, v *int) {
		if !seen[name] && v != nil {
			*dst = *v
		}
	}
	boolean := func(name string, dst *bool, v *bool) {
		if !seen[name] && v != nil {
			*dst = *v
		}
	}

	str("socket", &c.Socket, file.Socket)
	str("i2c", &c.I2C, file.I2C)
	if s := strings.TrimSpace(file.Scan); !seen["scan"] && s != "" {
		d, err := time.ParseDuration(s)
		if err != nil {
			return c, fmt.Errorf("config scan: %w", err)
		}
		c.Scan = d
	}

	fd, d := file.Display, &c.Display
	boolean("nodisplay", &d.Disabled, fd.Disabled)
	boolean("noinput", &d.NoInput, fd.DisableInput)
	str("panel", &d.Panel, fd.Profile)
	if !seen["display-ppi"] && fd.PPI != nil && *fd.PPI > 0 {
		d.PPI = *fd.PPI
	}
	num("display-width", &d.Width, fd.Width)
	num("display-height", &d.Height, fd.Height)
	num("display-x-offset", &d.XOffset, fd.XOffset)
	num("display-y-offset", &d.YOffset, fd.YOffset)
	str("display-madctl", &d.MADCTL, fd.MADCTL)
	if !seen["display-rotate"] && fd.Rotate != nil {
		d.Rotate = fmt.Sprint(*fd.Rotate)
	}
	str("display-dc", &d.DC, fd.DC)
	str("display-rst", &d.RST, fd.RST)
	str("display-bl", &d.BL, fd.BL)
	str("display-busy", &d.Busy, fd.Busy)
	str("input-key1", &d.Inputs.Key1, fd.InputKey1)
	str("input-key2", &d.Inputs.Key2, fd.InputKey2)
	str("input-key3", &d.Inputs.Key3, fd.InputKey3)
	str("input-up", &d.Inputs.Up, fd.InputUp)
	str("input-down", &d.Inputs.Down, fd.InputDown)
	str("input-left", &d.Inputs.Left, fd.InputLeft)
	str("input-right", &d.Inputs.Right, fd.InputRight)
	str("input-press", &d.Inputs.Press, fd.InputPress)

	// Orientation and layout exist only in the file.
	if o := fd.Orientation; o != nil {
		d.Orientation = o.Single
		if len(o.PerScreen) > 0 {
			d.ScreenOrientations = o.PerScreen
		}
	}
	d.Layout = fd.Layout
	c.Policies = file.Policies
	return c, nil
}

// PanelOverrides returns the overrides panels.Resolve applies to the panel.
func (c ResolvedConfig) PanelOverrides() panels.Overrides {
	d := c.Display
	return panels.Overrides{
		Width:              d.Width,
		Height:             d.Height,
		MADCTL:             d.MADCTL,
		Rotate:             d.Rotate,
		XOffset:            d.XOffset,
		YOffset:            d.YOffset,
		Orientation:        d.Orientation,
		ScreenOrientations: d.ScreenOrientations,
		DCPin:              d.DC,
		RSTPin:             d.RST,
		BLPin:              d.BL,
		BusyPin:            d.Busy,
		InputKey1:          d.Inputs.Key1,
		InputKey2:          d.Inputs.Key2,
		InputKey3:          d.Inputs.Key3,
		InputUp:            d.Inputs.Up,
		InputDown:          d.Inputs.Down,
		InputLeft:          d.Inputs.Left,
		InputRight:         d.Inputs.Right,
		InputPress:         d.Inputs.Press,
	}
}

// Dump returns every effective setting as indented JSON in the config file's
// own format, so a dump can be saved as a config file (Req 34.2). Settings at
// their "use the panel default" value are left out, as a config file would,
// and so are the mode policies ("policy dump" has the live ones).
func (c ResolvedConfig) Dump() string {
	d := c.Display
	fc := fileConfig{
		Socket: c.Socket,
		I2C:    c.I2C,
		Scan:   c.Scan.String(),
		Display: fileDisplayConfig{
			Profile:    d.Panel,
			MADCTL:     d.MADCTL,
			Layout:     d.Layout,
			DC:         d.DC,
			RST:        d.RST,
			BL:         d.BL,
			Busy:       d.Busy,
			InputKey1:  d.Inputs.Key1,
			InputKey2:  d.Inputs.Key2,
			InputKey3:  d.Inputs.Key3,
			InputUp:    d.Inputs.Up,
			InputDown:  d.Inputs.Down,
			InputLeft:  d.Inputs.Left,
			InputRight: d.Inputs.Right,
			InputPress: d.Inputs.Press,
		},
		// Policies are left out: they change while the daemon runs, and
		// "policy dump" reports the current ones.
	}
	fd := &fc.Display
	if d.Disabled {
		fd.Disabled = ptr(true)
	}
	if d.NoInput {
		fd.DisableInput = ptr(true)
	}
	if d.PPI > 0 {
		fd.PPI = ptr(d.PPI)
	}
	for _, v := range []struct {
		dst **int
		val int
	}{{&fd.Width, d.Width}, {&fd.Height, d.Height}, {&fd.XOffset, d.XOffset}, {&fd.YOffset, d.YOffset}} {
		if v.val != -1 {
			*v.dst = ptr(v.val)
		}
	}
	switch strings.ToLower(strings.TrimSpace(d.Rotate)) {
	case "true":
		fd.Rotate = ptr(true)
	case "false":
		fd.Rotate = ptr(false)
	}
	switch {
	case len(d.ScreenOrientations) > 0:
		fd.Orientation = &orientationField{PerScreen: d.ScreenOrientations}
	case d.Orientation != "":
		fd.Orientation = &orientationField{Single: d.Orientation}
	}
	data, err := json.MarshalIndent(fc, "", "  ")
	if err != nil {
		return ""
	}
	return string(data)
}

func ptr[T any](v T) *T { return &v }
