package bluetooth_test

import (
	"testing"

	"github.com/databeast/cyberhud/display/action"
	"github.com/databeast/cyberhud/displaymodes/bluetooth"
	"github.com/databeast/cyberhud/internal/snapshot"
)

// framesPerPress paces the GIF: two presses a second at 33 ms frames.
const framesPerPress = 15

// browseGIF records someone moving the selection down the device list and
// back up, one press each framesPerPress frames, on the named style.
func browseGIF(name string) snapshot.GIFSpec {
	presses := []action.ID{"next_row", "next_row", "next_row", "prev_row", "prev_row", "prev_row"}
	return snapshot.GIFSpec{Style: name, Options: []snapshot.SnapshotOption{
		snapshot.WithFrameCount(framesPerPress * (len(presses) + 2)),
		snapshot.WithActions(func(frame int) []action.ID {
			if i := frame/framesPerPress - 1; frame%framesPerPress == 0 && i >= 0 && i < len(presses) {
				return []action.ID{presses[i]}
			}
			return nil
		}),
	}}
}

// snapshotMode is the bluetooth mode's snapshots: every style on its own
// panel, and browsing on the square median panel as a GIF.
func snapshotMode() snapshot.Mode {
	return snapshot.Mode{
		ID:     "bluetooth",
		Styles: snapshot.FromStyles(bluetooth.RegistryEnumerate()),
		GIFs:   []snapshot.GIFSpec{browseGIF("color-fast-240x240")},
	}
}

func TestSnapshotsPNG(t *testing.T) { snapshot.Run(t, snapshotMode()) }
func TestSnapshotsGIF(t *testing.T) { snapshot.RunGIFs(t, snapshotMode()) }
