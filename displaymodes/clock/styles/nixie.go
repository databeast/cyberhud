package styles

// The nixie sub-style: the time of day in nixie tubes. It is one engine, built
// for every panel size and capability; a style def opts in with Params.Nixie.
//
// Placement only. Which cathode is lit comes from the clock reading alone and
// the changeover between cathodes from the frame's own time, so a frame is a
// pure function of the time it is built for.
//
// The engine adapts to the panel in three ways:
//
//   - Finish: color and grayscale fast panels get glowing tubes that fade
//     between figures. Mono panels and every slow panel get flat tubes
//     (nixie.Flat): shading dithers into noise on them, and the tubes hold
//     still.
//   - Arrangement: tubes sit in one row (hh:mm:ss). Where that would make them
//     small, the seconds are dropped, or hours, minutes and seconds stack as
//     rows of two tubes, whichever gives the largest tubes.
//   - Text rows: date, weekday and AM/PM sit along the bottom, and are dropped
//     from the end when they would shrink the tubes.
//
// Where not even a stack fits tubes, the style falls back to the plain clock.

import (
	"image"
	"image/color"
	"time"

	"github.com/databeast/cyberhud/display/modekit"
	"github.com/databeast/cyberhud/display/style"
	sharedcolor "github.com/databeast/cyberhud/display/style/color"
	"github.com/databeast/cyberhud/display/style/layout"
	"github.com/databeast/cyberhud/display/widgets/nixie"
	"github.com/databeast/cyberhud/displaymodes/clock/source"
)

const (
	// NixieCadence is the render interval of the glowing nixie styles: fine
	// enough for the changeover between two figures to fade in a few steps.
	NixieCadence = 40 * time.Millisecond

	// changeover is how much of each second a cathode takes to hand over to
	// the next. The rest of the second the tubes hold still.
	changeover = 200 * time.Millisecond

	// tubeAspect is a tube's height over its width, base included.
	tubeAspect = 2.0

	// separatorShare, pairShare and stackGapShare are the width of a
	// separator, of the gap between the two tubes of a pair, and of the gap
	// between stacked rows of tubes, in tube widths.
	separatorShare = 0.45
	pairShare      = 0.12
	stackGapShare  = 0.15

	// tubeFill is the share of the room the tubes may use.
	tubeFill = 0.94

	// textGapPx is the space kept between the tubes and the text rows below.
	textGapPx = 3

	// minTubeWidth and minTubeHeight are the smallest tube that still reads;
	// below them the style falls back to the plain clock.
	minTubeWidth  = 12
	minTubeHeight = 24

	// rowPreference is how much of the best tube width an arrangement may
	// give up and still be chosen over a later one, so the usual single row
	// holds unless another arrangement is clearly larger.
	rowPreference = 0.7

	// textPreference is how much of the text-free tube width a layout with
	// text rows must keep, or the rows are dropped one by one.
	textPreference = 0.85
)

// nixieColors are the tubes' lit color on a color panel, and on any other.
var (
	nixieOrange = nixie.Glow
	nixieWhite  = color.RGBA{R: 0xF2, G: 0xF2, B: 0xF2, A: 0xFF}
)

// handover is the eased progress of the cathodes' changeover: 0 while holding,
// rising to 1 at the end of the second.
func handover(t time.Time) float64 {
	into := time.Duration(t.Nanosecond())
	if into < time.Second-changeover {
		return 0
	}
	f := float64(into-(time.Second-changeover)) / float64(changeover)
	return f * f * (3 - 2*f)
}

