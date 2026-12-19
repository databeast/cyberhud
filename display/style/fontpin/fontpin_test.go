package fontpin_test

import (
	"reflect"
	"testing"

	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/style/fontpin"
	fonts "github.com/databeast/cyberhud/display/surface/fonts"
	"github.com/databeast/cyberhud/display/surface/textlayout"
)

const spleenID = fonts.ID("spleen-5x8")

type onlyStyle struct{}

func (onlyStyle) ID() style.ID                                { return style.ID{Named: "only"} }
func (onlyStyle) Requirements() style.SurfaceRequirements     { return style.SurfaceRequirements{} }
func (onlyStyle) Supports(textlayout.TextHints) style.Fitness { return style.Full }
func (onlyStyle) Build(any, style.StyleContext) style.ViewData {
	return style.PlainText("x")
}

func newRegistry() *style.Registry[any] {
	return style.NewRegistry[any](onlyStyle{})
}

func bareCtx() style.StyleContext {
	return style.NewStyleContext(textlayout.TextHints{}, style.NoDecor())
}

func mustPanic(t *testing.T, name string, f func()) {
	t.Helper()
	defer func() {
		if recover() == nil {
			t.Errorf("%s did not panic", name)
		}
	}()
	f()
}

func TestPinReturnsFaceAndMetricsCarryingTheReason(t *testing.T) {
	p := fontpin.Pin(bareCtx(), spleenID, "because")
	if p.Face == nil || p.Face.ID() != string(spleenID) {
		t.Fatalf("Face = %v", p.Face)
	}
	if p.Metrics.PinReason() != "because" || p.Metrics.FontID() != spleenID {
		t.Errorf("Metrics = %+v", p.Metrics)
	}
	if p.Metrics.RowHeight() != p.Face.Metrics().RowHeight {
		t.Errorf("row height %d, want %d", p.Metrics.RowHeight(), p.Face.Metrics().RowHeight)
	}
}

func TestPinPanicsOnEmptyReasonOrUnknownID(t *testing.T) {
	mustPanic(t, "empty reason", func() { fontpin.Pin(bareCtx(), spleenID, "") })
	mustPanic(t, "unknown id", func() { fontpin.Pin(bareCtx(), "no-such-font", "r") })
	mustPanic(t, "Families empty reason", func() { fontpin.Families(bareCtx(), "", "spleen") })
}

func TestFamiliesAreTallestFirstAndFromTheNamedFamilies(t *testing.T) {
	faces := fontpin.Families(bareCtx(), "r", "spleen")
	if len(faces) == 0 {
		t.Fatal("no spleen faces")
	}
	for i, f := range faces {
		if len(f.ID()) < 6 || f.ID()[:6] != "spleen" {
			t.Errorf("%s is not a spleen face", f.ID())
		}
		if i > 0 && f.Metrics().GlyphHeight > faces[i-1].Metrics().GlyphHeight {
			t.Errorf("%s is taller than the face before it", f.ID())
		}
	}
	if got := fontpin.Families(bareCtx(), "r", "no-such-family"); len(got) != 0 {
		t.Errorf("unknown family returned %d faces", len(got))
	}
}

func TestPinAndFamiliesAreNoOpsOnBareContext(t *testing.T) {
	ctx := bareCtx()
	fontpin.Pin(ctx, spleenID, "icon")
	fontpin.Families(ctx, "text", "spleen")
	ctx.NotePin("direct") // must not panic without a collector

	// A resolution made afterwards reports nothing: nothing leaked globally.
	hints := textlayout.TextHints{Capability: style.MonoSlow}
	res := style.ResolveStyle(newRegistry(), hints, "clock", "")
	if got := res.Finish(style.ViewData{}).StyleReport.Pins; len(got) != 0 {
		t.Errorf("Pins = %q, want none", got)
	}
}

func TestPinsReachTheStyleReportOnce(t *testing.T) {
	hints := textlayout.TextHints{Capability: style.MonoSlow}
	res := style.ResolveStyle(newRegistry(), hints, "clock", "")
	ctx := res.Context(hints)

	fontpin.Pin(ctx, spleenID, "icon")
	fontpin.Families(ctx, "text", "spleen")
	fontpin.Families(ctx, "text", "spleen")

	got := res.Finish(style.ViewData{}).StyleReport.Pins
	if want := []string{"icon", "text"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Pins = %q, want %q", got, want)
	}
}
