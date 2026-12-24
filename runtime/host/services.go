package host

import (
	"fmt"
	"os/exec"
	"sort"
	"strings"
)

// Unit is a systemd unit name, such as "ssh" or "cyberhudweb.service". A name
// without a suffix is a service, as systemctl reads it.
type Unit string

// Valid reports whether u is a plausible unit name: non-empty, not starting
// with '-' (which systemctl would read as an option), and only the characters
// systemd allows in unit names.
func (u Unit) Valid() bool {
	s := string(u)
	if s == "" || len(s) > 255 || s[0] == '-' {
		return false
	}
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9':
		case strings.ContainsRune(":-_.@\\", r):
		default:
			return false
		}
	}
	return true
}

// UnitState is a unit's ActiveState as systemd reports it: active, inactive,
// failed, activating, deactivating, reloading, or Unknown when it could not
// be read.
type UnitState string

// The unit states the services page tells apart.
const (
	UnitActive   UnitState = "active"
	UnitInactive UnitState = "inactive"
	UnitFailed   UnitState = "failed"
	UnitUnknown  UnitState = "unknown"
)

// Running reports whether the unit is up or on its way up.
func (s UnitState) Running() bool {
	return s == UnitActive || s == "activating" || s == "reloading"
}

// ServiceAction is a change to a unit's state.
type ServiceAction string

// The service actions.
const (
	ServiceStart   ServiceAction = "start"
	ServiceStop    ServiceAction = "stop"
	ServiceRestart ServiceAction = "restart"
)

// Valid reports whether a is one of the service actions.
func (a ServiceAction) Valid() bool {
	switch a {
	case ServiceStart, ServiceStop, ServiceRestart:
		return true
	}
	return false
}

// UnitStatus is one loaded unit and its state.
type UnitStatus struct {
	Unit  Unit
	State UnitState
}

// Services lists every service unit systemd has loaded, running or not, sorted
// by name, with its ActiveState, in one systemctl call. Units systemd lists
// but could not load (not-found, masked, bad-setting) are left out: nothing
// can be done with them. It is empty when systemctl cannot run.
func Services() []UnitStatus {
	text, err := systemctlRun("list-units", "--type=service", "--all", "--plain", "--no-legend", "--no-pager")
	if err != nil && text == "" {
		return nil
	}
	return parseServiceList(text)
}

// parseServiceList reads `systemctl list-units --plain --no-legend` output:
// one unit per line, as UNIT LOAD ACTIVE SUB DESCRIPTION.
func parseServiceList(text string) []UnitStatus {
	var out []UnitStatus
	for _, line := range strings.Split(text, "\n") {
		f := strings.Fields(line)
		if len(f) < 3 || f[1] != "loaded" {
			continue
		}
		u := Unit(f[0])
		if !u.Valid() {
			continue
		}
		out = append(out, UnitStatus{Unit: u, State: UnitState(f[2])})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Unit < out[j].Unit })
	return out
}

// ControlUnit starts, stops or restarts a unit. It returns once systemd has
// done it, or with the reason it refused.
//
// The daemon runs as the unprivileged cyberhud account. systemctl hands the
// request to systemd, which allows it through the polkit rule the package
// installs when the admin allows it at install time
// (polkit/50-cyberhud-services.rules).
func ControlUnit(u Unit, a ServiceAction) error {
	if !u.Valid() {
		return fmt.Errorf("host: invalid unit name %q", u)
	}
	if !a.Valid() {
		return fmt.Errorf("host: unknown service action %q", a)
	}
	if out, err := systemctlRun(string(a), "--no-ask-password", "--", string(u)); err != nil {
		if msg := strings.TrimSpace(out); msg != "" {
			return fmt.Errorf("host: systemctl %s %s: %v: %s", a, u, err, msg)
		}
		return fmt.Errorf("host: systemctl %s %s: %v", a, u, err)
	}
	return nil
}

// systemctlRun runs systemctl with args and returns its combined output.
// Tests replace it so no test touches the units of the machine it runs on.
var systemctlRun = func(args ...string) (string, error) {
	out, err := exec.Command("systemctl", args...).CombinedOutput()
	return string(out), err
}
