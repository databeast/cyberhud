package source

import "time"

// ClockData is the clock reading: the formatted time, date and weekday
// strings, and the raw time, which styles pass to appendClockWidgets for
// second-precision widget updates (LED blink, progress bar, sparkline). View
// embeds it and adds the policy's switches and colors.
type ClockData struct {
	Time    string    // Formatted time string (e.g., "14:30:05" or "2:30 PM")
	Date    string    // Formatted date string (e.g., "2024-01-15") or "" when DateFormat="none"
	Weekday string    // Day name (e.g., "Monday") or "" when ShowWeekday=false
	Now     time.Time // Raw time for widget helpers (LED, progress bar, sparkline)
}
