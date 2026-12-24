package servicemon

import (
	"image"
	"time"

	"github.com/databeast/cyberhud/display"
	"github.com/databeast/cyberhud/display/catalog"
	"github.com/databeast/cyberhud/display/modeapi"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
	"github.com/databeast/cyberhud/displaymodes/servicemon/source"
	"github.com/databeast/cyberhud/runtime/host"
)

// modeID is the mode's ID and command verb.
const modeID = "servicemon"

func init() {
	display.RegisterFactory(modeID, newInstance)
}

func init() {
	catalog.Register(catalog.Definition{
		ID:       modeID,
		Title:    "Service Monitor",
		Category: "System",
		Summary:  "Which TCP and UDP ports you listed are bound on a network interface, and the process holding each.",
		Order:    37,
		Options:  policy.Options(),
	})
}

// instance implements modeapi.ModeInstance for the servicemon mode. It owns the
// reader that keeps the host's socket list current and the animator that
// remembers changes of state, so each region animates its own.
type instance struct {
	modeapi.PanelHints
	modeapi.RegionClock
	reader *source.Reader
	anim   animator
}

// script, when set, supplies every frame's reading in place of the host's
// sockets, and keeps the instance from reading the host at all. Tests set it
// (SetScript) so no test reads the sockets of the machine it runs on and a
// snapshot shows a scripted story.
var script func() source.Reading

func newInstance(env modeapi.Env) modeapi.ModeInstance {
	return &instance{
		PanelHints:  modeapi.NewPanelHints(env),
		RegionClock: modeapi.NewRegionClock(env),
		reader:      source.NewReader(source.ReadHost, host.WebAddr, func() time.Duration { return policy.Get().Poll }),
	}
}

// frameTick is the mode's render cadence: fast enough for the fades, the
// scramble and the sweeps to look smooth.
const frameTick = 100 * time.Millisecond

// tickRate registers frameTick.
type tickRate struct{}

func (tickRate) PreferredTickInterval() time.Duration { return frameTick }

func init() {
	modeapi.RegisterTickRate(modeID, tickRate{})
}

func (i *instance) ID() string { return modeID }

// Activate starts reading the host's sockets in the background.
func (i *instance) Activate() {
	if script == nil {
		i.reader.Start()
	}
}

// Deactivate stops the reader.
func (i *instance) Deactivate() { i.reader.Stop() }

func (i *instance) BuildView() style.ViewData {
	hints, ok := i.Hints()
	if !ok {
		hints = textlayout.DefaultTextHints(image.Rect(0, 0, 240, 240))
	}
	if script != nil {
		return buildViewAt(hints, script(), i.Clock().Now(), &i.anim)
	}
	reading, ok := i.reader.Latest()
	if !ok {
		// Built before Activate: read once now rather than draw an empty list.
		i.reader.Read()
		reading, _ = i.reader.Latest()
	}
	return buildViewAt(hints, reading, i.Clock().Now(), &i.anim)
}
