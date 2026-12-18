package style

import (
	"fmt"
	"math"
	"strconv"

	font "github.com/databeast/cyberhud/display/surface/fonts"
	"github.com/databeast/cyberhud/display/surface/textlayout"
)

// Constraint is one requirement a style places on a panel.
type Constraint uint8

const (
	// NoSurface is a panel with no pixels.
	NoSurface Constraint = iota
	// MinWidth and MinHeight are the style's least size.
	MinWidth
	MinHeight
	// PreferredSize is the size the style is best at. Missing it costs the
	// Optimal tier but never rules the style out.
	PreferredSize
	// CapTooLow is a style needing more capability than the panel has.
	CapTooLow
	// PPIMin and PPIMax are the bounds of the style's pixel-density range,
	// checked only when the panel's PPI is known.
	PPIMin
	PPIMax
	// MinRows and MinChars are the style's least text: rows of text, and
	// characters per row, in some font.
	MinRows
	MinChars
	// TextBoth is a style whose rows and characters each fit in some font,
	// but in no one font together.
	TextBoth
)

// Fail is one constraint a panel does not meet: what the style wants and
// what the panel has, in words.
type Fail struct {
	C          Constraint
	Want, Have string
}

// Note is the fail as a "note:" line for the console.
func (f Fail) Note() string {
	verb := "requires"
	switch f.C {
	case PreferredSize:
		verb = "prefers"
	case PPIMax:
		verb = "supports"
	}
	return "note: style " + verb + " " + f.Want + " but " + f.Have
}

// FitReport is how well a style fits a panel and every constraint the panel
// misses.
type FitReport struct {
	Fitness Fitness
	Fails   []Fail
}

// The weights of the tie-breaking bonus within a tier.
const (
	// capWeight is the bonus per capability step the style is closer to the
	// panel's own capability; five steps span the range.
	capWeight = 100
	// resWeight is the bonus of a style whose size matches the panel's area.
	resWeight = 299
	// ppiWeight is the bonus of a style whose PPI range centers on the panel's.
	ppiWeight = 200
	// ppiFalloff is the PPI distance from the center at which the PPI bonus
	// reaches zero.
	ppiFalloff = 500
)

// EvaluateFit checks every requirement in reqs against the panel in hints
// and returns the fitness with each constraint the panel misses.
//
// A style is Unsupported on a panel with no pixels, or one below its
// capability, its least size, its text minima or its PPI range. Otherwise it
// is Optimal when the panel meets its preferred size and Full when not, plus
// a bonus (0-999) that prefers the style closest to the panel's capability,
// size and PPI.
func EvaluateFit(reqs SurfaceRequirements, hints textlayout.TextHints) FitReport {
	var r FitReport
	fail := func(c Constraint, want, have string) { r.Fails = append(r.Fails, Fail{C: c, Want: want, Have: have}) }
	panelIs := func(n int) string { return "panel is " + strconv.Itoa(n) }
	size := func(w, h int) string { return fmt.Sprintf("%d\u00d7%d", w, h) }

	ok := true
	if hints.PixelWidth == 0 || hints.PixelHeight == 0 {
		fail(NoSurface, "a panel", "panel has no pixels")
		ok = false
	}
	if reqs.MinWidth > 0 && hints.PixelWidth < reqs.MinWidth {
		fail(MinWidth, "minimum width "+strconv.Itoa(reqs.MinWidth), panelIs(hints.PixelWidth))
		ok = false
	}
	if reqs.MinHeight > 0 && hints.PixelHeight < reqs.MinHeight {
		fail(MinHeight, "minimum height "+strconv.Itoa(reqs.MinHeight), panelIs(hints.PixelHeight))
		ok = false
	}
	preferred := (reqs.PreferredWidth <= 0 || hints.PixelWidth >= reqs.PreferredWidth) &&
		(reqs.PreferredHeight <= 0 || hints.PixelHeight >= reqs.PreferredHeight)
	if !preferred {
		fail(PreferredSize, size(reqs.PreferredWidth, reqs.PreferredHeight), "panel is "+size(hints.PixelWidth, hints.PixelHeight))
	}
	if reqs.Capability > hints.Capability {
		fail(CapTooLow, reqs.Capability.String(), "panel provides "+hints.Capability.String())
		ok = false
	}
	if hints.PPI > 0 {
		if reqs.MinPPI > 0 && hints.PPI < reqs.MinPPI {
			fail(PPIMin, fmt.Sprintf("at least %.0f PPI", reqs.MinPPI), fmt.Sprintf("panel is %.0f", hints.PPI))
			ok = false
		}
		if reqs.MaxPPI > 0 && hints.PPI > reqs.MaxPPI {
			fail(PPIMax, fmt.Sprintf("at most %.0f PPI", reqs.MaxPPI), fmt.Sprintf("panel is %.0f", hints.PPI))
			ok = false
		}
	}
	if fails := textFails(reqs, hints); len(fails) > 0 {
		r.Fails = append(r.Fails, fails...)
		ok = false
	}
	if !ok {
		r.Fitness = Unsupported
		return r
	}

	tier := Full
	if preferred {
		tier = Optimal
	}
	r.Fitness = tier + fitBonus(reqs, hints)
	return r
}

