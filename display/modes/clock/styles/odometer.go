package styles

// The odometer sub-style: the time of day on rolling digit wheels. It is a
// shared engine; each odometer style def points its own build function at it.
//
// Placement only. The wheels' figures come from the clock reading alone, and
// the sub-second roll comes from ClockData.Now, so a frame is a pure function
// of the time it is built for.

import (
	"image"
	"image/color"
	"math"
	"time"

	"github.com/databeast/cyberhud/display/modes/clock/source"
	"github.com/databeast/cyberhud/display/style"
	sharedcolor "github.com/databeast/cyberhud/display/style/color"
	"github.com/databeast/cyberhud/display/style/layout"
	font "github.com/databeast/cyberhud/display/surface/fonts"
	"github.com/databeast/cyberhud/display/surface/tiercatalog"
	"github.com/databeast/cyberhud/display/widgets/odometer"
)

const (
	// OdometerCadence is the render interval of the odometer styles: fast
	// enough for the wheels to turn in a handful of steps.
	OdometerCadence = 40 * time.Millisecond

	// rollWindow is how much of each second the turning wheels use. The rest
	// of the second the readout holds still, like a ticking mechanism.
	rollWindow = 250 * time.Millisecond
)

// Cadenced is implemented by styles that animate between whole seconds. The
// mode renders them at RenderCadence instead of once per second.
type Cadenced interface {
	RenderCadence() time.Duration
}

// RenderCadence implements Cadenced. Zero means once per second.
func (d styleDef) RenderCadence() time.Duration { return d.p.Cadence }

// Rolling reports whether t falls in the part of a second where the wheels
// turn, and which render step of it (at the given cadence) t is in. Frames
// outside the window are identical, so a cache key needs only the second.
func Rolling(t time.Time, cadence time.Duration) (step int, ok bool) {
	into := time.Duration(t.Nanosecond())
	if into < time.Second-rollWindow || cadence <= 0 {
		return 0, false
	}
	return int((into - (time.Second - rollWindow)) / cadence), true
}

// rollProgress is the wheels' eased turn through the roll window: 0 while
// holding, rising to 1 at the end of the second.
func rollProgress(t time.Time) float64 {
	into := time.Duration(t.Nanosecond())
	if into < time.Second-rollWindow {
		return 0
	}
	f := float64(into-(time.Second-rollWindow)) / float64(rollWindow)
	return f * f * (3 - 2*f) // smoothstep: wheels start and stop gently
}

// timeGroup is one run of wheels (hours, minutes or seconds) with its
// separator, placed at a character offset along the readout.
type timeGroup struct {
	cfg   odometer.Config
	value float64
	chars int
}

// timeGroups lays the clock's readout out as wheel groups: hours, minutes and
// (when shown) seconds. A group rolls only when it carries, so the minutes
// wheel turns at the end of second 59 and the hours at 59:59.
func timeGroups(now time.Time, pol source.Policy) []timeGroup {
	t := source.ApplyTimezone(now, pol.Timezone)
	roll := rollProgress(t)
	hour, minute, second := t.Hour(), t.Minute(), t.Second()

	secValue := float64(second) + roll
	minValue := float64(minute)
	hourValue := float64(hour)
	if second == 59 {
		minValue += roll
		if minute == 59 {
			hourValue += roll
		}
	}

	colon := ":"
	if pol.BlinkColon && second%2 == 1 {
		colon = " "
	}

	hours := odometer.Config{Digits: 2, Wrap: 24}
	suffix := ""
	if pol.TimeFormat == "12h" {
		h := hour % 12
		if h == 0 {
			h = 12
		}
		hourValue = hourValue - float64(hour) + float64(h)
		hours = odometer.Config{Digits: 2, BlankLeading: true, Wrap: 13, WrapTo: 1}
		suffix = " AM"
		if hour >= 12 {
			suffix = " PM"
		}
	}

	groups := []timeGroup{
		{cfg: hours, value: hourValue, chars: 2},
		{cfg: odometer.Config{Prefix: colon, Digits: 2, Wrap: 60}, value: minValue, chars: 3},
	}
	if pol.ShowSeconds {
		groups = append(groups, timeGroup{cfg: odometer.Config{Prefix: colon, Digits: 2, Wrap: 60}, value: secValue, chars: 3})
	}
	last := &groups[len(groups)-1]
	last.cfg.Suffix = suffix
	last.chars += len([]rune(suffix))
	return groups
}

