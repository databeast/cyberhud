package region

import (
	"image"
	"strings"
	"testing"
)

// A screen with no capability would make the manager's regions resolve their
// capability from nothing, so the manager refuses it as the virtual display does.
func TestNewRegionManagerWithScreensRejectsUndeclaredCapability(t *testing.T) {
	good := declared(ScreenPosition{Index: 0, Name: "main", Bounds: image.Rect(0, 0, 100, 100)})
	bare := ScreenPosition{Index: 1, Name: "aux", Bounds: image.Rect(100, 0, 200, 100)}
	vd, err := NewVirtualDisplay(image.Rect(0, 0, 200, 100))
	if err != nil {
		t.Fatal(err)
	}

	rm, err := NewRegionManagerWithScreens(vd, []ScreenPosition{good, bare})
	if err == nil {
		t.Fatal("expected an error for a screen with no capability")
	}
	if rm != nil {
		t.Error("expected a nil manager alongside the error")
	}
	if !strings.Contains(err.Error(), `"aux"`) {
		t.Errorf("error %q does not name the offending screen", err)
	}

	if _, err := NewRegionManagerWithScreens(vd, []ScreenPosition{good}); err != nil {
		t.Fatalf("declared screen rejected: %v", err)
	}
}
