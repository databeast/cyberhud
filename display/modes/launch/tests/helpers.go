package tests

import (
	"github.com/databeast/cyberhud/display/modes/launch"
	"github.com/databeast/cyberhud/display/modes/launch/source"
)

var LaunchRegistryExported = launch.Registry()

const testCommand = "/usr/local/bin/build-watch --target all"

// SeedTestState installs a build log that has hit an error: stdout progress,
// a warning on stderr, the failure, and the process's exit status.
func SeedTestState() {
	launch.SetSnapshotForTest(launch.Snapshot{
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
	}, launch.Policy{Command: testCommand})
}

func ResetTestState() { launch.ResetForTest() }
