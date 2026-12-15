package ticker_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/databeast/cyberhud/display/modes/testsnapshot"
	"github.com/databeast/cyberhud/display/modes/ticker"
	"github.com/databeast/cyberhud/display/modes/ticker/source"
	"github.com/databeast/cyberhud/display/surface/textlayout"
)

// TestTickerStylePins guards the snapshot tests: ticker has no sub-styles, so
// each style's own panel alone must select it.
func TestTickerStylePins(t *testing.T) {
	testsnapshot.AssertSubstylePins(t, "ticker", ticker.TickerRegistry)
}

// TestTickerPNGSnapshots enumerates every registered ticker style and
// renders one deterministic PNG per style.
func TestTickerPNGSnapshots(t *testing.T) {
	const showcaseSnapshotDir = "snapshots"
	if err := os.RemoveAll(showcaseSnapshotDir); err != nil {
		t.Fatalf("failed to clean snapshot directory: %v", err)
	}
	if err := os.MkdirAll(showcaseSnapshotDir, 0o755); err != nil {
		t.Fatalf("failed to create snapshot directory: %v", err)
	}

	styles := ticker.TickerRegistryEnumerate()
	if len(styles) == 0 {
		t.Fatal("ticker registry contains zero styles")
	}

	feed := []source.LineDirective{
		{Text: "BTC $67,234", Scroll: "pinned"},
		{Text: "ETH $3,891"},
		{Text: "SOL $142.50"},
	}

	for _, s := range styles {
		s := s
		t.Run(s.Name(), func(t *testing.T) {
			reqs := s.Requirements()
			width, height := reqs.MinWidth, reqs.MinHeight
			if width == 0 || height == 0 {
				t.Fatalf("style %q has zero dimensions", s.Name())
			}

			pngPath := testsnapshot.RenderSnapshot(t,
				testsnapshot.WithMode("ticker"),
				testsnapshot.WithDimensions(width, height),
				testsnapshot.WithDisplayCategory(testsnapshot.CategoryForName(s.Name())),
				testsnapshot.WithOutputDir(showcaseSnapshotDir),
				testsnapshot.WithBasename(s.Name()),
				testsnapshot.WithFrameCount(3),
				testsnapshot.WithReset(func() {
					source.SetFeed(nil)
					ticker.SetPolicy(ticker.DefaultPolicy())
				}),
				testsnapshot.WithPreRender(func() {
					source.SetFeed(feed)
					ticker.SetPolicy(ticker.Policy{
						Font:         "auto",
						FontTier:     "auto",
						LineMode:     textlayout.LineModeTruncate,
						Direction:    textlayout.TickerDirectionVertical,
						AutoScrollMS: 50,
						Accent:       "cyan",
					})
				}),
			)

			testsnapshot.VerifyAll(t, pngPath, width, height)
		})
	}
}

// TestTickerHorizontalMarqueeSnapshot verifies that the ticker in horizontal marquee mode
// produces a valid PNG snapshot with scrolling content rendered through the full production
// pipeline via the snapshottest framework.
//

func TestTickerHorizontalMarqueeSnapshot(t *testing.T) {
	outputDir := filepath.Join("snapshots", "marquee")
	if err := os.RemoveAll(outputDir); err != nil {
		t.Fatalf("failed to clean snapshot directory: %v", err)
	}
	if err := os.MkdirAll(outputDir, 0o755); err != nil {
		t.Fatalf("failed to create snapshot directory: %v", err)
	}

	feed := []source.LineDirective{
		{Text: "Hello"},
		{Text: "This is a very long line of text that will definitely exceed the panel width and trigger horizontal marquee scrolling behavior"},
	}

	pngPath := testsnapshot.RenderSnapshot(t,
		testsnapshot.WithMode("ticker"),
		testsnapshot.WithDimensions(240, 135),
		testsnapshot.WithDisplayCategory(testsnapshot.CategoryColor),
		testsnapshot.WithOutputDir(outputDir),
		testsnapshot.WithBasename("ticker_marquee"),
		testsnapshot.WithFrameCount(5),
		testsnapshot.WithPreRender(func() {
			source.SetFeed(feed)
			ticker.SetPolicy(ticker.Policy{
				Font:         "auto",
				LineMode:     textlayout.LineModeTruncate,
				Direction:    "horizontal",
				AutoScrollMS: 50,
			})
		}),
	)

	testsnapshot.VerifyAll(t, pngPath, 240, 135)
}

