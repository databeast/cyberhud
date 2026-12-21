package source

import (
	"fmt"
	"os"

	"github.com/databeast/cyberhud/runtime/host"
)

// signalInfo is the link's signal and transmit speed. The station's own
// reading is preferred; once the driver fails to give one, the scan's BSS
// signal is used for the rest of the mode session.
func (g *Gatherer) signalInfo(l host.WifiLink) (signalDBm, linkSpeedMbps int, unavailable bool) {
	g.mu.Lock()
	defer g.mu.Unlock()

	if !g.useBSSSignal {
		if l.Station != nil {
			return int(l.Station.Signal), l.Station.TxBitrate / 1_000_000, false
		}
		fmt.Fprintf(os.Stderr, "wifi: no station info for %s (%v); using BSS signal for this mode session\n", l.Interface, l.StationErr)
		g.useBSSSignal = true
	}

	if l.BSSSignal >= 0 {
		if !g.missingSignalLogged {
			fmt.Fprintf(os.Stderr, "wifi: BSS signal unavailable for %s\n", l.Interface)
			g.missingSignalLogged = true
		}
		return -100, 0, true
	}
	g.missingSignalLogged = false
	return int(l.BSSSignal), 0, false
}
