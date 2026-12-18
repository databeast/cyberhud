package launch

import (
	"github.com/databeast/cyberhud/display/modes/launch/source"
	"github.com/databeast/cyberhud/display/style"
)

// Registry exposes the style registry to the snapshot tests.
func Registry() *style.Registry[source.Snapshot] { return launchRegistry }

// SetSnapshotForTest installs a fixed output state without starting a process.
func SetSnapshotForTest(s Snapshot, p Policy) { source.Seed(s, p) }

// ResetForTest stops any process and clears the mode's state.
func ResetForTest() { source.Reset() }

const testCommand = "/usr/local/bin/build-watch --target all"

// SeedTestState installs a build log that has hit an error: stdout progress,
// a warning on stderr, the failure, and the process's exit status.
func SeedTestState() {
	SetSnapshotForTest(Snapshot{
		Command: testCommand,
		Lines: []source.Line{
			{Text: "[1/6] compile core"},
			{Text: "[2/6] compile display"},
			{Text: "[3/6] compile drivers"},
			{Text: "warning: unused variable 'x'", Kind: source.KindErr},
			{Text: "[4/6] compile daemon"},
			{Text: "error: undefined: Foo", Kind: source.KindErr},
			{Text: "build failed", Kind: source.KindErr},
			{Text: "[exit 2]", Kind: source.KindStatus},
		},
		Sequence: 8,
	}, Policy{Command: testCommand})
}

// ResetTestState clears the mode's state.
func ResetTestState() { ResetForTest() }
