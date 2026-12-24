package source

import (
	"image/color"

	sharedcolor "github.com/databeast/cyberhud/display/style/color"
	"github.com/databeast/cyberhud/display/style/layout"
	"github.com/databeast/cyberhud/display/widgets"
	"github.com/databeast/cyberhud/hardware/panelcap"
)

// Frame is the feed formatted for one way of showing it: the rows in display
// order, each with its font tier, and the block's vertical offset.
type Frame struct {
	Lines   []FormattedLine
	OffsetY layout.TTYY
}

// View is what a ticker style places. The mode formats the feed against the
// policy and the panel (fonts, line modes, pinned and scrolling lines), so a
// style never reads the policy: Live is the frame for fast panels (scrolled,
// with horizontally scrolling lines left to StripSprites), Settled the
// unscrolled frame for slow panels.
type View struct {
	Live    Frame
	Settled Frame
	// StripSprites are the horizontally scrolling lines, pre-rendered.
	StripSprites []widgets.Sprite
	// Directives are the raw feed lines, for a style that lays them out itself.
	Directives []LineDirective
	// Glow asks for the glow backdrop (ColorFast panels with show_glow on).
	Glow bool
	// Accent is the accent color on ColorFast panels, zero elsewhere.
	Accent color.RGBA
}

// ViewOf formats snap for its panel.
func ViewOf(snap TickerSnapshot) View {
	pol, hints := snap.Policy, snap.Hints
	effective := EffectivePolicy(pol, hints)

	var live []FormattedLine
	if effective.Direction == "horizontal" && effective.AutoScroll > 0 {
		live = formatNonScrollingLines(snap.Directives, hints, pol, 0)
	} else {
		live = PartitionScroll(snap.Directives, hints, pol, 0, snap.ScrollOffset)
	}

	settledPol := effective
	settledPol.AutoScroll = 0
	settled := PartitionScroll(snap.Directives, hints, settledPol, 0, 0)

	v := View{
		Live:         Frame{Lines: live, OffsetY: ComputeOffsetY(live, hints, effective)},
		Settled:      Frame{Lines: settled, OffsetY: ComputeOffsetY(settled, hints, settledPol)},
		StripSprites: snap.StripSprites,
		Directives:   snap.Directives,
	}
	if hints.Capability == panelcap.ColorFast {
		v.Accent = sharedcolor.ResolveAccent(effective.Accent)
		v.Glow = pol.ShowGlow
	}
	return v
}
