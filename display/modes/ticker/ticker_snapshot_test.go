package ticker_test

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/databeast/cyberhud/display/modes/ticker"
	"github.com/databeast/cyberhud/display/modes/ticker/source"
	"github.com/databeast/cyberhud/display/surface/textlayout"
	"github.com/databeast/cyberhud/internal/snapshot"
)

// TestTickerStylePins guards the snapshot tests: ticker has no sub-styles, so
// each style's own panel alone must select it.
func TestTickerStylePins(t *testing.T) {
	snapshot.AssertSubstylePins(t, "ticker", ticker.TickerRegistry)
}

// marqueeFeed is a feed with a line too long for the panel, so the
// horizontal marquee scrolls it.
var marqueeFeed = []source.LineDirective{
	{Text: "Hello"},
	{Text: "This is a very long line of text that will definitely exceed the panel width and trigger horizontal marquee scrolling behavior"},
}

// marqueePolicy scrolls the feed horizontally.
var marqueePolicy = ticker.Policy{
	Font:       "auto",
	LineMode:   textlayout.LineModeTruncate,
	Direction:  "horizontal",
	AutoScroll: 50 * time.Millisecond,
}

// verticalPolicy steps through the feed vertically every autoScroll.
func verticalPolicy(autoScroll time.Duration, accent string) ticker.Policy {
	return ticker.Policy{
		Font:       "auto",
		FontTier:   "auto",
		LineMode:   textlayout.LineModeTruncate,
		Direction:  textlayout.TickerDirectionVertical,
		AutoScroll: autoScroll,
		Accent:     accent,
	}
}

// framesPerQuote paces the live board: one quote a second at 33 ms frames.
const framesPerQuote = 30

// snapshotMode is ticker's snapshots: every style over a three-quote feed,
// and GIFs of the ticker's two motions: the horizontal marquee scrolling a
// line too long for the panel, vertical auto-scroll stepping through a
// multi-line feed every half second, and on the square median panel a live
// price board.
func snapshotMode() snapshot.Mode {
	feed := []source.LineDirective{
		{Text: "BTC $67,234", Scroll: "pinned"},
		{Text: "ETH $3,891"},
		{Text: "SOL $142.50"},
	}
	verticalFeed := []source.LineDirective{
		{Text: "BTC $67,234", Scroll: "pinned"},
		{Text: "ETH $3,891"},
		{Text: "SOL $142.50"},
		{Text: "ADA $0.45"},
		{Text: "DOT $7.12"},
		{Text: "XRP $0.52"},
	}
	vertical := []snapshot.SnapshotOption{snapshot.WithPreRender(func() {
		source.SetFeed(verticalFeed)
		ticker.SetPolicy(verticalPolicy(500*time.Millisecond, "cyan"))
	})}
	return snapshot.Mode{
		ID:     "ticker",
		Styles: snapshot.FromRegistry(ticker.TickerRegistry),
		Reset: func() {
			source.SetFeed(nil)
			ticker.SetPolicy(ticker.DefaultPolicy())
		},
		Prepare: func(snapshot.StyleInfo) func() {
			return func() {
				source.SetFeed(feed)
				ticker.SetPolicy(verticalPolicy(50*time.Millisecond, "cyan"))
			}
		},
		Options: func(snapshot.StyleInfo) []snapshot.SnapshotOption {
			return []snapshot.SnapshotOption{snapshot.WithFrameCount(3)}
		},
		GIFs: []snapshot.GIFSpec{
			{Style: "color-fast-240x135", Basename: "ticker_marquee", Options: []snapshot.SnapshotOption{
				snapshot.WithPreRender(func() {
					source.SetFeed(marqueeFeed)
					ticker.SetPolicy(marqueePolicy)
				}),
			}},
			{Style: "color-fast-240x135", Options: vertical},
			{Style: "mono-fast-128x64", Options: vertical},
			{Style: "color-fast-240x240", Options: []snapshot.SnapshotOption{
				snapshot.WithFrameCount(framesPerQuote * len(liveQuotes)),
				snapshot.WithPreRender(func() {
					source.SetFeed(liveQuotes[0])
					ticker.SetPolicy(verticalPolicy(time.Second, ""))
				}),
				snapshot.WithBeforeFrame(func(frame int) {
					if frame > 0 && frame%framesPerQuote == 0 {
						source.SetFeed(liveQuotes[min(frame/framesPerQuote, len(liveQuotes)-1)])
					}
				}),
			}},
		},
	}
}

func TestSnapshotsPNG(t *testing.T) {
	snapshot.Run(t, snapshotMode())

	// The horizontal marquee on a 240x135 panel, in its own directory: it is
	// not a style, so it stays out of the gallery.
	t.Run("marquee", func(t *testing.T) {
		snapshot.Run(t, snapshot.Mode{
			ID:     "ticker",
			Dir:    filepath.Join(snapshot.DefaultDir, "marquee"),
			Styles: []snapshot.StyleInfo{{Name: "ticker_marquee", Width: 240, Height: 135}},
			Prepare: func(snapshot.StyleInfo) func() {
				return func() { source.SetFeed(marqueeFeed); ticker.SetPolicy(marqueePolicy) }
			},
			Options: func(snapshot.StyleInfo) []snapshot.SnapshotOption {
				return []snapshot.SnapshotOption{snapshot.WithFrameCount(5)}
			},
		})
	})
}

func TestSnapshotsGIF(t *testing.T) { snapshot.RunGIFs(t, snapshotMode()) }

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
