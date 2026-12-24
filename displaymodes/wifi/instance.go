package wifi

import (
	"github.com/databeast/cyberhud/display"
	"github.com/databeast/cyberhud/display/catalog"
	"github.com/databeast/cyberhud/display/modeapi"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/wifi/source"
)

func init() {
	display.RegisterFactory("wifi", newInstance)
}

// instance implements modeapi.ModeInstance for the wifi mode.
type instance struct {
	modeapi.PanelHints
	gatherer source.Gatherer
}

func newInstance(env modeapi.Env) modeapi.ModeInstance {
	return &instance{PanelHints: modeapi.NewPanelHints(env)}
}

func (i *instance) ID() string  { return "wifi" }
func (i *instance) Activate()   { i.gatherer.Reset() }
func (i *instance) Deactivate() {} // wifi has no background work

func (i *instance) BuildView() style.ViewData {
	hints, ok := i.Hints()
	if !ok {
		return style.PlainText("error")
	}
	return buildView(hints, gatherWifi(&i.gatherer))
}

func init() {
	catalog.Register(catalog.Definition{
		ID:       "wifi",
		Title:    "WiFi",
		Category: "System",
		Summary:  "Real-time wireless network status with signal bars, quality bar, and connection details.",
		Order:    30,
		Options:  policy.Options(),
	})
	policy.Register("Query or set WiFi display options.")
}
