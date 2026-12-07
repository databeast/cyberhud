package systemd

import (
	"github.com/databeast/cyberhud/display/modes/systemd/source"
)

type Policy = source.Policy
type Snapshot = source.Snapshot

func DefaultPolicy() Policy          { return source.DefaultPolicy() }
func BuildItems() []string           { return source.BuildDefaultItems(source.PollSnapshot()) }
func Signature() string              { return source.Signature(GetPolicy()) }
func SanitizeTarget(v string) string { return source.SanitizeTarget(v) }

var SystemdRegistryExported = systemdRegistry

// RestorePolicyForTest applies a policy snapshot through the registered
// snapshotter, as the daemon does at startup.
func RestorePolicyForTest(data map[string]interface{}) error {
	return systemdSnapshotter{}.RestorePolicy(data)
}

func ResetStateForTest() { source.ResetStateForTest() }
func SetProbesForTest(desired func() string, loading func() string, reached func() bool, targets func() (int, int)) {
	source.SetProbesForTest(desired, loading, reached, targets)
}
