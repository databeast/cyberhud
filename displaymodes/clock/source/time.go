package source

import (
	"strings"
	"time"

	"github.com/databeast/cyberhud/runtime/host"
)

// ApplyTimezone converts now to the specified IANA timezone.
// Returns now unchanged for "", "local", or if the timezone cannot be loaded.
func ApplyTimezone(now time.Time, tz string) time.Time {
	if tz == "" || tz == "local" {
		return now
	}
	loc, err := time.LoadLocation(tz)
	if err != nil {
		return now
	}
	return now.In(loc)
}

// FormatDate applies the configured timezone and returns the date in the
// configured format. Returns "" when DateFormat is "none".
func FormatDate(now time.Time, p Policy) string {
	t := ApplyTimezone(now, p.Timezone)
	switch p.DateFormat {
	case "DD-MM-YYYY":
		return t.Format("02-01-2006")
	case "MM-DD-YYYY":
		return t.Format("01-02-2006")
	case "none":
		return ""
	default: // "YYYY-MM-DD"
		return t.Format("2006-01-02")
	}
}

// FormatTime formats the current time according to the policy's TimeFormat,
// ShowSeconds, Timezone, and BlinkColon settings.
func FormatTime(now time.Time, p Policy) string {
	t := ApplyTimezone(now, p.Timezone)
	sec := t.Second()

	var timeStr string
	switch p.TimeFormat {
	case "12h":
		if p.ShowSeconds {
			timeStr = t.Format("3:04:05 PM")
		} else {
			timeStr = t.Format("3:04 PM")
		}
	default: // "24h"
		if p.ShowSeconds {
			timeStr = t.Format("15:04:05")
		} else {
			timeStr = t.Format("15:04")
		}
	}

	if p.BlinkColon && sec%2 == 1 {
		timeStr = replaceColons(timeStr, ' ')
	}

	return timeStr
}

// replaceColons replaces all colon characters in s with the given rune.
// In Go's time format output, colons only appear as HH:MM and MM:SS separators,
// so replacing all ':' characters is safe.
func replaceColons(s string, replacement rune) string {
	return strings.ReplaceAll(s, ":", string(replacement))
}

// TimezoneValidator validates a timezone string. Accepts "local" as a special
// case; otherwise requires a valid IANA timezone identifier.
func TimezoneValidator(value string) string {
	v := strings.TrimSpace(value)
	if strings.ToLower(v) == "local" {
		return ""
	}
	_, err := time.LoadLocation(v)
	if err != nil {
		return "must be a valid IANA timezone identifier or \"local\""
	}
	return ""
}

// BuildData reads the host's current time and returns the clock's data for
// policy p: the formatted time, date and weekday strings that BuildView
// consumes, with the policy's timezone applied and the weekday included only
// when the policy shows it.
func BuildData(p Policy) ClockData {
	now := host.Now()
	t := ApplyTimezone(now, p.Timezone)

	var weekday string
	if p.ShowWeekday {
		weekday = t.Weekday().String()
	}

	return ClockData{
		Time:    FormatTime(now, p),
		Date:    FormatDate(now, p),
		Weekday: weekday,
		Now:     now,
	}
}
