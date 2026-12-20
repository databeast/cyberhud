package qrcode

import (
	"fmt"
	"sync"
	"time"

	"github.com/databeast/cyberhud/display/action"
	"github.com/databeast/cyberhud/display/catalog"
	"github.com/databeast/cyberhud/display/modeapi"
	displaymodes "github.com/databeast/cyberhud/display/modes"
	"github.com/databeast/cyberhud/display/modes/qrcode/source"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
)

func init() {
	displaymodes.RegisterFactory("qrcode", newInstance)
}

// hostRefresh is how long a resolved frame is reused. Auto kinds read the
// device (address, WiFi network), and that read must not run on every frame.
const hostRefresh = 5 * time.Second

// instance implements modeapi.ModeInstance for the qrcode mode. It owns
// which code is on show: a function of the region clock and the dwell, nudged
// by hand with the navigation actions.
type instance struct {
	displaymodes.RegionClock
	displaymodes.PanelHints

	mu     sync.Mutex
	anchor time.Time // when code number base came up
	base   int       // index of the code on show at anchor
	cache  struct {
		ok   bool
		key  string
		at   time.Time
		snap source.Snapshot
	}
}

func newInstance(env modeapi.Env) modeapi.ModeInstance {
	return &instance{RegionClock: displaymodes.NewRegionClock(env), PanelHints: displaymodes.NewPanelHints(env)}
}

func (i *instance) ID() string  { return "qrcode" }
func (i *instance) Activate()   {} // qrcode has no background work
func (i *instance) Deactivate() {} // qrcode has no background work

// effectiveDwell is the dwell the panel can honour: a slow panel's refresh is
// too slow and wearing to change every few seconds.
func effectiveDwell(p source.Policy, hints textlayout.TextHints) time.Duration {
	d := p.Dwell
	if !hints.Capability.Fast() && d < source.SlowPanelDwell {
		d = source.SlowPanelDwell
	}
	return d
}

// rawIndexLocked is the unreduced index of the code on show at now.
func (i *instance) rawIndexLocked(now time.Time, dwell time.Duration) int {
	if i.anchor.IsZero() {
		i.anchor = now
	}
	elapsed := now.Sub(i.anchor)
	if elapsed < 0 {
		elapsed = 0
	}
	return i.base + int(elapsed/dwell)
}

// frame resolves the code on show at now. The result is reused until the code,
// the policy or hostRefresh changes it.
func (i *instance) frame(hints textlayout.TextHints, now time.Time) source.Snapshot {
	p := GetPolicy()
	dwell := effectiveDwell(p, hints)

	i.mu.Lock()
	defer i.mu.Unlock()
	idx := 0
	if n := len(p.Codes); n > 0 {
		idx = ((i.rawIndexLocked(now, dwell) % n) + n) % n
	}
	key := fmt.Sprintf("%d|%s", idx, policy.Fingerprint(p))
	if age := now.Sub(i.cache.at); i.cache.ok && i.cache.key == key && age >= 0 && age < hostRefresh {
		return i.cache.snap
	}
	snap := source.Resolve(p, idx)
	i.cache.ok, i.cache.key, i.cache.at, i.cache.snap = true, key, now, snap
	return snap
}

// step moves delta codes along and restarts the dwell, so the code just
// chosen gets its full time on screen.
func (i *instance) step(delta int) {
	hints, ok := i.Hints()
	if !ok {
		return
	}
	now := i.Clock().Now()
	dwell := effectiveDwell(GetPolicy(), hints)
	i.mu.Lock()
	defer i.mu.Unlock()
	i.base = i.rawIndexLocked(now, dwell) + delta
	i.anchor = now
}

func (i *instance) BuildView() style.ViewData {
	hints, ok := i.Hints()
	if !ok {
		return style.PlainText("error")
	}
	res := style.ResolveStyle(qrRegistry, hints, "qrcode", "")
	return res.Finish(res.Style.Build(i.frame(hints, i.Clock().Now()), res.Context(hints)))
}

// The qrcode mode's actions: step through the codes.
const (
	actNextCode action.ID = "next_code"
	actPrevCode action.ID = "prev_code"
)

// actions are the qrcode mode's advertised actions, in priority order.
var actions = []action.Def{
	{ID: actNextCode, Label: "Next code"},
	{ID: actPrevCode, Label: "Previous code"},
}

// Invoke implements modeapi.Actor.
func (i *instance) Invoke(id action.ID) {
	switch id {
	case actNextCode:
		i.step(1)
	case actPrevCode:
		i.step(-1)
	}
}

// tickRate is the mode's render cadence. The code changes only on a dwell
// boundary, so a slow tick is enough; frames where nothing changed are skipped
// by the cache key.
type tickRate struct{}

func (tickRate) PreferredTickInterval() time.Duration { return 500 * time.Millisecond }

func init() {
	modeapi.RegisterTickRate("qrcode", tickRate{})
}

func init() {
	catalog.Register(catalog.Definition{
		ID:       "qrcode",
		Title:    "QR Code",
		Category: "Data",
		Summary:  "Labelled QR codes for WiFi, links, contacts and this device, cycled in turn.",
		Order:    50,
		// qrcode has one look, so there is no sub-style to choose; the style
		// for each region is picked from its size.
		Options: policy.Options(),
		Actions: actions,
	})
	policy.Register("Query or set QR code options, and add or remove codes.")
}
