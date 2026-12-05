package stemma

import (
	"strconv"
	"strings"
	"time"

	"github.com/databeast/cyberhud/display/catalog"
	displaymodes "github.com/databeast/cyberhud/display/modes"
	"github.com/databeast/cyberhud/display/modes/stemma/source"
	"github.com/databeast/cyberhud/display/region"
	"github.com/databeast/cyberhud/display/region/modehints"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/widgets/icons"
	"github.com/databeast/cyberhud/runtime/action"
)

func init() {
	displaymodes.RegisterFactory("stemma", newInstance)
}

// instance implements displaymodes.ModeInstance for the stemma mode.
//
// The I2C scanner is shared by every region showing the mode (see
// source.Acquire): an instance holds it from Activate to Deactivate and the
// last one to leave stops it. If the host has no I2C hardware the scanner
// simply finds nothing, and BuildView returns valid ViewData with no rows.
type instance struct {
	scanner *source.Scanner // held between Activate and Deactivate; nil otherwise
}

func newInstance() displaymodes.ModeInstance {
	return &instance{}
}

func (i *instance) ID() string { return "stemma" }

func (i *instance) Activate() {
	if i.scanner == nil {
		i.scanner = source.Acquire()
	}
}

func (i *instance) Deactivate() {
	if i.scanner != nil {
		i.scanner = nil
		source.Release()
	}
}

func (i *instance) ActionHandler() action.Handler { return Handler{} }

func (i *instance) BuildView() style.ViewData {
	if hints, ok := modehints.Current(); ok {
		return BuildView(i.devices(), hints, icons.Get, displaymodes.Warnings)
	}
	return style.ViewData{Items: []string{"error"}}
}

func (i *instance) RenderCacheKey() uint32 {
	return region.CalcRegionCacheKey(signatureDevices(i.devices()))
}

// devices returns the current device list from the scanner, or nil while the
// instance holds none.
func (i *instance) devices() []*source.Device {
	if i.scanner == nil {
		return nil
	}
	return i.scanner.Devices()
}

// signatureDevices builds a data-change signature string from stemma device
// states. The format encodes presence, bus, and address for each device.
func signatureDevices(devs []*source.Device) string {
	if len(devs) == 0 {
		return "dev:none"
	}

	var b strings.Builder
	for _, d := range devs {
		if d.Present {
			b.WriteByte('1')
		} else {
			b.WriteByte('0')
		}
		b.WriteString(":")
		b.WriteString(d.Bus)
		b.WriteString(":")
		b.WriteString(strconv.FormatUint(uint64(d.Addr), 16))
		b.WriteByte(';')
	}
	return b.String()
}

// SetScannerConfig stores the I2C bus names and scan interval the shared
// scanner starts with. The daemon calls it once, before any region shows the
// mode.
func SetScannerConfig(buses []string, interval time.Duration) {
	source.SetScannerConfig(buses, interval)
}

func init() {
	catalog.Register(catalog.Definition{
		ID:       "stemma",
		Title:    "STEMMA",
		Category: "Data",
		Scope:    "any",
		Summary:  "Detected STEMMA QT / QWIIC device list or compact device summary.",
		Order:    30,
		Options:  catalogOptions(),
	})
	catalog.RegisterCommand(catalog.CommandDefinition{
		Verb:    "stemma",
		Summary: "Query or set STEMMA display options.",
		Usage:   "stemma [style=<registered-style>]",
		Handle:  HandleCommand,
	})
}

// catalogOptions is the policy's own option list, with the style option's
// allowed values filled in from the registry (which the source package cannot
// see).
func catalogOptions() []catalog.OptionDefinition {
	opts := source.DefaultPolicy().Options()
	for i := range opts {
		if opts[i].Key == "style" {
			opts[i].Allowed = stemmaRegistry.RegisteredNames()
		}
	}
	return opts
}
