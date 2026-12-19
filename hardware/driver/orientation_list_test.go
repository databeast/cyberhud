package driver

import (
	"strings"
	"testing"
)

func TestParseOrientationErrorNamesEveryValidValue(t *testing.T) {
	_, err := ParseOrientation("sideways")
	if err == nil {
		t.Fatal("expected an error")
	}
	for _, v := range ValidOrientations() {
		if !strings.Contains(err.Error(), v) {
			t.Errorf("error %q does not name %q", err, v)
		}
	}
}
