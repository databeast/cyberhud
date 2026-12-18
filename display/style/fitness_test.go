package style_test

import (
	"strings"
	"testing"

	"github.com/databeast/cyberhud/display/catalog"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
	"github.com/databeast/cyberhud/hardware/panelcap"
	"pgregory.net/rapid"
)

// noteReporter is a FitnessReporter whose fitness verdict is fixed by the test.
type noteReporter struct {
	reqs style.SurfaceRequirements
	fit  style.Fitness
}

func (n noteReporter) Requirements() style.SurfaceRequirements     { return n.reqs }
func (n noteReporter) Supports(textlayout.TextHints) style.Fitness { return n.fit }

func notesFor(reqs style.SurfaceRequirements, hints textlayout.TextHints) []string {
	return style.FitnessNotes(noteReporter{reqs: reqs, fit: style.Unsupported}, hints)
}

func TestFitnessNotesAreSilentForFullAndBetterFits(t *testing.T) {
	unmet := style.SurfaceRequirements{MinWidth: 1000, MinHeight: 1000, Capability: style.ColorFast, MinRows: 9999}
	hints := textlayout.TextHints{PixelWidth: 10, PixelHeight: 10}
	for _, fit := range []style.Fitness{style.Full, style.Full + 1, style.Optimal, style.Optimal + 999} {
		if got := style.FitnessNotes(noteReporter{reqs: unmet, fit: fit}, hints); got != nil {
			t.Errorf("fitness %d produced notes %v", fit, got)
		}
	}
}

func TestFitnessNotesDescribeEachUnmetRequirement(t *testing.T) {
	hints := textlayout.TextHints{PixelWidth: 100, PixelHeight: 50, Capability: style.MonoSlow, PPI: 300}
	cases := []struct {
		name string
		reqs style.SurfaceRequirements
		want string
	}{
		{"min width", style.SurfaceRequirements{MinWidth: 200}, "minimum width 200 but panel is 100"},
		{"min height", style.SurfaceRequirements{MinHeight: 80}, "minimum height 80 but panel is 50"},
		{"preferred width", style.SurfaceRequirements{PreferredWidth: 300, PreferredHeight: 200}, "prefers 300\u00d7200 but panel is 100\u00d750"},
		{"preferred height only", style.SurfaceRequirements{PreferredHeight: 200}, "prefers 0\u00d7200 but panel is 100\u00d750"},
		{"capability", style.SurfaceRequirements{Capability: style.ColorFast}, "requires color-fast but panel provides mono-slow"},
		{"min ppi", style.SurfaceRequirements{MinPPI: 400}, "at least 400 PPI but panel is 300"},
		{"max ppi", style.SurfaceRequirements{MaxPPI: 200}, "at most 200 PPI but panel is 300"},
		{"rows", style.SurfaceRequirements{MinRows: 100000}, "requires 100000 rows"},
		{"chars per line", style.SurfaceRequirements{MinCharsPerLine: 100000}, "requires 100000 chars/line"},
	}
	for _, tc := range cases {
		got := notesFor(tc.reqs, hints)
		if len(got) != 1 {
			t.Errorf("%s: %d notes %q, want exactly one", tc.name, len(got), got)
			continue
		}
		if !strings.HasPrefix(got[0], "note: ") || !strings.Contains(got[0], tc.want) {
			t.Errorf("%s: note %q does not contain %q", tc.name, got[0], tc.want)
		}
	}
}

func TestFitnessNotesBothDimensionsPreferredIsOneNote(t *testing.T) {
	hints := textlayout.TextHints{PixelWidth: 100, PixelHeight: 50}
	got := notesFor(style.SurfaceRequirements{PreferredWidth: 300, PreferredHeight: 200}, hints)
	if len(got) != 1 {
		t.Fatalf("both preferred dimensions unmet gave %d notes: %q", len(got), got)
	}
}

