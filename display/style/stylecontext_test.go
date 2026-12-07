package style_test

import (
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
	"github.com/databeast/cyberhud/display/surface/tiercatalog"
	"pgregory.net/rapid"
)

func TestNewStyleContextExposesTheHintsItWasBuiltFrom(t *testing.T) {
	hints := textlayout.TextHints{
		PixelWidth: 240, PixelHeight: 120,
		Capability:               int(style.GrayscaleFast),
		SupportsVerticalScroll:   true,
		SupportsHorizontalScroll: false,
	}
	ctx := style.NewStyleContext(hints)

	if ctx.Cap() != style.GrayscaleFast {
		t.Errorf("Cap = %v", ctx.Cap())
	}
	if !ctx.VerticalScroll() || ctx.HorizontalScroll() {
		t.Errorf("scroll flags = %v/%v, want true/false", ctx.VerticalScroll(), ctx.HorizontalScroll())
	}
	if !reflect.DeepEqual(ctx.Hints(), hints) {
		t.Errorf("Hints() = %+v, want %+v", ctx.Hints(), hints)
	}

	flipped := style.NewStyleContext(textlayout.TextHints{SupportsHorizontalScroll: true})
	if flipped.VerticalScroll() || !flipped.HorizontalScroll() {
		t.Errorf("scroll flags are not independent: %v/%v", flipped.VerticalScroll(), flipped.HorizontalScroll())
	}
}

func TestFrameTimeIsCarriedByACopy(t *testing.T) {
	ctx := style.NewStyleContext(textlayout.TextHints{})
	if !ctx.FrameTime().IsZero() {
		t.Fatalf("FrameTime without a clock = %v, want the zero time", ctx.FrameTime())
	}

	at := time.Date(2025, 3, 4, 5, 6, 7, 0, time.UTC)
	timed := ctx.WithFrameTime(at)
	if !timed.FrameTime().Equal(at) {
		t.Errorf("FrameTime = %v, want %v", timed.FrameTime(), at)
	}
	if !ctx.FrameTime().IsZero() {
		t.Error("WithFrameTime changed the context it was called on")
	}
	if later := timed.WithFrameTime(at.Add(time.Second)); !timed.FrameTime().Equal(at) || !later.FrameTime().Equal(at.Add(time.Second)) {
		t.Error("successive WithFrameTime calls interfere")
	}
}

func TestLayoutHonoursThePaddingItIsGiven(t *testing.T) {
	ctx := fitCtx(t, 200, 100)
	flush, padded := ctx.Layout(0), ctx.Layout(10)

	if flush.AvailableContentWidth() != 200 || flush.AvailableContentHeight() != 100 {
		t.Errorf("zero padding content area is %dx%d, want the whole 200x100 region",
			flush.AvailableContentWidth(), flush.AvailableContentHeight())
	}
	if padded.AvailableContentWidth() >= flush.AvailableContentWidth() || padded.AvailableContentHeight() >= flush.AvailableContentHeight() {
		t.Errorf("10%% padding left a %dx%d content area, want it smaller than %dx%d",
			padded.AvailableContentWidth(), padded.AvailableContentHeight(),
			flush.AvailableContentWidth(), flush.AvailableContentHeight())
	}
}

func TestEntryAndMetricsAgreeAndAreAlwaysUsable(t *testing.T) {
	built := fitCtx(t, 480, 320)
	zero := style.NewStyleContext(textlayout.TextHints{}) // no catalog was ever built

	for name, ctx := range map[string]style.StyleContext{"built": built, "zero catalog": zero} {
		for _, tier := range []tiercatalog.Tier{
			tiercatalog.TierSmall, tiercatalog.TierNormal, tiercatalog.TierLarge, tiercatalog.TierHuge,
			tiercatalog.TierColossal, tiercatalog.TierFull, tiercatalog.TierFullsize, tiercatalog.Tier("bogus"),
		} {
			e := ctx.Entry(tier)
			if e.GlyphAdvance <= 0 || e.RowHeight <= 0 {
				t.Errorf("%s/%s: unusable entry %+v", name, tier, e)
			}
			m := ctx.Metrics(tier)
			if !m.Usable() || m.Advance() != e.GlyphAdvance || m.RowHeight() != e.RowHeight || m.GlyphWidth() != e.GlyphWidth || m.FontID() != e.FontID {
				t.Errorf("%s/%s: Metrics %+v do not match Entry %+v", name, tier, m, e)
			}
		}
		if got, want := ctx.DefaultMetrics(), ctx.Metrics(tiercatalog.TierNormal); got != want {
			t.Errorf("%s: DefaultMetrics = %+v, want the normal tier's %+v", name, got, want)
		}
	}
}

func TestFontCatalogIsTheOneTheContextWasBuiltWith(t *testing.T) {
	ctx := fitCtx(t, 300, 200)
	if ctx.FontCatalog().PixelWidth() != 300 || ctx.FontCatalog().PixelHeight() != 200 {
		t.Errorf("catalog is %dx%d", ctx.FontCatalog().PixelWidth(), ctx.FontCatalog().PixelHeight())
	}
	if style.NewStyleContext(textlayout.TextHints{}).FontCatalog().PixelWidth() != 0 {
		t.Error("a context with no catalog reports one")
	}
}

