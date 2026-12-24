package source

import (
	"image/color"
	"time"
)

// View is what a clock style places: the formatted rows and the frame
// instant, with the policy already resolved into switches and colors.
type View struct {
	ClockData

	// Local is Now in the policy's timezone.
	Local time.Time

	// Accent is the foreground color; Colored reports whether the policy
	// asks for one at all (fgcolor is not "none").
	Accent  color.RGBA
	Colored bool

	// ShowDate and ShowWeekday are the policy's row switches. A row also
	// needs its text: Date and Weekday are empty when the policy hides them.
	ShowDate    bool
	ShowWeekday bool

	ShowSeconds bool
	TwelveHour  bool
	BlinkColon  bool
	ShowLED     bool
	ShowDaybar  bool
	SecondsBar  SecondsBar
}

// ViewOf resolves the policy for the clock reading data.
func ViewOf(data ClockData, p Policy) View {
	return View{
		ClockData:   data,
		Local:       ApplyTimezone(data.Now, p.Timezone),
		Accent:      p.FGColor.RGBA(),
		Colored:     p.FGColor != "none",
		ShowDate:    p.DateFormat != DateNone,
		ShowWeekday: p.ShowWeekday,
		ShowSeconds: p.ShowSeconds,
		TwelveHour:  p.TimeFormat == "12h",
		BlinkColon:  p.BlinkColon,
		ShowLED:     p.ShowLED,
		ShowDaybar:  p.ShowDaybar,
		SecondsBar:  p.SecondsBar,
	}
}