func TestFitnessNotesSkipSatisfiedAndUnconstrainedRequirements(t *testing.T) {
	hints := textlayout.TextHints{PixelWidth: 100, PixelHeight: 50, Capability: style.ColorFast, PPI: 300}
	reqs := style.SurfaceRequirements{
		MinWidth: 100, MinHeight: 50, // exactly met
		PreferredWidth: 100, PreferredHeight: 50,
		Capability: style.ColorFast,
		MinPPI:     300, MaxPPI: 300, // exactly on both bounds
		MinRows: 1, MinCharsPerLine: 1,
	}
	if got := notesFor(reqs, hints); len(got) != 0 {
		t.Fatalf("met requirements produced notes: %q", got)
	}
	if got := notesFor(style.SurfaceRequirements{}, hints); len(got) != 0 {
		t.Fatalf("no requirements produced notes: %q", got)
	}
}

func TestFitnessNotesIgnorePPIWhenThePanelDoesNotReportOne(t *testing.T) {
	hints := textlayout.TextHints{PixelWidth: 100, PixelHeight: 50} // PPI unknown
	if got := notesFor(style.SurfaceRequirements{MinPPI: 400, MaxPPI: 500}, hints); len(got) != 0 {
		t.Fatalf("PPI notes for an unknown panel PPI: %q", got)
	}
}

func TestFitnessNotesCountsEveryUnmetRequirement(t *testing.T) {
	hints := textlayout.TextHints{PixelWidth: 100, PixelHeight: 50, PPI: 100}
	reqs := style.SurfaceRequirements{MinWidth: 200, MinHeight: 100, Capability: style.ColorFast, MinPPI: 200, MinRows: 100000}
	if got := notesFor(reqs, hints); len(got) != 5 {
		t.Fatalf("%d notes %q, want 5 (width, height, capability, PPI, rows)", len(got), got)
	}
}

func TestFitnessPostApplyOnlyReactsToAStyleChange(t *testing.T) {
	picky := fakeStyle{id: style.ID{Named: "picky"}, eval: true, reqs: style.SurfaceRequirements{MinWidth: 500}}
	r := newReg(picky)
	narrow := textlayout.TextHints{PixelWidth: 100, PixelHeight: 100}
	wide := textlayout.TextHints{PixelWidth: 800, PixelHeight: 100}

	// ok=false is a command that reaches no region: no hints to check against.
	hook := func(h textlayout.TextHints, ok bool, name string) func([]string) []string {
		post := r.FitnessPostApply(func() string { return name })
		var ctx catalog.CommandContext
		if ok {
			ctx.Hints = []textlayout.TextHints{h}
		}
		return func(keys []string) []string { return post(keys, ctx) }
	}

	if got := hook(narrow, true, "picky")([]string{"speed", "direction"}); got != nil {
		t.Errorf("unrelated keys produced notes %q", got)
	}
	if got := hook(narrow, true, "picky")(nil); got != nil {
		t.Errorf("no keys produced notes %q", got)
	}
	got := hook(narrow, true, " PICKY ")([]string{"speed", "style"})
	if len(got) != 1 || !strings.Contains(got[0], "minimum width 500") {
		t.Errorf("style change on a narrow panel gave %q", got)
	}
	if got := hook(wide, true, "picky")([]string{"style"}); len(got) != 0 {
		t.Errorf("a style that fits produced notes %q", got)
	}
	if got := hook(narrow, false, "picky")([]string{"style"}); got != nil {
		t.Errorf("no panel hints available produced notes %q", got)
	}
	if got := hook(narrow, true, "missing")([]string{"style"}); got != nil {
		t.Errorf("an unknown style produced notes %q", got)
	}
}

