package clock

import (
	"time"

	"github.com/databeast/cyberhud/display/modes/clock/source"
	"github.com/databeast/cyberhud/display/style"

	"github.com/databeast/cyberhud/display/surface/textlayout"
)

// BuildView returns the clock mode view data as a complete style.ViewData,
// including Title, Hint, and Static fields. Dispatch is performed through
// the clockRegistry: lookup the active style by name, fall back to the
// default style if unregistered, and invoke Build.
//
// All visual output (border, LED, progress bar, sparkline, text) is produced
// by the style's Build() method. BuildView only handles style selection and
// chrome metadata.
func BuildView(now time.Time, hints textlayout.TextHints) style.ViewData {
	p := GetPolicy()
	data := BuildSnapshot(now)

	// Registry-based dispatch: sub-style → alias → fitness.
	res := style.ResolveStyle(clockRegistry, hints, "clock", p.Substyle)
	return res.Finish(res.Style.Build(source.ViewOf(data, p), res.Context(hints)))
}

func BuildSnapshot(now time.Time) source.ClockData {
	p := GetPolicy()
	t := source.ApplyTimezone(now, p.Timezone)
	data := source.BuildData(p)
	data.Now = now
	data.Time = source.FormatTime(now, p)
	data.Date = source.FormatDate(now, p)
	if p.ShowWeekday {
		data.Weekday = t.Weekday().String()
	} else {
		data.Weekday = ""
	}
	return data
}
