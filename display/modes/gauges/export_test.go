package gauges

import (
	"fmt"
	"time"

	"github.com/databeast/cyberhud/display/modes/gauges/source"
	"github.com/databeast/cyberhud/runtime/host"
)

func NormalizePolicy(p source.Policy) source.Policy { return policy.Normalize(p) }
func RegisteredStyleNames() []string                { return gaugesRegistry.RegisteredNames() }

// ResetForTest empties the gauges, restores the default policy and the real
// clock.
func ResetForTest() {
	store.Clear()
	SetPolicy(source.DefaultPolicy())
	now = host.Now
}

// SetNowForTest makes t the time the mode stamps pushes and judges staleness
// by, until ResetForTest.
func SetNowForTest(t time.Time) { now = func() time.Time { return t } }

// SetForTest is "gauges set payload" at the scripted time; it panics on a bad
// payload, which a test script has no way to recover from.
func SetForTest(payload string) {
	if reply := handleSet([]string{payload}); reply[:2] != "OK" {
		panic(fmt.Sprintf("gauges: test payload rejected: %s", reply))
	}
}

// UpdateForTest is "gauges update payload" at the scripted time.
func UpdateForTest(payload string) {
	if reply := handleUpdate([]string{payload}); reply[:2] != "OK" {
		panic(fmt.Sprintf("gauges: test payload rejected: %s", reply))
	}
}

// HandleForTest is a console command to the gauges verb, as its words.
func HandleForTest(args ...string) string { return policy.Handle(args) }

// ViewForTest is the view of the pushed gauges as they stand at the scripted
// time.
func ViewForTest() source.View { return source.Resolve(store.Snapshot(), PolicySnapshot(), now()) }

// GaugesForTest is the pushed gauges.
func GaugesForTest() source.Set { return store.Snapshot() }
