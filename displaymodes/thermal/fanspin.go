package thermal

import (
	"math"
	"strings"
	"time"

	"github.com/databeast/cyberhud/display/modeapi"
	"github.com/databeast/cyberhud/displaymodes/thermal/source"
	"github.com/databeast/cyberhud/runtime/host"
)

// fanTick is how often the fans style redraws on a fast panel, which is its
// animation step.
const fanTick = 50 * time.Millisecond

// fanSubstyle is the sub-style that draws the fans, and the suffix of its
// full style names.
const fanSubstyle = "fans"

// spinner turns each fan's icon: it carries every fan's blade angle from one
// frame to the next, advancing it by the fan's visual spin rate over the time
// since the last frame. Angles belong here and not in a style, which only
// places what it is given.
type spinner struct {
	angles []float64
	last   time.Time
}

// advance moves the angles to the instant now and returns them, one per fan.
// The first frame, or one after the fan count changed, starts every fan at
// rest at angle zero. An instant not after the last one moves nothing.
func (s *spinner) advance(now time.Time, fans []host.Fan) []float64 {
	if len(s.angles) != len(fans) || s.last.IsZero() {
		s.angles = make([]float64, len(fans))
		s.last = now
		return append([]float64(nil), s.angles...)
	}
	dt := now.Sub(s.last).Seconds()
	s.last = now
	if dt > 0 {
		for i, f := range fans {
			s.angles[i] = math.Mod(s.angles[i]+source.FanSpin(f)*2*math.Pi*dt, 2*math.Pi)
		}
	}
	return append([]float64(nil), s.angles...)
}

// wantsFanTick reports whether the policy shows the fans sub-style, by its
// short name or a full style name that ends in it.
func wantsFanTick(substyle string) bool {
	return substyle == fanSubstyle || strings.HasSuffix(substyle, "-"+fanSubstyle)
}

// fanTickFloor asks fast panels showing the fans sub-style for the animation
// rate. Every other mode, sub-style and slow panel renders at the mode's own
// cadence: a slow panel shows the fans at rest.
func fanTickFloor(modeID string, fast bool) time.Duration {
	if modeID != "thermal" || !fast || !wantsFanTick(GetPolicy().Substyle) {
		return 0
	}
	return fanTick
}

func init() {
	modeapi.RegisterTickFloor(fanTickFloor)
}
