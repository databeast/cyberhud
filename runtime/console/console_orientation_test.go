package console_test

import (
	"strings"
	"testing"
	"time"

	"github.com/databeast/cyberhud/hardware/driver"
)

func TestConsoleOrientationValues(t *testing.T) {
	sockPath := newGoldenServer(t)
	time.Sleep(20 * time.Millisecond)

	usage := roundtripRaw(t, sockPath, "display orientation main.0")
	for _, v := range driver.ValidOrientations() {
		if !strings.Contains(usage, v) {
			t.Errorf("orientation usage %q does not name %q", usage, v)
		}
	}
	if want := "orientations=" + strings.Join(driver.ValidOrientations(), ","); !strings.Contains(roundtripRaw(t, sockPath, "display screens"), want) {
		t.Errorf("display screens does not advertise %q", want)
	}
}