func TestEvaluateFitnessDocumentedBonuses(t *testing.T) {
	panel := textlayout.TextHints{PixelWidth: 100, PixelHeight: 100, Capability: style.ColorFast}

	// Exact capability (500) + full-panel resolution (299) on the Optimal tier.
	exact := style.SurfaceRequirements{Capability: style.ColorFast, MinWidth: 100, MinHeight: 100}
	if got := style.EvaluateFitness(exact, panel); got != style.Optimal+500+299 {
		t.Errorf("exact capability = %d, want %d", got, style.Optimal+500+299)
	}
	// A style that declares no size is no particular fit for the panel: it
	// earns no resolution bonus, so the style made for the panel outscores it.
	if got := style.EvaluateFitness(style.SurfaceRequirements{Capability: style.ColorFast}, panel); got != style.Optimal+500 {
		t.Errorf("unsized style = %d, want %d", got, style.Optimal+500)
	}
	// Each capability step below the panel costs 100 points.
	for dist := 0; dist <= 5; dist++ {
		reqs := style.SurfaceRequirements{Capability: style.Capability(int(style.ColorFast) - dist), MinWidth: 100, MinHeight: 100}
		want := style.Optimal + style.Fitness((5-dist)*100) + 299
		if got := style.EvaluateFitness(reqs, panel); got != want {
			t.Errorf("capability distance %d = %d, want %d", dist, got, want)
		}
	}
	// A style needing half the panel area earns half the resolution bonus.
	half := style.SurfaceRequirements{Capability: style.ColorFast, MinWidth: 50, MinHeight: 100}
	if got := style.EvaluateFitness(half, panel); got != style.Optimal+500+149 {
		t.Errorf("half-area style = %d, want %d", got, style.Optimal+500+149)
	}
}

func TestEvaluateFitnessPPIRange(t *testing.T) {
	base := style.SurfaceRequirements{Capability: style.ColorFast, MinWidth: 100, MinHeight: 100}
	panel := func(ppi float64) textlayout.TextHints {
		return textlayout.TextHints{PixelWidth: 100, PixelHeight: 100, Capability: style.ColorFast, PPI: ppi}
	}
	withPPI := func(min, max float64) style.SurfaceRequirements {
		r := base
		r.MinPPI, r.MaxPPI = min, max
		return r
	}
	const noPPI = style.Optimal + 500 + 299

	// Unknown panel PPI neither rejects nor rewards.
	if got := style.EvaluateFitness(withPPI(200, 400), panel(0)); got != noPPI {
		t.Errorf("unknown panel PPI = %d, want %d", got, noPPI)
	}
	// Outside the range on either side is unsupported; the bounds themselves are fine.
	for _, ppi := range []float64{199.9, 400.1} {
		if got := style.EvaluateFitness(withPPI(200, 400), panel(ppi)); got != style.Unsupported {
			t.Errorf("PPI %v = %d, want unsupported", ppi, got)
		}
	}
	for _, ppi := range []float64{200, 400} {
		if got := style.EvaluateFitness(withPPI(200, 400), panel(ppi)); got < style.Optimal {
			t.Errorf("PPI %v on the range boundary = %d, want supported", ppi, got)
		}
	}
	// Open-ended ranges only constrain the side that is set.
	if got := style.EvaluateFitness(withPPI(200, 0), panel(5000)); got == style.Unsupported {
		t.Error("a MinPPI-only style rejected a very dense panel")
	}
	if got := style.EvaluateFitness(withPPI(0, 400), panel(10)); got == style.Unsupported {
		t.Error("a MaxPPI-only style rejected a very sparse panel")
	}

	// Bonus: 200 at the centre of the range, falling linearly to 0 at 500 away.
	bonus := func(reqs style.SurfaceRequirements, ppi float64) style.Fitness {
		return style.EvaluateFitness(reqs, panel(ppi)) - noPPI
	}
	if got := bonus(withPPI(200, 400), 300); got != 200 {
		t.Errorf("centre of range = %d, want 200", got)
	}
	if got := bonus(withPPI(200, 400), 200); got != 160 {
		t.Errorf("100 from centre = %d, want 160", got) // (500-100)*200/500
	}
	if got := bonus(withPPI(300, 0), 300); got != 200 {
		t.Errorf("MinPPI-only centred on itself = %d, want 200", got)
	}
	if got := bonus(withPPI(0, 300), 300); got != 200 {
		t.Errorf("MaxPPI-only centred on itself = %d, want 200", got)
	}
	if got := bonus(withPPI(100, 2000), 300); got != 0 {
		t.Errorf("750 from centre = %d, want 0", got)
	}
	if bonus(withPPI(250, 350), 300) <= bonus(withPPI(100, 2000), 300) {
		t.Error("a style centred on the panel PPI must outscore a very wide one")
	}
}