// fitBonus is the tie-breaking bonus (0-999) of a style that meets every
// minimum on the panel: closeness of capability (capWeight a step), of size
// (up to resWeight) and of PPI (up to ppiWeight).
func fitBonus(reqs SurfaceRequirements, hints textlayout.TextHints) Fitness {
	// The capability gate has passed, so the distance is at least 0: an
	// exact match scores 5 steps, MonoSlow on a ColorFast panel none.
	capBonus := 0
	if d := int(hints.Capability) - int(reqs.Capability); d <= 5 {
		capBonus = (5 - d) * capWeight
	}

	// A style that declares no size gets no size bonus: it is not a fit for
	// this panel in particular, and scoring it as an exact fit would let it
	// tie with, and on registration order beat, the style made for this
	// resolution.
	resBonus := 0
	panelArea := hints.PixelWidth * hints.PixelHeight
	if panelArea > 0 && reqs.MinWidth > 0 && reqs.MinHeight > 0 {
		styleArea := reqs.MinWidth * reqs.MinHeight
		if styleArea >= panelArea {
			resBonus = resWeight
		} else {
			resBonus = (styleArea * resWeight) / panelArea
		}
	}

	ppiBonus := 0
	if hints.PPI > 0 && (reqs.MinPPI > 0 || reqs.MaxPPI > 0) {
		center := (reqs.MinPPI + reqs.MaxPPI) / 2
		if reqs.MinPPI == 0 {
			center = reqs.MaxPPI
		}
		if reqs.MaxPPI == 0 {
			center = reqs.MinPPI
		}
		if distance := math.Abs(hints.PPI - center); distance < ppiFalloff {
			ppiBonus = int((ppiFalloff - distance) * ppiWeight / ppiFalloff)
		}
	}
	return Fitness(capBonus + resBonus + ppiBonus)
}

// textFails is the text minima of reqs the panel misses: rows no font fits,
// characters no font fits, or both in no one font.
func textFails(reqs SurfaceRequirements, hints textlayout.TextHints) []Fail {
	rows, chars := max(reqs.MinRows, 0), max(reqs.MinCharsPerLine, 0)
	if rows == 0 && chars == 0 {
		return nil
	}
	metrics := textMetrics(hints)
	var fails []Fail
	if rows > 0 {
		smallest, fits := 0, false
		for _, m := range metrics {
			if m.RowHeight <= 0 {
				continue
			}
			if smallest == 0 || m.RowHeight < smallest {
				smallest = m.RowHeight
			}
			fits = fits || rows*m.RowHeight <= hints.PixelHeight
		}
		if !fits && smallest > 0 {
			fails = append(fails, Fail{C: MinRows, Want: fmt.Sprintf("%d rows", rows),
				Have: fmt.Sprintf("panel (%dpx height) fits at most %d with smallest font (RowHeight=%d)",
					hints.PixelHeight, hints.PixelHeight/smallest, smallest)})
		}
	}
	if chars > 0 {
		narrowest, fits := 0, false
		for _, m := range metrics {
			if m.GlyphAdvance <= 0 {
				continue
			}
			if narrowest == 0 || m.GlyphAdvance < narrowest {
				narrowest = m.GlyphAdvance
			}
			fits = fits || chars*m.GlyphAdvance <= hints.PixelWidth
		}
		if !fits && narrowest > 0 {
			fails = append(fails, Fail{C: MinChars, Want: fmt.Sprintf("%d chars/line", chars),
				Have: fmt.Sprintf("panel (%dpx width) fits at most %d with narrowest font (GlyphAdvance=%d)",
					hints.PixelWidth, hints.PixelWidth/narrowest, narrowest)})
		}
	}
	for _, m := range metrics {
		if m.RowHeight == 0 || m.GlyphAdvance == 0 {
			continue
		}
		if (rows == 0 || rows*m.RowHeight <= hints.PixelHeight) && (chars == 0 || chars*m.GlyphAdvance <= hints.PixelWidth) {
			return fails
		}
	}
	if len(fails) == 0 {
		fails = append(fails, Fail{C: TextBoth, Want: fmt.Sprintf("%d rows of %d chars", rows, chars),
			Have: "no one font fits both"})
	}
	return fails
}

// textMetrics is the metrics of every font the text minima are checked
// against: the region catalog's tiers, the fonts the region can actually
// draw. Hints built without a catalog (no tiers) fall back to every
// registered font.
func textMetrics(hints textlayout.TextHints) []font.Metrics {
	if tiers := hints.Catalog.Tiers(); len(tiers) > 0 {
		out := make([]font.Metrics, 0, len(tiers))
		for _, t := range tiers {
			e := hints.Catalog.Entry(t)
			out = append(out, font.Metrics{GlyphWidth: e.GlyphWidth, GlyphHeight: e.GlyphHeight, GlyphAdvance: e.GlyphAdvance, RowHeight: e.RowHeight})
		}
		return out
	}
	all := font.List()
	out := make([]font.Metrics, 0, len(all))
	for _, f := range all {
		out = append(out, f.Metrics())
	}
	return out
}
