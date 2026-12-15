package source

import (
	"strings"
	"sync"
	"time"
)

// ShutdownKind is the way the host is going down.
type ShutdownKind int

const (
	// ShutdownNone: no shutdown job is queued.
	ShutdownNone ShutdownKind = iota
	// ShutdownReboot: reboot, kexec or soft-reboot.
	ShutdownReboot
	// ShutdownPoweroff: power off.
	ShutdownPoweroff
	// ShutdownHalt: halt.
	ShutdownHalt
)

// Stage describes the shutdown as the single stage the ladder shows while it
// runs. It is always active: the host never comes back from it.
func (k ShutdownKind) Stage() Stage {
	switch k {
	case ShutdownReboot:
		return Stage{Unit: "reboot.target", Label: "rebooting...", Short: "reboot", State: StageActive}
	case ShutdownPoweroff:
		return Stage{Unit: "poweroff.target", Label: "shutting down...", Short: "off", State: StageActive}
	case ShutdownHalt:
		return Stage{Unit: "halt.target", Label: "halting...", Short: "halt", State: StageActive}
	}
	return Stage{}
}

// shutdownJobs maps the targets a shutdown request starts onto their kind.
var shutdownJobs = map[string]ShutdownKind{
	"reboot.target":      ShutdownReboot,
	"kexec.target":       ShutdownReboot,
	"soft-reboot.target": ShutdownReboot,
	"poweroff.target":    ShutdownPoweroff,
	"halt.target":        ShutdownHalt,
}

// shutdownPollInterval bounds how often PendingShutdown asks systemd. The
// runtime calls it from every region on every render tick.
const shutdownPollInterval = 500 * time.Millisecond

var shutdownState struct {
	sync.Mutex
	kind   ShutdownKind
	last   ShutdownKind
	lastAt time.Time
}

// PendingShutdown reports whether the host is rebooting, powering off or
// halting, as of the frame instant now. A zero now always asks systemd afresh.
//
// Once a shutdown has been seen it is latched: the host does not recover from
// one, and systemctl starts failing as the manager goes down, which must not
// read as the shutdown being cancelled.
func PendingShutdown(now time.Time) ShutdownKind {
	shutdownState.Lock()
	defer shutdownState.Unlock()
	if shutdownState.kind != ShutdownNone {
		return shutdownState.kind
	}
	if probes.shutdown == nil {
		return ShutdownNone
	}
	if !now.IsZero() && !shutdownState.lastAt.IsZero() {
		if age := now.Sub(shutdownState.lastAt); age >= 0 && age < shutdownPollInterval {
			return shutdownState.last
		}
	}
	k := probes.shutdown()
	shutdownState.last = k
	if !now.IsZero() {
		shutdownState.lastAt = now
	}
	shutdownState.kind = k
	return k
}

// queryShutdown reads the queued systemd jobs for a shutdown target.
func queryShutdown() ShutdownKind {
	out, err := systemctlExec("list-jobs", "--no-legend", "--no-pager")
	if err != nil {
		return ShutdownNone
	}
	return parseShutdownJobs(out)
}

// parseShutdownJobs finds a shutdown start job in `systemctl list-jobs
// --no-legend` output, whose lines read "JOB UNIT TYPE STATE".
func parseShutdownJobs(out string) ShutdownKind {
	for _, line := range strings.Split(out, "\n") {
		fields := strings.Fields(line)
		if len(fields) < 3 || fields[2] != "start" {
			continue
		}
		if k, ok := shutdownJobs[fields[1]]; ok {
			return k
		}
	}
	return ShutdownNone
}

// SetShutdownProbeForTest replaces the shutdown probe; nil disables probing.
func SetShutdownProbeForTest(fn func() ShutdownKind) {
	probes.shutdown = fn
	resetShutdownForTest()
}

func resetShutdownForTest() {
	shutdownState.Lock()
	shutdownState.kind, shutdownState.last, shutdownState.lastAt = ShutdownNone, ShutdownNone, time.Time{}
	shutdownState.Unlock()
}
