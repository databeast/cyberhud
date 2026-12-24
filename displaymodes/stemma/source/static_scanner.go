package source

import "fmt"

// NewStaticScanner constructs a scanner that never probes a bus, holding the
// given devices. Installed with UseScanner, it shows STEMMA data without I2C
// hardware (the snapshot tests).
func NewStaticScanner(devs ...*Device) *Scanner {
	s := &Scanner{
		devices: make(map[string]*Device, len(devs)),
		stopCh:  make(chan struct{}),
	}
	for _, d := range devs {
		if d == nil {
			continue
		}
		cp := *d
		if cp.Bus == "" {
			cp.Bus = "(no bus)"
		}
		s.devices[fmt.Sprintf("%s:0x%02X", cp.Bus, cp.Addr)] = &cp
	}
	return s
}

// Record records one scan of a bus as if the scanner had probed it and
// found exactly the given addresses: devices seen before come and go, and new
// ones appear named from the known-device table. It scripts hot-plugging on a
// static scanner.
func (s *Scanner) Record(busName string, found ...uint16) {
	s.commit(busName, found)
}
