package menu_test

import (
	"image"
	"slices"
	"testing"
	"time"

	"github.com/databeast/cyberhud/display/action"
	"github.com/databeast/cyberhud/display/frameclock"
	"github.com/databeast/cyberhud/display/modeapi"
	"github.com/databeast/cyberhud/display/surface/textlayout"
	"github.com/databeast/cyberhud/displaymodes/menu"
	"github.com/databeast/cyberhud/displaymodes/menu/source"
	"github.com/databeast/cyberhud/runtime/host"
)

// powerMenu is a menu instance on the power page with its host power call
// recorded rather than run, and a manual region clock.
type powerMenu struct {
	t     *testing.T
	inst  modeapi.ModeInstance
	clock *frameclock.Clock
	ran   []host.PowerAction
}

func newPowerMenu(t *testing.T) *powerMenu {
	t.Helper()
	pm := &powerMenu{t: t, clock: frameclock.NewManual(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC))}
	restore := menu.SetPowerForTest(func(a host.PowerAction) error {
		pm.ran = append(pm.ran, a)
		return nil
	})
	t.Cleanup(restore)
	t.Cleanup(func() { menu.SetPolicy(menu.DefaultPolicy()) })
	menu.SetPolicy(menu.Policy{Substyle: source.PowerSubstyle})
	pm.inst = menu.NewInstanceForTest(modeapi.Env{
		Region: "main",
		Hints:  textlayout.DefaultTextHints(image.Rect(0, 0, 240, 240)),
		Clock:  pm.clock,
	})
	pm.frame(0)
	return pm
}

// frame advances the clock by d and renders a frame.
func (pm *powerMenu) frame(d time.Duration) []string {
	pm.clock.Advance(d)
	pm.clock.BeginFrame()
	vd := pm.inst.BuildView()
	out := make([]string, len(vd.Text.Rows))
	for i, r := range vd.Text.Rows {
		out[i] = r.Text
	}
	return out
}

func (pm *powerMenu) press(id action.ID) { pm.inst.(modeapi.Actor).Invoke(id) }

func TestPowerEntryNeedsAConfirmingPress(t *testing.T) {
	pm := newPowerMenu(t)
	pm.press("select")
	rows := pm.frame(time.Second)
	if len(pm.ran) != 0 {
		t.Fatalf("first press ran %v, want nothing until confirmed", pm.ran)
	}
	if rows[0] != "Reboot? Select again" {
		t.Errorf("armed row = %q, want the confirmation prompt", rows[0])
	}
	pm.press("select")
	if len(pm.ran) != 1 || pm.ran[0] != host.Reboot {
		t.Errorf("confirming press ran %v, want [reboot]", pm.ran)
	}
}

func TestPowerConfirmationExpires(t *testing.T) {
	pm := newPowerMenu(t)
	pm.press("select")
	rows := pm.frame(6 * time.Second)
	if rows[0] != "Reboot" {
		t.Errorf("row after the window = %q, want the plain label", rows[0])
	}
	pm.press("select")
	if len(pm.ran) != 0 {
		t.Errorf("press after the window ran %v, want it to arm again", pm.ran)
	}
}

func TestMovingTheSelectionDisarms(t *testing.T) {
	pm := newPowerMenu(t)
	pm.press("select")
	pm.press("next_row")
	pm.frame(0)
	pm.press("prev_row")
	pm.frame(0)
	pm.press("select")
	if len(pm.ran) != 0 {
		t.Errorf("press after moving away and back ran %v, want it to arm again", pm.ran)
	}
}

func TestPowerFailureIsShown(t *testing.T) {
	pm := newPowerMenu(t)
	menu.SetPowerForTest(func(host.PowerAction) error { return errTest })
	pm.press("next_row")
	pm.frame(0)
	pm.press("select")
	pm.press("select")
	if rows := pm.frame(0); rows[1] != "Halt failed" {
		t.Errorf("row after a failed halt = %q, want the failure", rows[1])
	}
}

func TestNextStyleStepsThroughEveryPage(t *testing.T) {
	pm := newPowerMenu(t)
	for _, want := range []string{source.ServicesSubstyle, "", source.PowerSubstyle} {
		pm.press("next_style")
		if got := menu.GetPolicy().Substyle; got != want {
			t.Fatalf("next style = %q, want %q", got, want)
		}
	}
}

// servicesMenu is newPowerMenu on the services page, with its systemctl
// calls recorded rather than run.
func servicesMenu(t *testing.T) (*powerMenu, *[]string) {
	t.Helper()
	pm := newPowerMenu(t)
	var calls []string
	t.Cleanup(menu.SetServiceForTest(func(u host.Unit, a host.ServiceAction) error {
		calls = append(calls, string(a)+" "+string(u))
		return nil
	}))
	menu.SetPolicy(menu.Policy{Substyle: source.ServicesSubstyle})
	menu.ReadServicesForTest(pm.inst)
	pm.frame(0)
	return pm, &calls
}

func TestServicesPageShowsEachUnitsState(t *testing.T) {
	pm, _ := servicesMenu(t)
	rows := pm.frame(0)
	want := []string{"cyberhudweb: running", "ssh: stopped"}
	if !slices.Equal(rows, want) {
		t.Errorf("services rows = %q, want %q", rows, want)
	}
}

func TestSelectingAUnitOpensItsActions(t *testing.T) {
	pm, _ := servicesMenu(t)
	pm.press("select")
	if rows := pm.frame(0); !slices.Equal(rows, []string{"Stop cyberhudweb", "Restart cyberhudweb", "Back"}) {
		t.Errorf("running unit's actions = %q", rows)
	}
	pm.press("next_row")
	pm.press("next_row")
	pm.frame(0)
	pm.press("select") // Back
	pm.press("next_row")
	pm.frame(0)
	pm.press("select")
	if rows := pm.frame(0); !slices.Equal(rows, []string{"Start ssh", "Back"}) {
		t.Errorf("stopped unit's actions = %q", rows)
	}
}

func TestUnitActionsRunAfterConfirmingAndReturnToTheUnit(t *testing.T) {
	pm, calls := servicesMenu(t)

	// cyberhudweb: Restart, confirmed.
	pm.press("select")
	pm.frame(0)
	pm.press("next_row")
	pm.frame(0)
	pm.press("select")
	if rows := pm.frame(0); rows[1] != "Restart cyberhudweb? Select again" {
		t.Errorf("armed restart = %q, want the restart prompt", rows[1])
	}
	pm.press("select")
	if rows := pm.frame(0); rows[0] != "cyberhudweb: running" {
		t.Errorf("after the restart, rows = %q, want the units list", rows)
	}

	// ssh: Start, confirmed; the cursor returns to ssh.
	pm.press("next_row")
	pm.frame(0)
	pm.press("select")
	pm.frame(0)
	pm.press("select")
	pm.press("select")
	pm.frame(0)
	pm.press("select") // on ssh again: its actions open
	if rows := pm.frame(0); rows[0] != "Start ssh" {
		t.Errorf("after starting ssh the cursor left it: rows %q", rows)
	}

	want := []string{"restart cyberhudweb.service", "start ssh.service"}
	if !slices.Equal(*calls, want) {
		t.Errorf("systemctl calls = %v, want %v", *calls, want)
	}
}

type testErr struct{}

func (testErr) Error() string { return "denied" }

var errTest error = testErr{}
