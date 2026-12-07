package source

import (
	"sync"
	"time"
)

// A process has one set of I2C buses, so it has one Scanner. Every region
// showing the stemma mode shares it: the first Acquire starts it, the last
// Release stops it, and the console reads it through Current. Between those
// two the scanner is never touched by one region without the others' consent.
//
// The daemon provides the bus names and scan interval once, at startup, with
// SetScannerConfig.
var shared struct {
	sync.Mutex
	buses    []string
	interval time.Duration

	scanner  *Scanner // the running scanner; nil while nothing holds it
	holders  int      // instances between Acquire and Release
	override *Scanner // a test's scanner, in place of a started one
}

// SetScannerConfig stores the I2C bus names and scan interval the shared
// scanner is created with. Call it from daemon init before any stemma
// instance is activated.
func SetScannerConfig(buses []string, interval time.Duration) {
	shared.Lock()
	defer shared.Unlock()
	shared.buses = append([]string(nil), buses...)
	shared.interval = interval
}

// Acquire registers one holder of the shared scanner and returns it, starting
// the scanner if this is the first holder. Every Acquire must be paired with
// one Release.
func Acquire() *Scanner {
	shared.Lock()
	defer shared.Unlock()
	shared.holders++
	if shared.override != nil {
		return shared.override
	}
	if shared.scanner == nil {
		s := New(shared.buses, shared.interval)
		s.Start()
		shared.scanner = s
	}
	return shared.scanner
}

// Release drops one holder and stops the scanner when the last holder leaves.
func Release() {
	shared.Lock()
	if shared.holders > 0 {
		shared.holders--
	}
	var stop *Scanner
	if shared.holders == 0 {
		stop = shared.scanner
		shared.scanner = nil
	}
	shared.Unlock()

	if stop != nil {
		stop.Stop()
	}
}

// Current returns the shared scanner, or nil while no stemma instance is
// active (the scanner only runs while the mode is on screen).
func Current() *Scanner {
	shared.Lock()
	defer shared.Unlock()
	if shared.override != nil {
		return shared.override
	}
	return shared.scanner
}

// SetScannerForTest makes s the shared scanner without starting it, so a test
// can show fixed devices without I2C hardware. It returns a function that puts
// the previous scanner back.
func SetScannerForTest(s *Scanner) (restore func()) {
	shared.Lock()
	prev := shared.override
	shared.override = s
	shared.Unlock()
	return func() {
		shared.Lock()
		shared.override = prev
		shared.Unlock()
	}
}
