package zmq

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/databeast/cyberhud/display/modes/testsnapshot"
	"github.com/databeast/cyberhud/display/modes/zmq/content"
	"github.com/databeast/cyberhud/display/style"
)

var snapshotOutputDir = filepath.Join("snapshots")


// snapshotMinDimension is the floor applied to snapshot render dimensions.
//
// A style may declare a surface smaller than this (e.g. 128x32 or 64x128), but
// the production renderer reserves a title + hint bar (10px each on small
// panels) and the tier catalog needs enough width to fit a font. Rendering a
// genuinely tiny surface therefore leaves no room to draw a row, so — matching
// the serial mode's snapshot test — we clamp both dimensions to 128 for the
// snapshot only. The style's real requirements are unchanged; on hardware the
// renderer's chrome handling differs per panel.
const snapshotMinDimension = 128

func dimensionsFromRequirements(reqs style.SurfaceRequirements) (int, int) {
	width, height := reqs.MinWidth, reqs.MinHeight
	if width == 0 {
		width = reqs.PreferredWidth
	}
	if height == 0 {
		height = reqs.PreferredHeight
	}
	if width == 0 {
		width = 240
	}
	if height == 0 {
		height = 240
	}
	if width < snapshotMinDimension {
		width = snapshotMinDimension
	}
	if height < snapshotMinDimension {
		height = snapshotMinDimension
	}
	return width, height
}

func seedSnapshotMessages() {
	content.ClearMessagesForTest()
	for _, msg := range []string{
		`{"temp":42,"status":"ok"}`,
		"alerts: link up",
		"metrics: cpu=17 mem=42",
	} {
		content.PushMessageForTest(msg)
	}
}

// TestZMQPNGSnapshots enumerates all registered ZMQ styles and renders one
// deterministic PNG for each through the production snapshot pipeline.
func TestZMQPNGSnapshots(t *testing.T) {
	styles := zmqRegistry.Enumerate()
	if len(styles) == 0 {
		t.Fatal("zmq registry contains zero styles")
	}

	if err := os.RemoveAll(snapshotOutputDir); err != nil {
		t.Fatalf("failed to clean snapshot output directory: %v", err)
	}
	if err := os.MkdirAll(snapshotOutputDir, 0o755); err != nil {
		t.Fatalf("failed to create snapshot output directory: %v", err)
	}

	for _, s := range styles {
		s := s
		t.Run(s.Name(), func(t *testing.T) {
			reqs := s.Requirements()
			width, height := dimensionsFromRequirements(reqs)
			policy := content.DefaultPolicy()
			policy.Style = s.Name()
			policy.Font = "auto"
			policy.MaxLines = 24

			pngPath := testsnapshot.RenderSnapshot(t,
				testsnapshot.WithMode("zmq"),
				testsnapshot.WithDimensions(width, height),
				testsnapshot.WithDisplayCategory(testsnapshot.CategoryFor(reqs.Capability)),
				testsnapshot.WithOutputDir(snapshotOutputDir),
				testsnapshot.WithBasename(s.Name()),
				testsnapshot.WithReset(ResetTestState),
				testsnapshot.WithPreRender(func() {
					content.SetPolicy(policy)
					seedSnapshotMessages()
				}),
			)

			testsnapshot.VerifyAll(t, pngPath, width, height)
		})
	}
}

// storyMessages is the feed the GIF watches arrive, one message per reading:
// routine telemetry from a sensor bus, a pressure reading creeping up, an
// alert, and the all-clear.
var storyMessages = []string{
	`{"node":"pump-1","psi":31,"status":"ok"}`,
	"metrics: cpu=17 mem=42",
	`{"node":"pump-1","psi":34,"status":"ok"}`,
	"alerts: link up",
	`{"node":"pump-1","psi":41,"status":"ok"}`,
	`{"node":"pump-1","psi":52,"status":"high"}`,
	"metrics: cpu=22 mem=43",
	`{"node":"pump-1","psi":63,"status":"high"}`,
	"alerts: pump-1 overpressure",
	"ctrl: relief valve open",
	`{"node":"pump-1","psi":38,"status":"ok"}`,
	"alerts: pump-1 cleared",
}

// TestZMQGIFSnapshots records the feed on the square median panel as the
// story's messages arrive, one every framesPerMessage frames. The receiver
// is stopped; the test owns the buffer. Runs after the PNG test, which
// clears the snapshot directory.
func TestZMQGIFSnapshots(t *testing.T) {
	const framesPerMessage = 15 // two messages a second at 33 ms frames
	const name = "color-fast-240x240"
	policy := content.DefaultPolicy()
	policy.Style = name
	policy.Font = "auto"
	policy.MaxLines = 24
	t.Cleanup(ResetTestState)
	testsnapshot.RenderGIFSet(t, "zmq", snapshotOutputDir,
		testsnapshot.SelectGIFStyles(zmqRegistry.Enumerate(), name),
		testsnapshot.WithFrameCount(framesPerMessage*(len(storyMessages)+2)),
		testsnapshot.WithReset(ResetTestState),
		testsnapshot.WithPreRender(func() {
			content.Deactivate()
			content.SetPolicy(policy)
			content.ClearMessagesForTest()
			content.PushMessageForTest(storyMessages[0])
		}),
		testsnapshot.WithBeforeFrame(func(frame int) {
			if i := frame / framesPerMessage; frame > 0 && frame%framesPerMessage == 0 && i < len(storyMessages) {
				content.PushMessageForTest(storyMessages[i])
			}
		}),
	)
}
