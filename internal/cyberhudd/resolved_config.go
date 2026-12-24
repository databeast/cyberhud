package cyberhudd

import (
	"encoding/json"
	"flag"
	"fmt"
	"strings"
	"time"

	"github.com/databeast/cyberhud/display/region"
	"github.com/databeast/cyberhud/hardware/input"
	"github.com/databeast/cyberhud/hardware/keyboard"
	"github.com/databeast/cyberhud/hardware/panels"
	"github.com/databeast/cyberhud/runtime/inputbindings"
)

// ResolvedConfig is the daemon's effective configuration: the command-line
// flags, with the config file filling in every flag that was not given.
// The merge, "config dump" and the panel overrides all come from it.
type ResolvedConfig struct {
	Socket   string
	I2C      string // comma-separated bus paths
	Scan     time.Duration
	Display  DisplayConfig
	Policies map[string]json.RawMessage // mode ID → saved policy, from the file
	// Timing is the gesture timing, from the file; unset values are defaults.
	Timing input.Timing
	// Bindings are the saved input bindings by panel name, from the file.
	// They change while the daemon runs, so Dump leaves them out.
	Bindings map[string]inputbindings.FileTable
	// Keyboard is the optional keyboard input.
	Keyboard KeyboardConfig
}

// KeyboardConfig is the keyboard part of ResolvedConfig.
type KeyboardConfig struct {
	Enabled     bool
	GrabOnStart bool
	// Chord is the grab chord; empty is the default.
	Chord []keyboard.Code
	// Keys are the keys that are inputs.
	Keys []keyboard.Code
}

// BindingsFor is the saved bindings for panel, and whether the file has any.
func (c ResolvedConfig) BindingsFor(panel string) (inputbindings.FileTable, bool) {
	ft, ok := c.Bindings[strings.ToLower(strings.TrimSpace(panel))]
	return ft, ok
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
	// Inputs are the input pin overrides by input ID: the -inputs flag, else
	// display.inputs.
	Inputs map[input.ID]string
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
	inputs                          *string
	keyboard, keyboardGrab          *bool
}

// parseKeys reads key names, naming the setting a bad one is in.
func parseKeys(setting string, names []string) ([]keyboard.Code, error) {
	out := make([]keyboard.Code, 0, len(names))
	for _, n := range names {
		c, err := keyboard.ParseCode(n)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", setting, err)
		}
		out = append(out, c)
	}
	return out, nil
}

// parseInputPins parses the -inputs flag: comma-separated ID=PIN pairs.
func parseInputPins(s string) (map[input.ID]string, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil, nil
	}
	out := map[input.ID]string{}
	for _, pair := range strings.Split(s, ",") {
		id, pin, ok := strings.Cut(pair, "=")
		id, pin = strings.TrimSpace(id), strings.TrimSpace(pin)
		if !ok || id == "" || pin == "" {
			return nil, fmt.Errorf("-inputs: %q is not ID=PIN", strings.TrimSpace(pair))
		}
		out[input.ID(id).Normal()] = pin
	}
	return out, nil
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
		},
	}
	pins, err := parseInputPins(*f.inputs)
	if err != nil {
		return c, err
	}
	c.Display.Inputs = pins
	if f.keyboard != nil {
		c.Keyboard.Enabled = *f.keyboard
	}
	if f.keyboardGrab != nil {
		c.Keyboard.GrabOnStart = *f.keyboardGrab
	}
	if file == nil {
		return c, nil
	}
	if kb := file.Keyboard; kb != nil {
		if kb.Enabled != nil && !seen["keyboard"] {
			c.Keyboard.Enabled = *kb.Enabled
		}
		if kb.GrabOnStart != nil && !seen["keyboard-grab"] {
			c.Keyboard.GrabOnStart = *kb.GrabOnStart
		}
		if c.Keyboard.Chord, err = parseKeys("keyboard.grab_chord", kb.GrabChord); err != nil {
			return c, err
		}
		if c.Keyboard.Keys, err = parseKeys("keyboard.keys", kb.Keys); err != nil {
			return c, err
		}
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
	if !seen["inputs"] && len(fd.Inputs) > 0 {
		d.Inputs = make(map[input.ID]string, len(fd.Inputs))
		for id, pin := range fd.Inputs {
			d.Inputs[input.ID(id).Normal()] = strings.TrimSpace(pin)
		}
	}

	// Orientation and layout exist only in the file.
	if o := fd.Orientation; o != nil {
		d.Orientation = o.Single
		if len(o.PerScreen) > 0 {
			d.ScreenOrientations = o.PerScreen
		}
	}
	d.Layout = fd.Layout
	c.Policies = file.Policies
	if in := file.Input; in != nil {
		if in.LongPressMS != nil {
			c.Timing.Long = time.Duration(*in.LongPressMS) * time.Millisecond
		}
		if in.DoublePressMS != nil {
			c.Timing.Double = time.Duration(*in.DoublePressMS) * time.Millisecond
		}
	}
	if len(file.Bindings) > 0 {
		c.Bindings = make(map[string]inputbindings.FileTable, len(file.Bindings))
		for panel, ft := range file.Bindings {
			c.Bindings[strings.ToLower(strings.TrimSpace(panel))] = ft
		}
	}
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
		Inputs:             d.Inputs,
	}
}

// Dump returns every effective setting as indented JSON in the config file's
// own format, so a dump can be saved as a config file. Settings at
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
		},
		// Policies are left out: they change while the daemon runs, and
		// "policy dump" reports the current ones.
	}
	if c.Timing.Long > 0 || c.Timing.Double > 0 {
		fc.Input = &fileInputConfig{}
		if c.Timing.Long > 0 {
			fc.Input.LongPressMS = ptr(int(c.Timing.Long / time.Millisecond))
		}
		if c.Timing.Double > 0 {
			fc.Input.DoublePressMS = ptr(int(c.Timing.Double / time.Millisecond))
		}
	}
	if kb := c.Keyboard; kb.Enabled || kb.GrabOnStart || len(kb.Chord) > 0 || len(kb.Keys) > 0 {
		fk := &fileKeyboardConfig{}
		if kb.Enabled {
			fk.Enabled = ptr(true)
		}
		if kb.GrabOnStart {
			fk.GrabOnStart = ptr(true)
		}
		for _, code := range kb.Chord {
			fk.GrabChord = append(fk.GrabChord, code.Name())
		}
		for _, code := range kb.Keys {
			fk.Keys = append(fk.Keys, code.Name())
		}
		fc.Keyboard = fk
	}
	fd := &fc.Display
	if len(d.Inputs) > 0 {
		fd.Inputs = make(map[string]string, len(d.Inputs))
		for id, pin := range d.Inputs {
			fd.Inputs[string(id)] = pin
		}
	}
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
