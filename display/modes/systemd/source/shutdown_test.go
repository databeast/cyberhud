package source

import (
	"testing"
	"time"
)

func TestParseShutdownJobs(t *testing.T) {
	cases := []struct {
		name string
		out  string
		want ShutdownKind
	}{
		{"none", "", ShutdownNone},
		{"unrelated", "  101 multi-user.target start waiting\n  102 foo.service start running\n", ShutdownNone},
		{"reboot", "  101 reboot.target start waiting\n  102 systemd-reboot.service start running\n", ShutdownReboot},
		{"kexec", "  7 kexec.target start waiting\n", ShutdownReboot},
		{"soft-reboot", "  7 soft-reboot.target start waiting\n", ShutdownReboot},
		{"poweroff", "  9 poweroff.target start waiting\n", ShutdownPoweroff},
		{"halt", "  9 halt.target start running\n", ShutdownHalt},
		{"stop job is not a shutdown", "  9 reboot.target stop waiting\n", ShutdownNone},
	}
	for _, c := range cases {
		if got := parseShutdownJobs(c.out); got != c.want {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}

func TestPendingShutdownLatches(t *testing.T) {
	ResetStateForTest()
	t.Cleanup(func() { SetShutdownProbeForTest(nil) })
	reading := ShutdownNone
	SetShutdownProbeForTest(func() ShutdownKind { return reading })

	t0 := time.Unix(1000, 0)
	if got := PendingShutdown(t0); got != ShutdownNone {
		t.Fatalf("no job queued: got %v", got)
	}
	reading = ShutdownReboot
	if got := PendingShutdown(t0.Add(shutdownPollInterval / 2)); got != ShutdownNone {
		t.Fatalf("a reading inside the poll interval must be served from cache, got %v", got)
	}
	if got := PendingShutdown(t0.Add(shutdownPollInterval)); got != ShutdownReboot {
		t.Fatalf("reboot job queued: got %v", got)
	}
	// systemctl failing as the manager goes down must not cancel the shutdown.
	reading = ShutdownNone
	if got := PendingShutdown(t0.Add(10 * time.Second)); got != ShutdownReboot {
		t.Fatalf("shutdown must stay latched, got %v", got)
	}
}

func TestShutdownSnapshotReplacesLadder(t *testing.T) {
	stubProbes(false, []StageState{StageDone, StageDone, StageActive, StagePending, StagePending}, 0)
	SetShutdownProbeForTest(func() ShutdownKind { return ShutdownPoweroff })
	t.Cleanup(func() { SetShutdownProbeForTest(nil) })

	snap := PollSnapshotAt(time.Unix(100, 0))
	if snap.Shutdown != ShutdownPoweroff || snap.BootComplete || snap.BootFailed {
		t.Fatalf("shutdown snapshot flags wrong: %+v", snap)
	}
	if len(snap.Stages) != 1 || snap.Stages[0].Label != "shutting down..." || snap.Stages[0].State != StageActive {
		t.Fatalf("shutdown must show one active stage, got %+v", snap.Stages)
	}
	if BootHandoffDue(time.Unix(1000, 0)) {
		t.Fatal("a shutting-down host must not hand the region off")
	}
}
