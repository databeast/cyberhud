package qrcode

import (
	"github.com/databeast/cyberhud/display/modes/qrcode/source"
)

type Policy = source.Policy
type Snapshot = source.Snapshot

func DefaultPolicy() Policy { return source.DefaultPolicy() }

// QRRegistryExported exposes the style registry to the snapshot tests.
var QRRegistryExported = qrRegistry

// RestorePolicyForTest applies a policy snapshot through the registered
// snapshotter, as the daemon does at startup.
func RestorePolicyForTest(data map[string]interface{}) error {
	return policy.Snapshotter().RestorePolicy(data)
}
