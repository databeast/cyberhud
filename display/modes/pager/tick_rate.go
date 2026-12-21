package pager

import "time"

// tickProvider implements modeapi.TickRateProvider for the pager mode.
// It returns a fixed 33ms interval (~30fps) for smooth scroll animation.
type tickProvider struct{}

// PreferredTickInterval returns 33ms (~30fps).
func (tickProvider) PreferredTickInterval() time.Duration {
	return 33 * time.Millisecond
}
