package stemma

import (
	"time"

	"github.com/databeast/cyberhud/display/catalog"
	"github.com/databeast/cyberhud/display/modeapi"
	displaymodes "github.com/databeast/cyberhud/display/modes"
	"github.com/databeast/cyberhud/display/modes/stemma/source"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/widgets/icons"
)

func init() {
	displaymodes.RegisterFactory("stemma", newInstance)
}

// instance implements modeapi.ModeInstance for the stemma mode.
//
// The I2C scanner is shared by every region showing the mode (see
// source.Acquire): an instance holds it from Activate to Deactivate and the
// last one to leave stops it. If the host has no I2C hardware the scanner
// simply finds nothing, and BuildView returns valid ViewData with no rows.
type instance struct {
	displaymodes.PanelHints
	scanner  *source.Scanner // held between Activate and Deactivate; nil otherwise
	warnings []string
}

func newInstance(env modeapi.Env) modeapi.ModeInstance {
	return &instance{PanelHints: displaymodes.NewPanelHints(env), warnings: env.Warnings}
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

func (i *instance) ActionHandler() modeapi.Handler { return Handler{} }

func (i *instance) BuildView() style.ViewData {
	if hints, ok := i.Hints(); ok {
		return BuildView(i.devices(), hints, icons.Get, i.warnings)
	}
	return style.PlainText("error")
}

// devices returns the current device list from the scanner, or nil while the
// instance holds none.
func (i *instance) devices() []*source.Device {
	if i.scanner == nil {
		return nil
	}
	return i.scanner.Devices()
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
		Options:  policy.Options(),
	})
}