// tubeGroups is the readout as groups of two tubes (hours, minutes and, when
// shown, seconds), each tube carrying the figure it shows and the one it
// changes to at the end of this second. Without animate the tubes only hold.
func tubeGroups(v source.View, animate bool) [][2]nixie.Reading {
	now := v.Local
	next := now.Truncate(time.Second).Add(time.Second)
	mix := 0.0
	if animate {
		mix = handover(now)
	}

	pair := func(cur, nxt int, blankTens bool) [2]nixie.Reading {
		tens := func(n int) nixie.Figure {
			if blankTens && n/10 == 0 {
				return nixie.Blank
			}
			return nixie.Figure(n / 10)
		}
		return [2]nixie.Reading{
			{Figure: tens(cur), Next: tens(nxt), Mix: mix},
			{Figure: nixie.Figure(cur % 10), Next: nixie.Figure(nxt % 10), Mix: mix},
		}
	}

	hour := func(t time.Time) int {
		if v.TwelveHour {
			if h := t.Hour() % 12; h != 0 {
				return h
			}
			return 12
		}
		return t.Hour()
	}

	groups := [][2]nixie.Reading{
		pair(hour(now), hour(next), v.TwelveHour),
		pair(now.Minute(), next.Minute(), false),
	}
	if v.ShowSeconds {
		groups = append(groups, pair(now.Second(), next.Second(), false))
	}
	return groups
}

// arrangement is a way of setting the groups of tubes out.
type arrangement struct {
	groups  [][2]nixie.Reading
	stacked bool // one row of two tubes per group, instead of one row of all
}

// tubeWidth is the widest tube the arrangement allows in a w by h space.
func (a arrangement) tubeWidth(w, h float64) float64 {
	n := float64(len(a.groups))
	if a.stacked {
		byW := w * tubeFill / (2 + pairShare)
		byH := h * tubeFill / (n*tubeAspect + (n-1)*stackGapShare)
		return min(byW, byH)
	}
	units := 2*n + n*pairShare + (n-1)*separatorShare
	return min(w*tubeFill/units, h*tubeFill/tubeAspect)
}

// arrangements lists the ways to set groups out, most preferred first: one
// row, the same without seconds, then stacked, then stacked without seconds.
func arrangements(groups [][2]nixie.Reading) []arrangement {
	out := []arrangement{{groups: groups}}
	if len(groups) > 2 {
		out = append(out, arrangement{groups: groups[:2]})
	}
	out = append(out, arrangement{groups: groups, stacked: true})
	if len(groups) > 2 {
		out = append(out, arrangement{groups: groups[:2], stacked: true})
	}
	return out
}

// bestArrangement is the first arrangement that gives tubes within
// rowPreference of the largest any arrangement gives, with that tube width.
func bestArrangement(cands []arrangement, w, h float64) (arrangement, float64) {
	largest := 0.0
	for _, a := range cands {
		largest = max(largest, a.tubeWidth(w, h))
	}
	for _, a := range cands {
		if tw := a.tubeWidth(w, h); tw >= largest*rowPreference {
			return a, tw
		}
	}
	return cands[0], cands[0].tubeWidth(w, h)
}

