package source

import "math"

// smoothEaseTau is the time constant (seconds) of the smooth scroller's speed
// easing: after one tau the velocity has closed ~63% of the gap to its target.
const smoothEaseTau = 0.35

// SmoothScrollState is the animation state of the smooth-scroll sub-style.
//
// It differs from ScrollState in two ways. The position is a float, so the
// configured speed is honoured exactly and per-frame steps stay even however
// the ticks vary; only the drawn offset is rounded to whole pixels. And the
// velocity eases toward its target rather than jumping: the backlog speed-up
// (up to 4x base, same rule as ScrollState) ramps in and out, and an emptied
// buffer coasts to a stop.
//
// It is owned by the mode instance and touched only from the render path, so
// it needs no lock.
type SmoothScrollState struct {
	posPx    float64
	velocity float64
	target   float64
}

// NewSmoothScrollState returns a smooth scroller at rest at the top.
func NewSmoothScrollState() *SmoothScrollState {
	return &SmoothScrollState{}
}

// SetTarget sets the velocity the scroller eases toward from the backlog:
// zero for an empty buffer, baseSpeed when the buffer fits the panel, and
// baseSpeed scaled by bufferedLines/visibleRows (capped at 4x) beyond that.
func (s *SmoothScrollState) SetTarget(bufferedLines, visibleRows, baseSpeed int) {
	switch {
	case bufferedLines == 0:
		s.target = 0
	case visibleRows > 0 && bufferedLines > visibleRows:
		s.target = float64(baseSpeed) * math.Min(4, float64(bufferedLines)/float64(visibleRows))
	default:
		s.target = float64(baseSpeed)
	}
}

// Advance eases the velocity toward its target over dt seconds, then moves the
// position by the eased velocity.
func (s *SmoothScrollState) Advance(dt float64) {
	if dt <= 0 {
		return
	}
	s.velocity += (s.target - s.velocity) * (1 - math.Exp(-dt/smoothEaseTau))
	if s.target == 0 && s.velocity < 0.5 {
		s.velocity = 0
	}
	s.posPx += s.velocity * dt
}

// OffsetPx is the scroll position rounded down to whole pixels: the offset a
// frame is drawn at.
func (s *SmoothScrollState) OffsetPx() int {
	return int(s.posPx)
}

// SmoothFrame resolves the visible window for the smooth scroller: the lines
// covering the panel at its current position, and the negative sub-line pixel
// offset, exactly as ScrollFrame does for the plain scroller.
func SmoothFrame(s *SmoothScrollState, lines []string, layout Layout) (visible []string, offsetY int) {
	return scrollWindow(s.OffsetPx(), lines, layout)
}
