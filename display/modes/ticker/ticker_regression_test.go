package ticker_test

import (
	"testing"
	"time"

	"github.com/databeast/cyberhud/display/modes/ticker"
	"github.com/databeast/cyberhud/display/modes/ticker/source"
	"github.com/databeast/cyberhud/display/surface/textlayout"
	"github.com/databeast/cyberhud/hardware/panelcap"
)

func TestBuildViewDoesNotPanicWithoutCatalog(t *testing.T) {
	source.SetFeed([]source.LineDirective{{Text: "zero catalog fallback"}})
	t.Cleanup(func() {
		source.SetFeed(nil)
		ticker.SetPolicy(ticker.DefaultPolicy())
	})

	ticker.SetPolicy(ticker.DefaultPolicy())

	hints := textlayout.TextHints{
		PixelWidth:      240,
		PixelHeight:     64,
		DefaultLineMode: textlayout.LineModeTruncate,
		Capability:      panelcap.MonoSlow,
	}

	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("BuildView panicked without catalog: %v", r)
		}
	}()

	v := ticker.BuildView(hints, time.Time{})
	if len(v.Text.Rows) != 1 {
		t.Fatalf("BuildView row count=%d, want 1", len(v.Text.Rows))
	}
}
