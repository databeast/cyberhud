package mqtt

import (
	"testing"

	"github.com/databeast/cyberhud/displaymodes/mqtt/content"
	"github.com/databeast/cyberhud/internal/snapshot"
)

// snapshotMinDimension is the floor applied to snapshot render dimensions.
//
// A style may declare a surface smaller than this (e.g. 128x32 or 64x128), but
// the production renderer reserves a title + hint bar (10px each on small
// panels) and the tier catalog needs enough width to fit a font. Rendering a
// genuinely tiny surface therefore leaves no room to draw a row, so both
// dimensions are clamped to 128 for the snapshot only. The style's real
// requirements are unchanged; on hardware the renderer's chrome handling
// differs per panel.
const snapshotMinDimension = 128

// snapshotStyles is every style at its own size, clamped to the floor.
func snapshotStyles() []snapshot.StyleInfo {
	styles := snapshot.FromRegistry(mqttRegistry)
	for i := range styles {
		styles[i].Width = max(styles[i].Width, snapshotMinDimension)
		styles[i].Height = max(styles[i].Height, snapshotMinDimension)
	}
	return styles
}

// resetState returns the mode to a clean policy and an empty buffer.
func resetState() {
	content.ClearMessages()
	SetPolicy(content.DefaultPolicy())
}

func seedSnapshotMessages() {
	content.ClearMessages()
	for _, msg := range []string{
		`{"temp":42,"status":"ok"}`,
		"link up",
		"cpu=17 mem=42",
	} {
		content.PushMessage(msg)
	}
}

// snapshotPolicy is the policy every mqtt snapshot renders in. It has no
// broker, so the mode makes no connection.
func snapshotPolicy() content.Policy {
	p := content.DefaultPolicy()
	p.MaxLines = 24
	return p
}

// framesPerMessage paces the GIF: two messages a second at 33 ms frames.
const framesPerMessage = 15

// snapshotMode is mqtt's snapshots: every style over three seeded messages,
// and the square median panel as a GIF of the story's messages arriving one
// every framesPerMessage frames. The GIF stops the receiver and owns the
// buffer.
func snapshotMode() snapshot.Mode {
	return snapshot.Mode{
		ID:     "mqtt",
		Styles: snapshotStyles(),
		Reset:  resetState,
		Prepare: func(snapshot.StyleInfo) func() {
			return func() {
				content.SetPolicy(snapshotPolicy())
				seedSnapshotMessages()
			}
		},
		GIFs: []snapshot.GIFSpec{{Style: "color-fast-240x240", Options: []snapshot.SnapshotOption{
			snapshot.WithFrameCount(framesPerMessage * (len(storyMessages) + 2)),
			snapshot.WithPreRender(func() {
				content.Deactivate()
				content.SetPolicy(snapshotPolicy())
				content.ClearMessages()
				content.PushMessage(storyMessages[0])
			}),
			snapshot.WithBeforeFrame(func(frame int) {
				if i := frame / framesPerMessage; frame > 0 && frame%framesPerMessage == 0 && i < len(storyMessages) {
					content.PushMessage(storyMessages[i])
				}
			}),
		}}},
	}
}

func TestSnapshotsPNG(t *testing.T) { snapshot.Run(t, snapshotMode()) }

func TestSnapshotsGIF(t *testing.T) { snapshot.RunGIFs(t, snapshotMode()) }

// storyMessages is the feed the GIF watches arrive, one message per reading:
// routine telemetry from a pump, a pressure reading creeping up, an alert, and
// the all-clear.
var storyMessages = []string{
	`{"node":"pump-1","psi":31,"status":"ok"}`,
	"cpu=17 mem=42",
	`{"node":"pump-1","psi":34,"status":"ok"}`,
	"link up",
	`{"node":"pump-1","psi":41,"status":"ok"}`,
	`{"node":"pump-1","psi":52,"status":"high"}`,
	"cpu=22 mem=43",
	`{"node":"pump-1","psi":63,"status":"high"}`,
	"pump-1 overpressure",
	"relief valve open",
	`{"node":"pump-1","psi":38,"status":"ok"}`,
	"pump-1 cleared",
}
