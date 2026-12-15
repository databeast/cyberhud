package source

import (
	"testing"
	"time"
)

func stubProbes(complete bool, stages []StageState, bootTime time.Duration) {
	ResetStateForTest()
	SetProbesForTest(
		func() string { return "multi-user.target" },
		func() string { return "basic.target" },
		func() bool { return complete },
		func() (int, int) { return 3, 8 },
	)
	SetStageProbesForTest(func() []StageState { return stages }, func() time.Duration { return bootTime })
}

func TestParseStageStatesMapsByIDNotOrder(t *testing.T) {
	out := "Id=basic.target\nActiveState=activating\n\n" +
		"Id=local-fs.target\nActiveState=active\n\n" +
		"Id=multi-user.target\nActiveState=inactive\n\n" +
		"Id=network.target\nActiveState=failed\n\n" +
		"Id=sysinit.target\nActiveState=active\n"
	got := parseStageStates(out)
	want := []StageState{StageDone, StageDone, StageActive, StageFailed, StagePending}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("stage %d (%s) = %v, want %v", i, ladder[i].Unit, got[i], want[i])
		}
	}
}

func TestParseLoadingTargetReadsUnitNotJobNumber(t *testing.T) {
	out := "  101 basic.target start waiting\n  102 multi-user.target start waiting\n"
	if got := parseLoadingTarget(out); got != "basic.target" {
		t.Errorf("got %q, want basic.target", got)
	}
	if got := parseLoadingTarget(""); got != "" {
		t.Errorf("no jobs: got %q", got)
	}
}

func TestParseBootTime(t *testing.T) {
	if got := parseBootTime("FinishTimestampMonotonic=12345678\n"); got != 12345678*time.Microsecond {
		t.Errorf("got %v", got)
	}
	if got := parseBootTime("FinishTimestampMonotonic=0\n"); got != 0 {
		t.Errorf("unfinished boot should be 0, got %v", got)
	}
	if got := parseBootTime("garbage"); got != 0 {
		t.Errorf("garbage should be 0, got %v", got)
	}
}

func TestStagesInProgressAndFailureOnlyWhenBootNotUp(t *testing.T) {
	stubProbes(false, []StageState{StageDone, StageDone, StageActive, StagePending, StagePending}, 0)
	snap := PollSnapshotAt(time.Unix(100, 0))
	if len(snap.Stages) != len(ladder) || snap.Stages[2].State != StageActive || snap.BootFailed {
		t.Fatalf("in-progress snapshot wrong: %+v", snap)
	}

	stubProbes(false, []StageState{StageDone, StageDone, StageFailed, StagePending, StagePending}, 0)
	if snap = PollSnapshotAt(time.Unix(100, 0)); !snap.BootFailed {
		t.Fatalf("failed ladder target without multi-user must be a boot failure: %+v", snap)
	}

	// A failed rung on a system that reached multi-user is not a boot failure.
	stubProbes(true, []StageState{StageDone, StageDone, StageFailed, StagePending, StageDone}, 9*time.Second)
	snap = PollSnapshotAt(time.Unix(100, 0))
	if snap.BootFailed {
		t.Fatalf("boot reached multi-user, must not report failure: %+v", snap)
	}
	for _, s := range snap.Stages {
		if s.State != StageDone {
			t.Fatalf("complete boot must show every rung done: %+v", snap.Stages)
		}
	}
	if snap.BootTime != 9*time.Second {
		t.Fatalf("BootTime = %v", snap.BootTime)
	}
}

func TestBootHandoffWaitsForHold(t *testing.T) {
	stubProbes(true, nil, time.Second)
	t0 := time.Unix(1000, 0)
	if BootHandoffDue(t0) {
		t.Fatal("handoff due at the instant boot completion was first seen")
	}
	if BootHandoffDue(t0.Add(BootHold - time.Millisecond)) {
		t.Fatal("handoff due before the hold elapsed")
	}
	if !BootHandoffDue(t0.Add(BootHold)) {
		t.Fatal("handoff not due after the hold elapsed")
	}
}

func TestBootHandoffNeverWhileBootFailed(t *testing.T) {
	stubProbes(false, []StageState{StageDone, StageFailed, StagePending, StagePending, StagePending}, 0)
	if BootHandoffDue(time.Unix(1, 0)) || BootHandoffDue(time.Unix(1000, 0)) {
		t.Fatal("must stay on the failure screen while multi-user is not reached")
	}
}
