package menu

import (
	"image"
	"time"

	"github.com/databeast/cyberhud/display"
	"github.com/databeast/cyberhud/display/catalog"
	"github.com/databeast/cyberhud/display/modeapi"
	"github.com/databeast/cyberhud/display/modekit"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
	"github.com/databeast/cyberhud/displaymodes/menu/source"
	"github.com/databeast/cyberhud/runtime/host"
)

func init() {
	display.RegisterFactory(string(display.Menu), newInstance)
}

func init() {
	catalog.Register(catalog.Definition{
		ID:       string(display.Menu),
		Title:    "Menu",
		Category: "Meta",
		Summary:  "Interactive main menu for navigating top-level screens, sending them to other regions, rebooting or powering off the host, and starting or stopping services.",
		Order:    10,
		Options:  policy.Options(),
		Actions:  actions,
	})
}

// confirmWindow is how long a power or service entry waits for its
// confirming press.
const confirmWindow = 5 * time.Second

// instance implements modeapi.ModeInstance for the menu mode. It owns the
// selection, which its next and previous entry actions move and its select
// action acts on: a mode entry becomes a switch request (after choosing the
// region, when several could show it), and a power or service entry arms on
// the first press and runs on the second.
type instance struct {
	modeapi.PanelHints
	modeapi.RegionClock
	here           string                      // the menu's own region
	allowed        []string                    // the region's allowed modes; empty is all
	peers          func() []modeapi.RegionInfo // the layout's regions; nil outside one
	cursor, topRow int
	// shown is the entries the last frame drew, which select acts on.
	shown []source.Entry
	// armed is the entry waiting for its confirming press, since armedAt;
	// -1 when none.
	armed   int
	armedAt time.Time
	// failed reports an action that failed, until the selection moves.
	failed source.Note
	// choosing is the mode whose region is being chosen, and acting the unit
	// whose actions show; "" when the page's own list shows. At most one is
	// set. listCursor and listTop are where that list was, to return to.
	choosing            modeapi.ModeID
	acting              host.Unit
	listCursor, listTop int
	pending             modeapi.ModeID // destination chosen for this region
	sent                sendRequest    // destination chosen for another region
	// services keeps the services page's unit states current.
	services *source.ServiceReader
}

// sendRequest is a mode to switch another region to.
type sendRequest struct {
	region string
	mode   modeapi.ModeID
}

// listServices lists the loaded services for the services page. Tests replace
// it so no test reads the units of the machine it runs on.
var listServices source.ServiceLister = host.Services

func newInstance(env modeapi.Env) modeapi.ModeInstance {
	return &instance{
		PanelHints:  modeapi.NewPanelHints(env),
		RegionClock: modeapi.NewRegionClock(env),
		here:        env.Region,
		allowed:     env.Modes,
		peers:       env.Peers,
		armed:       -1,
		failed:      source.NoNote,
		services:    source.NewServiceReader(listServices),
	}
}

func (i *instance) ID() string { return string(display.Menu) }

// Activate starts listing the loaded services in the background, so the
// services page shows them the moment it comes up.
func (i *instance) Activate() { i.services.Start() }

// Deactivate stops the service lister.
func (i *instance) Deactivate() { i.services.Stop() }

func (i *instance) BuildView() style.ViewData {
	hints, ok := i.Hints()
	if !ok {
		hints = textlayout.DefaultTextHints(image.Rect(0, 0, 240, 240))
	}
	if i.armed >= 0 && i.Clock().Now().Sub(i.armedAt) > confirmWindow {
		i.disarm()
	}
	// The style decides the face, so it decides how many rows show. Clamp the
	// selection to that window, and rebuild when the clamp moved it, so the
	// style always sees the selection it is drawn with.
	services := i.services.Services()
	entriesFor := func(substyle string) []source.Entry { return i.entriesFor(substyle, services) }
	vd, entries := buildView(hints, entriesFor, i.cursor, i.topRow, i.note())
	cursor, topRow := modekit.ClampList(i.cursor, i.topRow, vd.Text.Visible, len(entries))
	if cursor != i.cursor || topRow != i.topRow {
		i.cursor, i.topRow = cursor, topRow
		vd, entries = buildView(hints, entriesFor, cursor, topRow, i.note())
	}
	i.shown = entries
	return vd
}

// entriesFor is the list a style of the given sub-style draws: the region
// choice while a mode's region is being chosen, a unit's actions while they
// show, otherwise the sub-style's own list.
func (i *instance) entriesFor(substyle string, services []host.UnitStatus) []source.Entry {
	switch {
	case i.choosing != "" && substyle == "":
		return source.TargetEntries(source.Targets(i.choosing, i.layout()), i.here)
	case i.acting != "" && substyle == source.ServicesSubstyle:
		return source.UnitActionEntries(i.acting, source.StateOf(i.acting, services))
	}
	return source.EntriesFor(substyle, i.allowed, services)
}

// layout is the layout's regions now, or none outside a layout.
func (i *instance) layout() []modeapi.RegionInfo {
	if i.peers == nil {
		return nil
	}
	return i.peers()
}

// note is the message an entry shows in place of its label: the armed
// entry's prompt, or the report of a failed one.
func (i *instance) note() source.Note {
	if i.armed >= 0 && i.armed < len(i.shown) {
		return source.Note{Row: i.armed, Text: i.shown[i.armed].Confirm}
	}
	return i.failed
}

// disarm cancels a pending confirmation and clears a failure report.
func (i *instance) disarm() {
	i.armed = -1
	i.failed = source.NoNote
}
