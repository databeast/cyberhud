package tests_test

import (
	"testing"

	"github.com/databeast/cyberhud/display/modes/dashboard/source"
	"pgregory.net/rapid"
)

// The WiFi SSID the dashboard shows is at most 32 characters. The version's
// limits are tested in internal/version.

func TestProperty_FieldLengthConstraints(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// On non-Linux (Windows), getWifiSSID always returns "(no wifi)"
		// which trivially satisfies ≤ 32. Verify the invariant holds.
		ssid := source.GetWifiSSID()
		if len(ssid) > 32 {
			t.Fatalf("WifiSSID length %d exceeds 32: %q", len(ssid), ssid)
		}
	})
}
