package gauges_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/databeast/cyberhud/display/modes/gauges"
	"github.com/databeast/cyberhud/display/modes/gauges/source"
	"github.com/databeast/cyberhud/internal/snapshot"
)

// sampleSet is what every style's PNG shows: a greenhouse node with four
// gauges of different types, one of them past a low-side warning.
const sampleSet = `[
 {"label":"AIR","type":"ring","value":27.5,"min":0,"max":50,"unit":"C","warn":32,"crit":38},
 {"label":"SOIL","type":"linear","value":27,"unit":"%","warn_low":30,"crit_low":15},
 {"label":"SOLAR","type":"arc","value":412,"max":600,"unit":"W"},
 {"label":"PH","type":"readout","value":7.2,"min":0,"max":14}
]`

// allTypesSet is one gauge of each of the nine types, for the "all-types"
// snapshots: a small homestead of sensors.
const allTypesSet = `[
 {"label":"TANK","type":"linear","value":64,"unit":"%","warn_low":25,"crit_low":10},
 {"label":"LEVEL","type":"vlinear","value":38,"unit":"%"},
 {"label":"BATT","type":"segmented","value":72,"unit":"%","warn_low":30,"crit_low":15},
 {"label":"PV","type":"ring","value":330,"max":600,"unit":"W"},
 {"label":"WIND","type":"arc","value":28,"max":40,"unit":"m/s","warn":25,"crit":35},
 {"label":"HUMID","type":"pie","value":61,"unit":"%"},
 {"label":"FREEZER","type":"readout","value":-18.5,"min":-30,"max":10,"unit":"C","warn":-10},
 {"label":"PUMP","type":"led","value":1,"max":1,"status":"ON"},
 {"label":"LUX","type":"sparkline","value":640,"max":1000,"unit":" lx"}
]`

// luxHistory is pushed before allTypesSet so the sparkline has a past.
var luxHistory = []float64{120, 200, 180, 300, 440, 380, 520, 490, 630, 580, 410, 640}

// extra snapshots beyond one per style: the nine types on a roomy color panel
// and on a roomy 1-bit one.
var allTypesStyles = []string{"color-fast-480x320", "mono-slow-480x320"}

const allTypesSub = "all-types"

// reading is one step of the GIF's story: a greenhouse node on a hot day. The
// vents stick and the air climbs past its limits, the soil dries out until
// the pump runs, and the humidity sensor stops answering.
type reading struct {
	air, soil, lux, tank float64
	pump                 int
	humid                float64 // the HUMID gauge stops reporting after reading humidLast
}

const (
	// readingGap is the scripted time between readings.
	readingGap = 2 * time.Second
	humidLast  = 6
	staleAfter = 5 // seconds
)

var story = []reading{
	{21, 62, 120, 92, 0, 55},
	{23, 61, 260, 92, 0, 54},
	{26, 58, 480, 92, 0, 52},
	{30, 51, 720, 91, 0, 49},
	{34, 42, 880, 91, 0, 45},
	{39, 31, 940, 91, 0, 41},
	{41, 24, 910, 91, 1, 38},
	{40, 17, 860, 84, 1, 0},
	{37, 14, 700, 72, 1, 0},
	{33, 27, 540, 58, 1, 0},
	{29, 46, 380, 41, 1, 0},
	{26, 61, 220, 28, 0, 0},
}

var storyStart = time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)

// storyPayload is reading i as a payload, without the HUMID gauge once it has
// stopped reporting.
func storyPayload(i int) string {
	r := story[i]
	gs := []string{
		fmt.Sprintf(`{"label":"AIR","type":"ring","value":%g,"min":0,"max":50,"unit":"C","warn":32,"crit":38}`, r.air),
		fmt.Sprintf(`{"label":"SOIL","type":"linear","value":%g,"unit":"%%","warn_low":30,"crit_low":15}`, r.soil),
		fmt.Sprintf(`{"label":"LUX","type":"sparkline","value":%g,"max":1000,"unit":" lx"}`, r.lux),
		fmt.Sprintf(`{"label":"TANK","type":"arc","value":%g,"unit":"%%","warn_low":30,"crit_low":15}`, r.tank),
		fmt.Sprintf(`{"label":"PUMP","type":"led","value":%d,"max":1}`, r.pump),
	}
	if i <= humidLast {
		gs = append(gs, fmt.Sprintf(`{"label":"HUMID","type":"readout","value":%g,"unit":"%%"}`, r.humid))
	}
	return "[" + strings.Join(gs, ",") + "]"
}

// playStory pushes reading i at its scripted time.
func playStory(i int) {
	gauges.SetNowForTest(storyStart.Add(time.Duration(i) * readingGap))
	if i == 0 {
		gauges.SetForTest(storyPayload(0))
		return
	}
	gauges.UpdateForTest(storyPayload(i))
}

// framesPerReading paces the GIF: two readings a second at 33 ms frames.
const framesPerReading = 15

// snapshotMode is gauges' snapshots: every style on the sample set, the nine
// types on two panels, and the story on the square median panel as a GIF.
func snapshotMode() snapshot.Mode {
	styles := snapshot.FromStyles(gauges.RegistryEnumerate())
	for _, name := range allTypesStyles {
		for _, s := range styles {
			if s.Name == name && s.Substyle == "" {
				s.Substyle = allTypesSub
				styles = append(styles, s)
				break
			}
		}
	}
	return snapshot.Mode{
		ID:     "gauges",
		Styles: styles,
		Basename: func(s snapshot.StyleInfo) string {
			if s.Substyle != "" {
				return s.Name + "-" + s.Substyle
			}
			return s.Name
		},
		Reset: gauges.ResetForTest,
		Prepare: func(s snapshot.StyleInfo) func() {
			return func() {
				if s.Substyle != allTypesSub {
					gauges.SetForTest(sampleSet)
					return
				}
				for _, v := range luxHistory {
					gauges.SetForTest(fmt.Sprintf(`[{"label":"LUX","type":"sparkline","value":%g,"max":1000}]`, v))
				}
				gauges.SetForTest(allTypesSet)
			}
		},
		GIFs: []snapshot.GIFSpec{{Style: "color-fast-240x240", Options: []snapshot.SnapshotOption{
			snapshot.WithFrameCount(framesPerReading * len(story)),
			snapshot.WithPreRender(func() {
				gauges.SetPolicy(source.Policy{
					Type: source.Linear, ShowLabels: true, ShowValues: true, LabelTier: source.TierAuto,
					Accent: "green", DefaultMax: 100, TileGapPx: 2,
					StaleAfter: staleAfter * time.Second,
				})
				playStory(0)
			}),
			snapshot.WithBeforeFrame(func(frame int) {
				if frame > 0 && frame%framesPerReading == 0 {
					playStory(min(frame/framesPerReading, len(story)-1))
				}
			}),
		}}},
	}
}

func TestSnapshotsPNG(t *testing.T) { snapshot.Run(t, snapshotMode()) }

func TestSnapshotsGIF(t *testing.T) { snapshot.RunGIFs(t, snapshotMode()) }