func TestEvaluateFitnessBonusNeverCrossesATierBoundary(t *testing.T) {
	rapid.Check(t, func(rt *rapid.T) {
		reqs := style.SurfaceRequirements{
			MinWidth:        rapid.IntRange(0, 300).Draw(rt, "minW"),
			MinHeight:       rapid.IntRange(0, 300).Draw(rt, "minH"),
			PreferredWidth:  rapid.IntRange(0, 400).Draw(rt, "prefW"),
			PreferredHeight: rapid.IntRange(0, 400).Draw(rt, "prefH"),
			Capability:      style.Capability(rapid.IntRange(int(panelcap.Min), int(panelcap.Max)).Draw(rt, "cap")),
			MinPPI:          float64(rapid.IntRange(0, 600).Draw(rt, "minPPI")),
			MaxPPI:          float64(rapid.IntRange(0, 600).Draw(rt, "maxPPI")),
		}
		hints := textlayout.TextHints{
			PixelWidth:  rapid.IntRange(0, 500).Draw(rt, "w"),
			PixelHeight: rapid.IntRange(0, 500).Draw(rt, "h"),
			Capability:  panelcap.Capability(rapid.IntRange(int(panelcap.Min), int(panelcap.Max)).Draw(rt, "pcap")),
			PPI:         float64(rapid.IntRange(0, 800).Draw(rt, "ppi")),
		}

		f := style.EvaluateFitness(reqs, hints)
		if f == style.Unsupported {
			return
		}
		meetsPreferred := (reqs.PreferredWidth == 0 || hints.PixelWidth >= reqs.PreferredWidth) &&
			(reqs.PreferredHeight == 0 || hints.PixelHeight >= reqs.PreferredHeight)
		tierBase := style.Full
		if meetsPreferred {
			tierBase = style.Optimal
		}
		if f < tierBase || f >= tierBase+1000 {
			rt.Fatalf("fitness %d is outside its tier [%d, %d)", f, tierBase, tierBase+1000)
		}
	})
}

func TestTextFitness(t *testing.T) {
	tall := textlayout.TextHints{PixelWidth: 2000, PixelHeight: 2000}
	cases := []struct {
		name  string
		reqs  style.SurfaceRequirements
		hints textlayout.TextHints
		want  style.Fitness
	}{
		{"unconstrained", style.SurfaceRequirements{}, tall, style.Full},
		{"negative constraints count as none", style.SurfaceRequirements{MinRows: -5, MinCharsPerLine: -9}, textlayout.TextHints{}, style.Full},
		{"one row fits a big panel", style.SurfaceRequirements{MinRows: 1}, tall, style.Full},
		{"one char fits a big panel", style.SurfaceRequirements{MinCharsPerLine: 1}, tall, style.Full},
		{"rows no font can fit", style.SurfaceRequirements{MinRows: 100000}, tall, style.Unsupported},
		{"chars no font can fit", style.SurfaceRequirements{MinCharsPerLine: 100000}, tall, style.Unsupported},
		{"a zero-height panel fits no rows", style.SurfaceRequirements{MinRows: 1}, textlayout.TextHints{PixelWidth: 100}, style.Unsupported},
		{"a zero-width panel fits no chars", style.SurfaceRequirements{MinCharsPerLine: 1}, textlayout.TextHints{PixelHeight: 100}, style.Unsupported},
	}
	for _, tc := range cases {
		if got := style.TextFitness(tc.reqs, tc.hints); got != tc.want {
			t.Errorf("%s: TextFitness = %d, want %d", tc.name, got, tc.want)
		}
	}
}
