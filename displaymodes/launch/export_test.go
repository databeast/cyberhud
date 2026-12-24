package launch

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/launch/source"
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

const testCommand = "/usr/bin/python3 /home/pi/bin/backup_photos.py --dest nas"

// testRunLog is a user's photo backup script: stdout progress, one warning on
// stderr, a summary, and the process's clean exit status.
var testRunLog = []source.Line{
	{Text: "scanning /home/pi/photos"},
	{Text: "found 1284 files, 212 new"},
	{Text: "uploading 001/212 IMG_4410.jpg"},
	{Text: "uploading 002/212 IMG_4411.jpg"},
	{Text: "warning: IMG_4412.jpg unreadable, skipped", Kind: source.KindErr},
	{Text: "uploading 003/212 IMG_4413.jpg"},
	{Text: "uploading 004/212 IMG_4414.jpg"},
	{Text: "done: 211 uploaded, 1 skipped"},
	{Text: "[exit 0]", Kind: source.KindStatus},
}

// RunLogLenForTest is how many lines the whole test run log has.
func RunLogLenForTest() int { return len(testRunLog) }

// SeedTestState installs the whole run log, at its end.
func SeedTestState() { SeedRunLogForTest(len(testRunLog)) }

// SeedRunLogForTest installs the first n lines of the run log, the process
// still running until the log has ended.
func SeedRunLogForTest(n int) {
	n = max(0, min(n, len(testRunLog)))
	SetSnapshotForTest(Snapshot{
		Command:  testCommand,
		Lines:    testRunLog[:n],
		Running:  n < len(testRunLog),
		Sequence: uint64(n),
	}, Policy{Command: testCommand})
}

// ResetTestState clears the mode's state.
func ResetTestState() { ResetForTest() }
