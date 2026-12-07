package attract_frontpanel

import (
	"testing"

	"github.com/databeast/cyberhud/display/modes/attractkit/kittest"
)

// TestPNGSnapshots renders one still per registered style into snapshots/.
func TestPNGSnapshots(t *testing.T) { kittest.PNGSnapshots(t, Mode) }

// TestGIFSnapshots records the scene's full run on the standard panels. It
// runs after the PNG test, which clears snapshots/.
func TestGIFSnapshots(t *testing.T) { kittest.GIFSnapshots(t, Mode) }
