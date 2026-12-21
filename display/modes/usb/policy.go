package usb

import (
	"time"

	"github.com/databeast/cyberhud/display/catalog"
	"github.com/databeast/cyberhud/display/catalog/policykit"
	"github.com/databeast/cyberhud/display/modes/usb/source"
)

type Policy = source.Policy
type Snapshot = source.Snapshot

func DefaultPolicy() Policy { return source.DefaultPolicy() }

// minPoll is the shortest fallback polling interval.
const minPoll = 100 * time.Millisecond

// policy is the mode's live policy. The substyle key's values come from the
// registry, which the source package cannot see, so the keys live here. Any
// change rescans at once, so a new interval or filter shows immediately.
var policy = policykit.New(policykit.Spec[Policy]{
	Verb:    "usb",
	Default: source.DefaultPolicy,
	Keys: []policykit.Key[Policy]{
		policykit.Field("poll_ms", policykit.DurationMSAtLeast(minPoll), func(p *Policy) *time.Duration { return &p.Poll },
			"Milliseconds between fallback polling scans.", policykit.UsageHint("n")),
		policykit.Field("hold_unplugged_ms", policykit.DurationMSAtLeast(0), func(p *Policy) *time.Duration { return &p.HoldUnplugged },
			"How long to keep a disconnected device visible (0 keeps indefinitely).", policykit.UsageHint("n")),
		policykit.Field("hide_root_hubs", policykit.Bool(), func(p *Policy) *bool { return &p.HideRootHubs },
			"Hide USB root hubs from bench identification results."),
		policykit.Field("substyle", policykit.Substyle(usbRegistry.Substyles(), usbRegistry.NormalizeSubstyle),
			func(p *Policy) *string { return &p.Substyle }, "Presentation; empty picks one for each region."),
	},
	OnChange: func(_, _ Policy) { forceRescan() },
})

func init() {
	policy.Register("Inspect and configure USB bench detection policy.")
}

// SetPolicy updates the USB mode policy and rescans.
func SetPolicy(p source.Policy) { policy.Set(p) }

// PolicySnapshot returns the current USB mode policy.
func PolicySnapshot() source.Policy { return policy.Get() }

func applyHoldPolicy(snapshot *Snapshot, now time.Time, policy Policy) bool {
	if snapshot == nil || !snapshot.HasLast || snapshot.Connected || policy.HoldUnplugged <= 0 {
		return false
	}
	if now.Sub(snapshot.LastConnectedAt) < policy.HoldUnplugged {
		return false
	}
	snapshot.HasLast = false
	snapshot.Connected = false
	snapshot.Device = source.DeviceInfo{}
	snapshot.LastConnectedAt = time.Time{}
	return true
}

func init() {
	catalog.Register(catalog.Definition{
		ID:       "usb",
		Title:    "USB Bench",
		Category: "System",
		Scope:    "any",
		Summary:  "Highlights the most recently connected USB device for bench identification.",
		Order:    35,
		Options:  policy.Options(),
		Actions:  actions,
	})
}
