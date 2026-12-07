package tests

import "github.com/databeast/cyberhud/display/modes/serial"

var SerialRegistryExported = serial.Registry()

func SeedTestState(styleName string) {
	p := serial.Policy{
		Port:       "/dev/ttyUSB0",
		Baud:       115200,
		MaxLines:   24,
		AutoSelect: true,
		ScanMS:     500,
		Style:      styleName,
		Font:       "auto",
	}
	serial.SetSnapshotForTest(serial.Snapshot{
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
	}, p)
}

func ResetTestState() { serial.ResetForTest() }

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
	serial.SetSnapshotForTest(serial.Snapshot{
		Connected: true,
		Port:      "/dev/ttyUSB0",
		Baud:      115200,
		Lines:     append([]string(nil), StoryLines[:n]...),
		Sequence:  uint64(n),
	}, storyPolicy(styleName))
}

func storyPolicy(styleName string) serial.Policy {
	return serial.Policy{
		Port:       "/dev/ttyUSB0",
		Baud:       115200,
		MaxLines:   24,
		AutoSelect: true,
		ScanMS:     500,
		Style:      styleName,
		Font:       "auto",
	}
}