func TestFaceIsNilWithoutACatalogAndResolvesWithOne(t *testing.T) {
	if f := style.NewStyleContext(textlayout.TextHints{}).Face("spleen", tiercatalog.TierNormal); f != nil {
		t.Fatalf("degraded context returned face %v", f.ID())
	}

	ctx := fitCtx(t, 480, 320)
	family := ctx.Entry(tiercatalog.TierNormal).FontID
	if i := strings.Index(family, "-"); i > 0 {
		family = family[:i]
	}
	f := ctx.Face(family, tiercatalog.TierNormal)
	if f == nil {
		t.Fatalf("no face for family %q on a built catalog", family)
	}
	if !strings.HasPrefix(strings.ToLower(f.ID()), strings.ToLower(family)) {
		t.Errorf("face %q is not from family %q", f.ID(), family)
	}
}

func TestFitTierOrSmallestMatchesFitTierWhenSomethingFits(t *testing.T) {
	ctx := fitCtx(t, 480, 800)
	for _, text := range []string{"Hi", "next: Design review (in 1h 30m)"} {
		want, ok := ctx.FitTier(text, 424, tiercatalog.TierColossal)
		if !ok {
			t.Fatalf("%q should fit somewhere", text)
		}
		if got := ctx.FitTierOrSmallest(text, 424, tiercatalog.TierColossal); got != want {
			t.Errorf("%q: FitTierOrSmallest = %v, FitTier = %v", text, got, want)
		}
	}
}

func TestFitTierOrSmallestFallsBackToTheSmallestTierNotTheCeiling(t *testing.T) {
	ctx := fitCtx(t, 128, 64)
	long := strings.Repeat("W", 200)
	got := ctx.FitTierOrSmallest(long, 120, tiercatalog.TierColossal)
	if got != tiercatalog.TierSmall {
		t.Fatalf("an unfittable row got tier %v, want the smallest (%v) so it clips instead of vanishing", got, tiercatalog.TierSmall)
	}
}

func TestFitTierTreatsFullsizeAsFull(t *testing.T) {
	ctx := fitCtx(t, 480, 800)
	a, okA := ctx.FitTier("Hi", 424, tiercatalog.TierFull)
	b, okB := ctx.FitTier("Hi", 424, tiercatalog.TierFullsize)
	if okA != okB || a != b {
		t.Fatalf("Full -> (%v,%v) but Fullsize -> (%v,%v)", a, okA, b, okB)
	}
}

func TestFitTierWorksOnAContextWithNoCatalog(t *testing.T) {
	ctx := style.NewStyleContext(textlayout.TextHints{})
	if tier, ok := ctx.FitTier("Hi", 400, tiercatalog.TierNormal); !ok || tier != tiercatalog.TierNormal {
		t.Errorf("FitTier = %v, %v", tier, ok)
	}
	if got := ctx.FitTierOrSmallest(strings.Repeat("W", 500), 20, tiercatalog.TierNormal); got != tiercatalog.TierSmall {
		t.Errorf("FitTierOrSmallest = %v", got)
	}
}

// FitTier's contract is "the largest tier no larger than the ceiling whose font
// fits": whatever it returns fits, and nothing above it (up to the ceiling) does.
func TestFitTierReturnsTheLargestFittingTier(t *testing.T) {
	ctx := fitCtx(t, 480, 800)
	tiers := ctx.FontCatalog().Tiers()

	rapid.Check(t, func(rt *rapid.T) {
		n := rapid.IntRange(0, 60).Draw(rt, "chars")
		width := rapid.IntRange(8, 480).Draw(rt, "width")
		ceilIdx := rapid.IntRange(0, len(tiers)-1).Draw(rt, "ceiling")
		text := strings.Repeat("m", n)

		got, ok := ctx.FitTier(text, width, tiers[ceilIdx])

		gotIdx := -1
		for i, tr := range tiers {
			if tr == got {
				gotIdx = i
			}
		}
		if ok {
			if gotIdx < 0 || gotIdx > ceilIdx {
				rt.Fatalf("tier %v is above the ceiling %v", got, tiers[ceilIdx])
			}
			if !ctx.Metrics(got).Fits(text, width) {
				rt.Fatalf("tier %v does not fit %d chars in %dpx", got, n, width)
			}
			for i := gotIdx + 1; i <= ceilIdx; i++ {
				if ctx.Metrics(tiers[i]).Fits(text, width) {
					rt.Fatalf("larger tier %v also fits, so %v is not the largest", tiers[i], got)
				}
			}
			return
		}
		for i := 0; i <= ceilIdx; i++ {
			if ctx.Metrics(tiers[i]).Fits(text, width) {
				rt.Fatalf("reported no fit but tier %v fits", tiers[i])
			}
		}
	})
}
