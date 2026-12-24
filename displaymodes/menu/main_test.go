package menu_test

import (
	"os"
	"testing"

	"github.com/databeast/cyberhud/displaymodes/menu"
	"github.com/databeast/cyberhud/runtime/host"
)

// scriptedServices is what the services page lists in every test: the web UI
// running and SSH stopped, sorted by name as systemd's list is. No test reads
// the units of the machine it runs on, so snapshots are the same everywhere.
func scriptedServices() []host.UnitStatus {
	return []host.UnitStatus{
		{Unit: "cyberhudweb.service", State: host.UnitActive},
		{Unit: "ssh.service", State: host.UnitInactive},
	}
}

func TestMain(m *testing.M) {
	restore := menu.SetServicesForTest(scriptedServices)
	code := m.Run()
	restore()
	os.Exit(code)
}
