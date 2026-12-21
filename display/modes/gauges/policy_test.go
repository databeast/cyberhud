package gauges_test

import (
	"strings"
	"testing"
	"time"

	"github.com/databeast/cyberhud/display/modes/gauges"
	"github.com/databeast/cyberhud/display/modes/gauges/source"
)

// A stored policy with values out of range is repaired: unknown names take
// their defaults, an empty range is widened and counts are clamped.
func TestNormalizePolicy(t *testing.T) {
	p := gauges.NormalizePolicy(source.Policy{
		Type:       "bogus",
		LabelTier:  "bogus",
		Accent:     "bogus",
		DefaultMin: 10,
		DefaultMax: 10,
		Columns:    -1,
		Rows:       -2,
		TileGapPx:  -3,
		PaddingPct: 40,
		StaleAfter: -time.Second,
	})

	want := source.DefaultPolicy()
	if p.Type != want.Type || p.LabelTier != want.LabelTier || p.Accent != want.Accent {
		t.Fatalf("unknown names did not take their defaults: %#v", p)
	}
	if p.DefaultMax <= p.DefaultMin {
		t.Fatalf("DefaultMax=%v must be greater than DefaultMin=%v", p.DefaultMax, p.DefaultMin)
	}
	if p.Columns != 0 || p.Rows != 0 || p.TileGapPx != 0 || p.PaddingPct != 25 || p.StaleAfter != 0 {
		t.Fatalf("unexpected clamping result: %#v", p)
	}
}

// Every registered style's name states the capability and size it needs; the
// registry panics at startup otherwise, so this holds by construction. The
// test pins the count so a dropped style is noticed.
func TestRegisteredStyles(t *testing.T) {
	if got := len(gauges.RegisteredStyleNames()); got != 111 {
		t.Fatalf("registered %d styles, want 111", got)
	}
}

// The console takes every gauge type and rejects anything else.
func TestTypeKeyValidation(t *testing.T) {
	t.Cleanup(gauges.ResetForTest)
	for _, ty := range source.Types {
		gauges.ResetForTest()
		if reply := gauges.HandleForTest("type=" + string(ty)); !strings.HasPrefix(reply, "OK") {
			t.Fatalf("type=%s: %s", ty, reply)
		}
		if got := gauges.PolicySnapshot().Type; got != ty {
			t.Fatalf("type=%s stored %q", ty, got)
		}
	}
	if reply := gauges.HandleForTest("type=bogus"); !strings.HasPrefix(reply, "ERR") {
		t.Fatalf("type=bogus accepted: %s", reply)
	}
}
