package source

import (
	"errors"
	"sync"
	"testing"

	"github.com/databeast/cyberhud/runtime/host"
)

var errStation = errors.New("station failure")

func withStation(bss host.DBm, signal host.DBm, bitrate int) host.WifiLink {
	return host.WifiLink{Interface: "wlan0", BSSSignal: bss, Station: &host.WifiStation{Signal: signal, TxBitrate: bitrate}}
}

func noStation(bss host.DBm) host.WifiLink {
	return host.WifiLink{Interface: "wlan0", BSSSignal: bss, StationErr: errStation}
}

// The station's reading is used until the driver fails to give one; from
// then on, for the rest of the session, the BSS signal is.
func TestSignalInfoStationAndStickyFallback(t *testing.T) {
	var g Gatherer
	signal, speed, unavailable := g.signalInfo(withStation(-72, -47, 54000000))
	if signal != -47 || speed != 54 || unavailable {
		t.Fatalf("station signal = %d, speed = %d, unavailable = %t", signal, speed, unavailable)
	}
	signal, speed, unavailable = g.signalInfo(noStation(-72))
	if signal != -72 || speed != 0 || unavailable {
		t.Fatalf("fallback signal = %d, speed = %d, unavailable = %t", signal, speed, unavailable)
	}
	signal, speed, unavailable = g.signalInfo(withStation(-61, -47, 54000000))
	if signal != -61 || speed != 0 || unavailable {
		t.Fatalf("sticky fallback signal = %d, speed = %d, unavailable = %t", signal, speed, unavailable)
	}

	g.Reset()
	if signal, _, _ = g.signalInfo(withStation(-61, -47, 54000000)); signal != -47 {
		t.Fatalf("signal after reset = %d, want the station's -47", signal)
	}
}

func TestSignalInfoEmptyAndMissingBSSSignal(t *testing.T) {
	var g Gatherer
	signal, speed, unavailable := g.signalInfo(noStation(0))
	if signal != -100 || speed != 0 || !unavailable {
		t.Fatalf("missing BSS signal = %d, speed = %d, unavailable = %t", signal, speed, unavailable)
	}
	signal, _, unavailable = g.signalInfo(noStation(-80))
	if signal != -80 || unavailable {
		t.Fatalf("recovered BSS signal = %d, unavailable = %t", signal, unavailable)
	}
}

// Concurrent callers on a failing station all fall back to the BSS signal.
func TestSignalInfoConcurrentFailure(t *testing.T) {
	var g Gatherer
	var wg sync.WaitGroup
	got := make([]int, 10)
	for i := range got {
		wg.Add(1)
		go func() {
			defer wg.Done()
			got[i], _, _ = g.signalInfo(noStation(-70))
		}()
	}
	wg.Wait()
	for i, s := range got {
		if s != -70 {
			t.Fatalf("caller %d signal = %d, want -70", i, s)
		}
	}
}
