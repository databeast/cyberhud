package launch

import (
	"github.com/databeast/cyberhud/display/modes/launch/source"
	"github.com/databeast/cyberhud/display/style"
)

// Registry exposes the style registry to the snapshot tests.
func Registry() *style.Registry[source.Snapshot] { return launchRegistry }

// SetSnapshotForTest makes BuildView render a fixed output state without
// starting a process. The policy only supplies the command shown.
func SetSnapshotForTest(s Snapshot, p Policy) {
	fixed := Snapshot{
		Sequence: s.Sequence,
		Command:  p.Command,
		Running:  s.Running,
		Lines:    append([]source.Line(nil), s.Lines...),
	}
	snapshotNow = func() Snapshot { return fixed }
}

// ResetForTest restores BuildView's live process state.
func ResetForTest() { snapshotNow = source.SnapshotNow }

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