// odometerBuild is the odometer sub-style engine for fast panels: the time row
// is drawn as wheel sprites in the row's band, with date and weekday below as
// ordinary text rows.
func odometerBuild(data source.ClockData, pol source.Policy, ctx style.StyleContext, d styleDef) style.ViewData {
	hints := ctx.Hints()
	bridge := ctx.Layout(clockPaddingPct)

	groups := timeGroups(data.Now, pol)
	width := 0
	for _, g := range groups {
		width += g.chars
	}
	// A readout of that many characters, sized down until it fits the panel.
	settled := make([]rune, width)
	for i := range settled {
		settled[i] = '0'
	}
	primaryTier := d.p.Tier
	if primaryTier == "" {
		primaryTier = selectTier(hints.PixelHeight)
	}
	primaryTier = ctx.FitTierOrSmallest(string(settled), bridge.AvailableContentWidth(), primaryTier)
	secTier := secondaryTier(primaryTier)
	primary, secondary := ctx.Entry(primaryTier), ctx.Entry(secTier)

	type rowSpec struct {
		text  string
		tier  tiercatalog.Tier
		entry tiercatalog.Entry
	}
	rows := []rowSpec{{text: string(settled), tier: primaryTier, entry: primary}}
	if d.p.Date.enabled(d.reqs.MinHeight >= 64) && data.Date != "" {
		rows = append(rows, rowSpec{text: data.Date, tier: secTier, entry: secondary})
	}
	if d.p.Weekday.enabled(d.reqs.MinHeight >= 96) && data.Weekday != "" {
		rows = append(rows, rowSpec{text: data.Weekday, tier: secTier, entry: secondary})
	}

	items := make([]string, len(rows))
	tiers := make([]tiercatalog.Tier, len(rows))
	inputs := make([]layout.RowInput, len(rows))
	for i, r := range rows {
		items[i] = r.text
		tiers[i] = r.tier
		inputs[i] = layout.RowInput{
			TextLen: len([]rune(r.text)),
			Font:    layout.NewMetrics(r.entry.GlyphAdvance, r.entry.GlyphWidth, r.entry.RowHeight, r.entry.FontID),
		}
	}
	result := bridge.LayoutRows(inputs)

	var colors []color.Color
	fg := color.RGBA{0xFF, 0xFF, 0xFF, 0xFF}
	if d.p.Color {
		fg = resolveFGColor(pol.FGColor)
		colors = make([]color.Color, len(rows))
		colors[0] = fg
		for i := 1; i < len(rows); i++ {
			colors[i] = sharedcolor.Dim(fg)
		}
	}

	// The wheels' row is drawn by the sprites, not as text.
	items[0] = ""
	offsets := make([]style.TTYX, len(rows))
	for i := range rows {
		offsets[i] = bridge.CenterX(inputs[i].TextLen, inputs[i].Font)
	}

	vd := style.ViewData{
		Items:        items,
		Tiers:        tiers,
		LineOffsets:  offsets,
		OffsetY:      result.OffsetY,
		RowHeights:   result.RowHeights,
		Spacing:      result.Spacing,
		VisibleCount: result.VisibleCount,
		PaddingPct:   clockPaddingPct,
		Colors:       colors,
	}

	// Wheels sit in the first row's band, at the glyph advance of its face.
	face, _ := font.Get(primary.FontID)
	origin := bridge.TTYToPixel(offsets[0], result.OffsetY)
	bandH := primary.RowHeight
	if len(result.RowHeights) > 0 {
		bandH = result.RowHeights[0]
	}
	x := origin.X
	for _, g := range groups {
		g.cfg.Bounds = image.Rect(x, origin.Y, x+g.chars*primary.GlyphAdvance, origin.Y+bandH)
		g.cfg.Font = face
		g.cfg.Foreground = fg
		if s := odometer.Render(g.cfg, math.Max(0, g.value)); s != nil {
			vd.Sprites = append(vd.Sprites, *s)
		}
		x += g.chars * primary.GlyphAdvance
	}

	appendClockWidgets(&vd, bridge, hints, pol, data.Now, pol.FGColor != "none", d.reqs)
	return vd
}
