package host

import (
	"strings"
	"testing"
)

func setSystemctlForTest(t *testing.T, f func(args ...string) (string, error)) {
	t.Helper()
	prev := systemctlRun
	systemctlRun = f
	t.Cleanup(func() { systemctlRun = prev })
}

func TestUnitValid(t *testing.T) {
	for _, u := range []Unit{"ssh", "cyberhudweb.service", "getty@tty1.service", "dev-sda1.mount"} {
		if !u.Valid() {
			t.Errorf("%q should be valid", u)
		}
	}
	for _, u := range []Unit{"", "-H", "a b", "x;rm", "a/b", "$(id)"} {
		if u.Valid() {
			t.Errorf("%q should be invalid", u)
		}
	}
}

func TestServicesListsLoadedServicesSortedByName(t *testing.T) {
	setSystemctlForTest(t, func(args ...string) (string, error) {
		return "ssh.service                loaded    active   running OpenBSD Secure Shell server\n" +
			"cyberhudweb.service        loaded    inactive dead    CyberHUD web control UI\n" +
			"docker.service             loaded    failed   failed  Docker Application Container Engine\n" +
			"gone.service               not-found inactive dead    gone.service\n" +
			"\n", nil
	})
	got := Services()
	want := []UnitStatus{
		{Unit: "cyberhudweb.service", State: UnitInactive},
		{Unit: "docker.service", State: UnitFailed},
		{Unit: "ssh.service", State: UnitActive},
	}
	if len(got) != len(want) {
		t.Fatalf("Services() = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("Services()[%d] = %v, want %v", i, got[i], want[i])
		}
	}
}

func TestControlUnitRunsTheVerbAfterTheOptions(t *testing.T) {
	var got []string
	setSystemctlForTest(t, func(args ...string) (string, error) {
		got = args
		return "", nil
	})
	if err := ControlUnit("ssh", ServiceRestart); err != nil {
		t.Fatal(err)
	}
	if want := "restart --no-ask-password -- ssh"; strings.Join(got, " ") != want {
		t.Errorf("systemctl args = %v, want %s", got, want)
	}
}

func TestControlUnitRejectsBadInput(t *testing.T) {
	setSystemctlForTest(t, func(...string) (string, error) {
		t.Fatal("systemctl must not run for bad input")
		return "", nil
	})
	if err := ControlUnit("-H", ServiceStart); err == nil {
		t.Error("ControlUnit(-H) = nil, want an error")
	}
	if err := ControlUnit("ssh", "mask"); err == nil {
		t.Error("ControlUnit(mask) = nil, want an error")
	}
}
