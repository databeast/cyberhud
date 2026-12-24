package source

import (
	"fmt"

	"github.com/databeast/cyberhud/runtime/host"
)

// LED is one indicator on the dashboard's LED row: a 3-letter label and the
// severity of the channel it stands for.
type LED struct {
	Label    string
	Severity host.Severity
}

// ledLabels maps the health channels the dashboard shows to their LED labels,
// in the order the LEDs appear. The labels are this mode's presentation (three
// letters so the row stays narrow), not part of the host's channel names. A
// channel host reports that is not listed here has no LED.
var ledLabels = []struct {
	channel host.Channel
	label   string
}{
	{host.ChannelPwr, "PWR"},
	{host.ChannelCPU, "CPU"},
	{host.ChannelMem, "MEM"},
	{host.ChannelNet, "NET"},
	{host.ChannelTemp, "HOT"},
}

// LEDsFor returns one LED per channel the health roll-up measured on this
// machine, in display order. A measured channel that is not degraded is OK; a
// channel that was not measured gets no LED.
func LEDsFor(h host.Health) []LED {
	checked := make(map[host.Channel]bool, len(h.Checked))
	for _, c := range h.Checked {
		checked[c] = true
	}
	var out []LED
	for _, l := range ledLabels {
		if checked[l.channel] {
			out = append(out, LED{Label: l.label, Severity: h.Degrades(l.channel)})
		}
	}
	return out
}

// UILabel is the note appended to the address row saying where the web control
// UI is: "(UI: 8080)", the port to connect to at that address, when it listens
// beyond this machine, or "(UI: local)" when it listens on loopback (the
// packaged default), so a user who cannot connect sees why. With no address
// there is nothing to point at and the note is empty. The text is ASCII, as
// the bitmap fonts require.
func UILabel(hasIP bool, port host.Port, lan bool) string {
	switch {
	case !hasIP:
		return ""
	case !lan:
		return "(UI: local)"
	default:
		return fmt.Sprintf("(UI: %d)", port)
	}
}
