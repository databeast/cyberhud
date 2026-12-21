package textfmt

import (
	"fmt"
	"time"
)

// Uptime renders a duration as a compact uptime: "Nd Nh" from a day, "Nh Nm"
// from an hour, else "Nm". A negative duration is zero.
func Uptime(d time.Duration) string {
	d = max(d, 0)
	totalMinutes := int(d.Minutes())
	days := totalMinutes / (60 * 24)
	hours := (totalMinutes / 60) % 24
	minutes := totalMinutes % 60
	switch {
	case days >= 1:
		return fmt.Sprintf("%dd %dh", days, hours)
	case hours >= 1:
		return fmt.Sprintf("%dh %dm", hours, minutes)
	default:
		return fmt.Sprintf("%dm", minutes)
	}
}