// nixieBuild is the nixie sub-style engine: the time as tubes centred above
// the date, weekday and AM/PM, which are ordinary text rows along the bottom.
func nixieBuild(v source.View, ctx style.StyleContext, d styleDef) style.ViewData {
	hints := ctx.Hints()
	bridge := ctx.Layout(clockPaddingPct)
	availW := bridge.AvailableContentWidth()
	availH := bridge.AvailableContentHeight()

	finish := nixie.Glowing
	if d.id.Cap.Mono() || !d.id.Cap.Fast() {
		finish = nixie.Flat
	}
	glow := nixieWhite
	isColor := d.id.Cap == style.ColorSlow || d.id.Cap == style.ColorFast
	if isColor {
		glow = nixieOrange
	}
	// The widgets and the border follow the tubes' color.
	v.Accent, v.Colored = glow, isColor
	animate := finish == nixie.Glowing && d.p.Cadence > 0

	// The text rows below the tubes, richest first; they are dropped from the
	// end.
	showDate, showWeekday := v.ShowDate, v.ShowWeekday
	if d.p.Fast {
		showDate, showWeekday = d.id.H >= 64, d.id.H >= 96
	}
	showDate = d.p.Date.enabled(showDate) && v.Date != ""
	showWeekday = d.p.Weekday.enabled(showWeekday) && v.Weekday != ""
	var texts []string
	if v.TwelveHour {
		if v.Local.Hour() >= 12 {
			texts = append(texts, "PM")
		} else {
			texts = append(texts, "AM")
		}
	}
	if showDate {
		texts = append(texts, v.Date)
	}
	if showWeekday {
		texts = append(texts, v.Weekday)
	}

	tier := d.p.Tier
	if tier == "" {
		tier = secondaryTier(selectTier(ctx, hints.PixelHeight, stackedRows(showDate, showWeekday)))
	}
	widest := ""
	for _, t := range texts {
		if len(t) > len(widest) {
			widest = t
		}
	}
	if widest != "" {
		tier = ctx.FitTierOrSmallest(widest, availW, tier)
	}
	rowColor := color.Color(nil)
	if isColor && finish == nixie.Glowing {
		rowColor = sharedcolor.Dim(glow)
	}

	cands := arrangements(tubeGroups(v, animate))
	_, bareW := bestArrangement(cands, float64(availW), float64(availH))

	// Keep as many text rows as leave the tubes most of their size.
	var (
		vd    style.ViewData
		arr   arrangement
		tubeW float64
		space = availH
	)
	for keep := len(texts); keep >= 0; keep-- {
		var block style.TextBlock
		textH := 0
		if keep > 0 {
			specs := make([]style.RowSpec, keep)
			for i, t := range texts[:keep] {
				specs[i] = style.RowSpec{Text: t, Font: ctx.Metrics(tier), Color: rowColor}
			}
			block = ctx.LayoutRows(clockPaddingPct, specs)
			// The rows sit together along the bottom edge instead of
			// spread over the panel.
			block.Spacing = 1
			for _, r := range block.Rows {
				textH += r.Height
			}
			textH += block.Spacing * (len(block.Rows) - 1)
			block.OffsetY = layout.TTYY(availH - textH)
			block.Visible = len(block.Rows)
		}
		room := availH
		if textH > 0 {
			room = availH - textH - textGapPx
		}
		a, tw := bestArrangement(cands, float64(availW), float64(max(room, 0)))
		if keep == 0 || tw >= bareW*textPreference {
			vd.Text, arr, tubeW, space = block, a, tw, room
			break
		}
	}

	tw := int(tubeW)
	th := int(tubeW * tubeAspect)
	if tw < minTubeWidth || th < minTubeHeight {
		// No room for tubes: the plain clock.
		if d.p.Fast {
			return fastBuild(v, ctx, d)
		}
		return adaptiveBuild(v, ctx, d)
	}
	modekit.GuardEmptyItems(&vd)

	gap := int(tubeW * pairShare)
	sepW := int(tubeW * separatorShare)
	stackGap := int(tubeW * stackGapShare)
	origin := bridge.TTYToPixel(0, 0)
	lit := !(v.BlinkColon && v.Local.Second()%2 == 1)
	cfg := func(r image.Rectangle) nixie.Config {
		return nixie.Config{Bounds: r, Glow: glow, Finish: finish}
	}
	// pairWidth is two tubes and the gap between them.
	pairWidth := 2*tw + gap
	// place sets one group of two tubes with its left edge at x.
	place := func(g [2]nixie.Reading, x, y int) {
		for i, r := range g {
			if i == 1 {
				x += gap
			}
			if s := nixie.Render(cfg(image.Rect(x, y, x+tw, y+th)), r); s != nil {
				vd.Sprites = append(vd.Sprites, *s)
			}
			x += tw
		}
	}

	if arr.stacked {
		n := len(arr.groups)
		stackH := n*th + (n-1)*stackGap
		x := origin.X + (availW-pairWidth)/2
		y := origin.Y + (space-stackH)/2
		for _, g := range arr.groups {
			place(g, x, y)
			y += th + stackGap
		}
	} else {
		n := len(arr.groups)
		rowW := n*pairWidth + (n-1)*sepW
		x := origin.X + (availW-rowW)/2
		y := origin.Y + (space-th)/2
		for i, g := range arr.groups {
			if i > 0 {
				if s := nixie.RenderSeparator(cfg(image.Rect(x, y, x+sepW, y+th)), lit); s != nil {
					vd.Sprites = append(vd.Sprites, *s)
				}
				x += sepW
			}
			place(g, x, y)
			x += pairWidth
		}
	}

	appendClockWidgets(&vd, bridge, hints, v, d.Requirements())
	return vd
}
