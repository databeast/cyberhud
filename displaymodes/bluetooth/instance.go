package bluetooth

import (
	"image"
	"time"

	"github.com/databeast/cyberhud/display"
	"github.com/databeast/cyberhud/display/catalog"
	"github.com/databeast/cyberhud/display/modeapi"
	"github.com/databeast/cyberhud/display/modekit"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
	"github.com/databeast/cyberhud/displaymodes/bluetooth/source"
)

// modeID is the mode's ID and command verb.
const modeID = "bluetooth"

func init() {
	display.RegisterFactory(modeID, newInstance)
}

func init() {
	catalog.Register(catalog.Definition{
		ID:       modeID,
		Title:    "Bluetooth",
		Category: "System",
		Summary:  "Paired Bluetooth devices with their connection state and battery, connected or disconnected from the panel's buttons.",
		Order:    31,
		Options:  policy.Options(),
		Actions:  actions,
	})
}

// instance implements modeapi.ModeInstance for the bluetooth mode. It owns
// the selection, which the next and previous item actions move and the
// select action acts on, the reader that keeps the host's Bluetooth state
// current, and the jobs running the actions the user chose.
type instance struct {
	modeapi.PanelHints
	modeapi.RegionClock
	cursor, topRow int
	// shown is the entries the last frame drew, which select acts on.
	shown  []source.Entry
	reader *source.Reader
	jobs   *source.Jobs
}

// readBluetooth reads the host's Bluetooth state. Tests replace it so no
// test reads the adapter of the machine it runs on.
var readBluetooth source.Lister = source.ReadHost

func newInstance(env modeapi.Env) modeapi.ModeInstance {
	return &instance{
		PanelHints:  modeapi.NewPanelHints(env),
		RegionClock: modeapi.NewRegionClock(env),
		reader:      source.NewReader(readBluetooth),
		jobs:        source.NewJobs(),
	}
}

// blinkHalf is half the busy lamp's blink period: lit, then dark, for this
// long each.
const blinkHalf = 400 * time.Millisecond

// tickRate is the mode's render cadence: fast enough for the busy lamp's
// blink to keep time.
type tickRate struct{}

func (tickRate) PreferredTickInterval() time.Duration { return blinkHalf / 2 }

func init() {
	modeapi.RegisterTickRate(modeID, tickRate{})
}

// blinkOn is the busy lamp's phase at the region clock's instant. A slow
// panel cannot blink, so its busy lamp stays lit.
func (i *instance) blinkOn(fast bool) bool {
	if !fast {
		return true
	}
	return (i.Clock().Now().UnixMilli()/blinkHalf.Milliseconds())%2 == 0
}

func (i *instance) ID() string { return modeID }

// Activate starts reading the host's Bluetooth state in the background.
func (i *instance) Activate() { i.reader.Start() }

// Deactivate stops the reader. Running actions finish on their own.
func (i *instance) Deactivate() { i.reader.Stop() }

func (i *instance) BuildView() style.ViewData {
	hints, ok := i.Hints()
	if !ok {
		hints = textlayout.DefaultTextHints(image.Rect(0, 0, 240, 240))
	}
	reading, ok := i.reader.Latest()
	if !ok {
		// Built before Activate: read once now rather than draw an empty list.
		i.reader.Read()
		reading, _ = i.reader.Latest()
	}
	entries := source.Entries(reading, i.jobs.Snapshot())
	pal := source.PaletteFor(hints.Capability)
	blink := i.blinkOn(hints.Capability.Fast())
	// The style decides the face, so it decides how many rows show. Clamp the
	// selection to that window, and rebuild when the clamp moved it, so the
	// style always sees the selection it is drawn with.
	vd := buildView(hints, source.BuildData(entries, pal, i.cursor, i.topRow, blink))
	cursor, topRow := modekit.ClampList(i.cursor, i.topRow, vd.Text.Visible, len(entries))
	if cursor != i.cursor || topRow != i.topRow {
		i.cursor, i.topRow = cursor, topRow
		vd = buildView(hints, source.BuildData(entries, pal, cursor, topRow, blink))
	}
	i.shown = entries
	return vd
}
