package host

import (
	"fmt"
	"os/exec"
	"strings"
)

// PowerAction is a host power state change.
type PowerAction string

// The power actions.
const (
	Reboot   PowerAction = "reboot"
	Halt     PowerAction = "halt"
	PowerOff PowerAction = "poweroff"
)

// Valid reports whether a is one of the power actions.
func (a PowerAction) Valid() bool {
	switch a {
	case Reboot, Halt, PowerOff:
		return true
	}
	return false
}

// Power asks systemd to reboot, halt or power off the host. It returns once
// systemd has queued the job, or with the reason it refused.
//
// The daemon runs as the unprivileged cyberhud account. systemctl hands the
// request to logind, which allows it through the polkit rule the package
// installs when the admin allows it at install time (polkit/50-cyberhud-power.rules,
// installed as /etc/polkit-1/rules.d/50-cyberhud-power.rules).
func Power(a PowerAction) error {
	if !a.Valid() {
		return fmt.Errorf("host: unknown power action %q", a)
	}
	if out, err := powerExec(string(a)); err != nil {
		if msg := strings.TrimSpace(out); msg != "" {
			return fmt.Errorf("host: systemctl %s: %v: %s", a, err, msg)
		}
		return fmt.Errorf("host: systemctl %s: %v", a, err)
	}
	return nil
}

// powerExec runs `systemctl <verb>` and returns its combined output. Tests
// replace it so no test can reboot the machine it runs on.
var powerExec = func(verb string) (string, error) {
	out, err := exec.Command("systemctl", verb, "--no-ask-password").CombinedOutput()
	return string(out), err
}