// TestTickerGIFSnapshots records the ticker's two motions: the horizontal
// marquee scrolling a line too long for the panel, and vertical auto-scroll
// stepping through a multi-line feed every half second.
func TestTickerGIFSnapshots(t *testing.T) {
	outputDir := filepath.Join("snapshots")
	t.Cleanup(func() {
		source.SetFeed(nil)
		ticker.SetPolicy(ticker.DefaultPolicy())
	})

	t.Run("marquee", func(t *testing.T) {
		testsnapshot.RenderGIFSet(t, "ticker", outputDir,
			[]testsnapshot.GIFStyle{{Name: "color-fast-240x135", Width: 240, Height: 135}},
			testsnapshot.WithBasename("ticker_marquee"),
			testsnapshot.WithPreRender(func() {
				source.SetFeed([]source.LineDirective{
					{Text: "Hello"},
					{Text: "This is a very long line of text that will definitely exceed the panel width and trigger horizontal marquee scrolling behavior"},
				})
				ticker.SetPolicy(ticker.Policy{
					Font:         "auto",
					LineMode:     textlayout.LineModeTruncate,
					Direction:    "horizontal",
					AutoScrollMS: 50,
				})
			}),
		)
	})

	t.Run("vertical", func(t *testing.T) {
		testsnapshot.RenderGIFSet(t, "ticker", outputDir,
			[]testsnapshot.GIFStyle{
				{Name: "color-fast-240x135", Width: 240, Height: 135},
				{Name: "mono-fast-128x64", Width: 128, Height: 64},
			},
			testsnapshot.WithPreRender(func() {
				source.SetFeed([]source.LineDirective{
					{Text: "BTC $67,234", Scroll: "pinned"},
					{Text: "ETH $3,891"},
					{Text: "SOL $142.50"},
					{Text: "ADA $0.45"},
					{Text: "DOT $7.12"},
					{Text: "XRP $0.52"},
				})
				ticker.SetPolicy(ticker.Policy{
					Font:         "auto",
					FontTier:     "auto",
					LineMode:     textlayout.LineModeTruncate,
					Direction:    textlayout.TickerDirectionVertical,
					AutoScrollMS: 500,
					Accent:       "cyan",
				})
			}),
		)
	})

	// The square median panel: a live price board. Every second a new quote
	// arrives as the board steps through it, BTC climbing and ETH sliding,
	// until a breaking headline joins the feed.
	t.Run("live", func(t *testing.T) {
		const framesPerQuote = 30 // one quote a second at 33 ms frames
		testsnapshot.RenderGIFSet(t, "ticker", outputDir,
			testsnapshot.SelectGIFStyles(ticker.TickerRegistryEnumerate(), "color-fast-240x240"),
			testsnapshot.WithFrameCount(framesPerQuote*len(liveQuotes)),
			testsnapshot.WithPreRender(func() {
				source.SetFeed(liveQuotes[0])
				ticker.SetPolicy(ticker.Policy{
					Font:         "auto",
					FontTier:     "auto",
					LineMode:     textlayout.LineModeTruncate,
					Direction:    textlayout.TickerDirectionVertical,
					AutoScrollMS: 1000,
				})
			}),
			testsnapshot.WithBeforeFrame(func(frame int) {
				if frame > 0 && frame%framesPerQuote == 0 {
					source.SetFeed(liveQuotes[min(frame/framesPerQuote, len(liveQuotes)-1)])
				}
			}),
		)
	})
}

// liveQuotes is the price board's feed, one entry per second.
var liveQuotes = func() [][]source.LineDirective {
	quotes := []struct{ btc, eth, sol string }{
		{"$67,234", "$3,891", "$142.50"},
		{"$67,410", "$3,872", "$142.90"},
		{"$67,955", "$3,840", "$143.10"},
		{"$68,520", "$3,795", "$142.70"},
		{"$69,180", "$3,760", "$144.20"},
		{"$70,005", "$3,731", "$145.80"},
	}
	out := make([][]source.LineDirective, len(quotes))
	for i, q := range quotes {
		out[i] = []source.LineDirective{
			{Text: "BTC " + q.btc, Scroll: "pinned"},
			{Text: "ETH " + q.eth},
			{Text: "SOL " + q.sol},
			{Text: "ADA $0.45"},
		}
		if i == len(quotes)-1 {
			out[i] = append(out[i], source.LineDirective{Text: "BTC breaks $70K"})
		}
	}
	return out
}()
