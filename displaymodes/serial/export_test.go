package serial

import (
	"time"

	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/ansitext"
	"github.com/databeast/cyberhud/displaymodes/serial/source"
)

func Registry() *style.Registry[source.View] { return serialRegistry }

// SetSnapshotForTest sets the policy, then makes BuildView render the given
// monitor state without opening a port.
func SetSnapshotForTest(s Snapshot, p Policy) {
	policy.Set(p)
	snap := s
	snap.Lines = append([]string(nil), s.Lines...)
	snap.AutoSelect = policy.Get().AutoSelect
	snap.LineColors = nil
	if len(snap.Lines) > 0 {
		snap.LineColors = make([][]ansitext.Segment, len(snap.Lines))
		for i, line := range snap.Lines {
			_, snap.LineColors[i] = ansitext.ParseLine(line)
		}
	}
	snap.Throughput = [32]int{}
	snap.UpdatedAt = time.Now()
	snapshotNow = func() Snapshot { return snap }
}

func ResetForTest() {
	policy.Set(DefaultPolicy())
	snapshotNow = source.SnapshotNow
}

// testPolicy is the policy the snapshots show the console in.
func testPolicy() Policy {
	return Policy{
		Port:       "/dev/ttyUSB0",
		Baud:       115200,
		MaxLines:   24,
		AutoSelect: true,
		Scan:       500 * time.Millisecond,
	}
}

// SeedTestState shows a connected console with a few lines of telemetry.
func SeedTestState(styleName string) {
	SetSnapshotForTest(Snapshot{
		Connected: true,
		Port:      "/dev/ttyUSB0",
		Baud:      115200,
		Lines: []string{
			"[14:30:05] sensor: temp=23.4C humidity=61%",
			"[14:30:06] motor: rpm=1200 torque=0.8Nm",
			"\033[32m[OK]\033[0m system boot complete",
			"[14:30:07] adc: ch0=2.41V ch1=1.12V",
			"[14:30:08] i2c: scan found 4 devices",
			"[14:30:09] heartbeat OK uptime=14d7h",
		},
		Sequence: 42,
	}, testPolicy())
}

func ResetTestState() { ResetForTest() }

// StoryLines is the console the GIF watches arrive, one line per reading: a
// device reporting normally until its motor stalls, a warning, the fault, and
// the controller recovering.
var StoryLines = []string{
	"[14:30:05] sensor: temp=23.4C humidity=61%",
	"[14:30:06] motor: rpm=1200 torque=0.8Nm",
	"[14:30:07] adc: ch0=2.41V ch1=1.12V",
	"[14:30:08] motor: rpm=1180 torque=1.4Nm",
	"[14:30:09] motor: rpm=940 torque=2.6Nm",
	"\033[33m[WARN]\033[0m motor: torque high",
	"[14:30:10] motor: rpm=310 torque=3.9Nm",
	"\033[31m[ERR]\033[0m motor: stall detected",
	"[14:30:11] ctrl: motor power cut",
	"[14:30:13] ctrl: restart attempt 1",
	"[14:30:14] motor: rpm=1150 torque=0.9Nm",
	"\033[32m[OK]\033[0m motor: recovered",
}

// SeedStoryState shows the console after the first n story lines have
// arrived, on the named style.
func SeedStoryState(styleName string, n int) {
	n = min(max(n, 1), len(StoryLines))
	SetSnapshotForTest(Snapshot{
		Connected: true,
		Port:      "/dev/ttyUSB0",
		Baud:      115200,
		Lines:     append([]string(nil), StoryLines[:n]...),
		Sequence:  uint64(n),
	}, testPolicy())
}
