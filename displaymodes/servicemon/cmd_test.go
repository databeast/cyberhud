package servicemon

import (
	"strings"
	"testing"

	"github.com/databeast/cyberhud/display/catalog"
	"github.com/databeast/cyberhud/displaymodes/servicemon/source"
)

// command runs the servicemon console verb the way the console does.
func command(t *testing.T, args ...string) string {
	t.Helper()
	cmd, ok := catalog.Command(modeID)
	if !ok {
		t.Fatal("servicemon command not registered")
	}
	return cmd.Handle(args)
}

func TestCommandSetsThePortListAndKeys(t *testing.T) {
	t.Cleanup(ResetPolicy)
	if resp := command(t); !strings.HasPrefix(resp, "OK servicemon") {
		t.Fatalf("query = %q, want OK prefix", resp)
	}
	resp := command(t, "ports=ssh=tcp/22,80,dns=udp/53", "sort=down-first", "show_proto=false", "poll_s=10", "sweep=false")
	if !strings.HasPrefix(resp, "OK") {
		t.Fatalf("set = %q", resp)
	}
	got := policy.Get()
	if got.Ports != "ssh=tcp/22,80,dns=udp/53" || got.Sort != source.SortDownFirst || got.ShowProto || got.Poll.Seconds() != 10 || got.Effects.Sweep() {
		t.Fatalf("policy = %+v", got)
	}
	if n := len(got.Specs()); n != 3 {
		t.Fatalf("the list has %d ports, want 3", n)
	}
}

func TestCommandRejectsBadValues(t *testing.T) {
	t.Cleanup(ResetPolicy)
	for _, arg := range []string{"ports=", "ports=tcp/0", "ports=a b=tcp/1", "ports=tcp/22,22", "sort=random", "poll_s=0", "color_accent=cyan", "bogus=1"} {
		if resp := command(t, arg); !strings.HasPrefix(resp, "ERR") {
			t.Errorf("%s = %q, want ERR prefix", arg, resp)
		}
	}
	if got := policy.Get(); got.Ports != source.DefaultPorts {
		t.Fatalf("a rejected command changed the list to %q", got.Ports)
	}
}

func TestPolicySurvivesSnapshotAndRestore(t *testing.T) {
	t.Cleanup(ResetPolicy)
	command(t, "ports=ssh=tcp/22,udp/53", "loopback_counts_as_up=true")
	saver := catalog.Snapshotter(modeID)
	if saver == nil {
		t.Fatal("no snapshotter registered")
	}
	snap := saver.SnapshotPolicy()
	ResetPolicy()
	if policy.Get().LoopbackUp {
		t.Fatal("reset left loopback_counts_as_up on")
	}
	if err := saver.RestorePolicy(snap); err != nil {
		t.Fatal(err)
	}
	if got := policy.Get(); got.Ports != "ssh=tcp/22,udp/53" || !got.LoopbackUp {
		t.Fatalf("restored policy = %+v", got)
	}
}
