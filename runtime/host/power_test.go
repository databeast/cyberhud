package host

import (
	"errors"
	"strings"
	"testing"
)

// SetPowerExecForTest replaces the systemctl call Power makes and returns a
// function that restores it.
func SetPowerExecForTest(f func(verb string) (string, error)) (restore func()) {
	prev := powerExec
	powerExec = f
	return func() { powerExec = prev }
}

func TestPowerRunsTheMatchingSystemctlVerb(t *testing.T) {
	var got []string
	defer SetPowerExecForTest(func(verb string) (string, error) {
		got = append(got, verb)
		return "", nil
	})()
	for _, a := range []PowerAction{Reboot, Halt, PowerOff} {
		if err := Power(a); err != nil {
			t.Fatalf("Power(%s) = %v", a, err)
		}
	}
	if want := "reboot,halt,poweroff"; strings.Join(got, ",") != want {
		t.Errorf("systemctl verbs = %v, want %s", got, want)
	}
}

func TestPowerRejectsUnknownActions(t *testing.T) {
	defer SetPowerExecForTest(func(string) (string, error) {
		t.Fatal("systemctl must not run for an unknown action")
		return "", nil
	})()
	if err := Power("suspend"); err == nil {
		t.Error("Power(suspend) = nil, want an error")
	}
}

func TestPowerReportsSystemctlFailure(t *testing.T) {
	defer SetPowerExecForTest(func(string) (string, error) {
		return "Access denied\n", errors.New("exit status 1")
	})()
	err := Power(Reboot)
	if err == nil || !strings.Contains(err.Error(), "Access denied") {
		t.Errorf("Power(reboot) = %v, want the systemctl message", err)
	}
}
