package panels

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/databeast/cyberhud/hardware/driver"
)

// Overrides defines optional CLI/config overrides applied to a base panel definition.
type Overrides struct {
	Width              int
	Height             int
	MADCTL             string
	Rotate             string // "true", "false", or "" (unset)
	XOffset            int
	YOffset            int
	Orientation        string            // orientation: "normal", "cw", "flip", "ccw" — applies to all screens
	ScreenOrientations map[string]string // per-screen orientations keyed by screen name
	DCPin              string
	RSTPin             string
	BLPin              string
	BusyPin            string
	InputKey1          string
	InputKey2          string
	InputKey3          string
	InputUp            string
	InputDown          string
	InputLeft          string
	InputRight         string
	InputPress         string
}

// Resolve returns one panel definition with overrides applied. The driver
// and pin overrides are a single-screen panel's; a multi-screen panel's
// screens keep their own.
func Resolve(name string, o Overrides) (Definition, error) {
	def, err := Get(name)
	if err != nil {
		return Definition{}, err
	}

	// scratch takes the screen overrides of a multi-screen panel, which no
	// screen uses.
	scratch := Screen{}
	scr := &scratch
	if !def.Multi() && len(def.Screens) == 1 {
		scr = &def.Screens[0]
	}

	applyPositiveInt(&scr.Driver.Width, o.Width)
	applyPositiveInt(&scr.Driver.Height, o.Height)

	// Apply orientation before raw MADCTL so that MADCTL override still wins.
	var all driver.Orientation
	if orient, ok := trimmedValue(o.Orientation); ok {
		parsed, err := driver.ParseOrientation(orient)
		if err != nil {
			return Definition{}, err
		}
		all = parsed
	}
	perScreen := make(map[string]driver.Orientation, len(o.ScreenOrientations))
	for screenName, orient := range o.ScreenOrientations {
		parsed, err := driver.ParseOrientation(orient)
		if err != nil {
			return Definition{}, fmt.Errorf("screen %q: %w", screenName, err)
		}
		perScreen[strings.ToLower(strings.TrimSpace(screenName))] = parsed
	}
	applyOrientations(&def, all, perScreen)

	if madctl, ok := trimmedValue(o.MADCTL); ok {
		parsed, err := strconv.ParseUint(madctl, 0, 8)
		if err != nil {
			return Definition{}, err
		}
		scr.Driver.MADCTL = byte(parsed)
	}
	if rot, ok := trimmedValue(o.Rotate); ok {
		scr.Driver.Rotate180 = strings.EqualFold(rot, "true") || rot == "1"
	}
	applyNonNegativeInt(&scr.Driver.XOffset, o.XOffset)
	applyNonNegativeInt(&scr.Driver.YOffset, o.YOffset)
	applyPin(&scr.Wiring.DC, o.DCPin)
	applyPin(&scr.Wiring.RST, o.RSTPin)
	applyBLPinOverride(&scr.Wiring.BL, o.BLPin)
	applyPin(&scr.Wiring.Busy, o.BusyPin)
	applyTrimmedString(&def.Inputs.Key1, o.InputKey1)
	applyTrimmedString(&def.Inputs.Key2, o.InputKey2)
	applyTrimmedString(&def.Inputs.Key3, o.InputKey3)
	applyTrimmedString(&def.Inputs.JoyUp, o.InputUp)
	applyTrimmedString(&def.Inputs.JoyDown, o.InputDown)
	applyTrimmedString(&def.Inputs.JoyLeft, o.InputLeft)
	applyTrimmedString(&def.Inputs.JoyRight, o.InputRight)
	applyTrimmedString(&def.Inputs.JoyPressed, o.InputPress)
	return def, nil
}

func trimmedValue(s string) (string, bool) {
	s = strings.TrimSpace(s)
	return s, s != ""
}

func applyTrimmedString(dst *string, value string) {
	if v, ok := trimmedValue(value); ok {
		*dst = v
	}
}

func applyPin(dst *Pin, value string) {
	if v, ok := trimmedValue(value); ok {
		*dst = Pin(v)
	}
}

func applyBLPinOverride(dst *Pin, value string) {
	if v, ok := trimmedValue(value); ok {
		if strings.EqualFold(v, "none") || v == "-" {
			*dst = ""
			return
		}
		*dst = Pin(v)
	}
}

func applyPositiveInt(dst *int, value int) {
	if value > 0 {
		*dst = value
	}
}

func applyNonNegativeInt(dst *int, value int) {
	if value >= 0 {
		*dst = value
	}
}
