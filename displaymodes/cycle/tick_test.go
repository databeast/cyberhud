package cycle

import (
	"errors"
	"testing"
	"time"

	"github.com/databeast/cyberhud/display/frameclock"
	"github.com/databeast/cyberhud/display/modeapi"

	// The scene commands and the saved form accept only modes the catalog
	// knows.
	_ "github.com/databeast/cyberhud/displaymodes/clock"
	_ "github.com/databeast/cyberhud/displaymodes/thermal"
)

// fakeControl is a runtime.ModeControl over regions that each may show every
// mode in modes, unless allowed gives the region its own list.
type fakeControl struct {
	modes   []modeapi.ModeID
	allowed map[int][]modeapi.ModeID
	cur     map[int]modeapi.ModeID
	seq     map[int]modeapi.Sequencer
}

func newFakeControl(start map[int]modeapi.ModeID, modes ...modeapi.ModeID) *fakeControl {
	return &fakeControl{modes: modes, cur: start, seq: map[int]modeapi.Sequencer{}}
}

func (c *fakeControl) Modes(region int) ([]modeapi.ModeID, bool) {
	_, ok := c.cur[region]
	if own, has := c.allowed[region]; has {
		return own, ok
	}
	return c.modes, ok
}

func (c *fakeControl) Sequencer(region int) modeapi.Sequencer { return c.seq[region] }

func (c *fakeControl) Follow(region int, s modeapi.Sequencer) { c.seq[region] = s }

// shows is the modes the regions show, in region order.
func (c *fakeControl) shows(regions ...int) []modeapi.ModeID {
	out := make([]modeapi.ModeID, len(regions))
	for i, r := range regions {
		out[i] = c.cur[r]
	}
	return out
}

func sameModes(got, want []modeapi.ModeID) bool {
	if len(got) != len(want) {
		return false
	}
	for i := range got {
		if got[i] != want[i] {
			return false
		}
	}
	return true
}

// expectPages ticks the rotation through the interval once per page and checks
// the regions show each page in turn.
func expectPages(t *testing.T, rt *rotation, clock *frameclock.Clock, ctl *fakeControl, regions []int, interval time.Duration, pages [][]modeapi.ModeID) {
	t.Helper()
	for i, want := range pages {
		if i > 0 {
			clock.Advance(interval)
		}
		rt.Tick(clock.Now())
		if got := ctl.shows(regions...); !sameModes(got, want) {
			t.Fatalf("page %d: regions %v show %v, want %v", i, regions, got, want)
		}
	}
}

func (c *fakeControl) Current(region int) modeapi.ModeID { return c.cur[region] }

func (c *fakeControl) Set(region int, mode modeapi.ModeID) error {
	if _, ok := c.cur[region]; !ok {
		return errors.New("no such region")
	}
	c.cur[region] = mode
	return nil
}

// rig installs policy and control for one test and returns a rotation on
// region self, with the manual clock that drives it.
func rig(t *testing.T, p Policy, ctl *fakeControl, self int) (*rotation, *frameclock.Clock) {
	t.Helper()
	prevPolicy, prevControl := GetPolicy(), getControl()
	t.Cleanup(func() {
		SetPolicy(prevPolicy)
		WireControl(prevControl)
	})
	WireControl(ctl)
	SetPolicy(p)
	clock := frameclock.NewManual(time.Date(2024, 1, 15, 12, 0, 0, 0, time.UTC))
	return newRotation(modeapi.Env{Clock: clock, Region: "r", Peers: func() []modeapi.RegionInfo {
		peers := make([]modeapi.RegionInfo, self+1)
		peers[self] = modeapi.RegionInfo{Name: "r"}
		return peers
	}}), clock
}

// TestRotationPagesThroughOneLoop checks two regions share one loop of four
// modes and show it a page at a time: 1-2, then 3-4, then 1-2 again. The
// region the cycle runs on takes the first mode of each page though the policy
// lists only region 1, and nothing moves before the interval elapses on the
// region clock.
func TestRotationPagesThroughOneLoop(t *testing.T) {
	ctl := newFakeControl(map[int]modeapi.ModeID{0: "cycle", 1: "x"}, "m1", "m2", "m3", "m4")
	rt, clock := rig(t, Policy{Interval: 10 * time.Second, Regions: []int{1}, Modes: []string{"m1", "m2", "m3", "m4"}}, ctl, 0)

	expectPages(t, rt, clock, ctl, []int{0, 1}, 10*time.Second, [][]modeapi.ModeID{{"m1", "m2"}, {"m3", "m4"}, {"m1", "m2"}})

	clock.Advance(9 * time.Second)
	rt.Tick(clock.Now())
	if got := ctl.shows(0, 1); !sameModes(got, []modeapi.ModeID{"m1", "m2"}) {
		t.Fatalf("regions moved to %v before the interval elapsed", got)
	}
}

// TestRotationThreeRegionsSixModes checks the page size follows the number of
// cycled regions: 1-3, then 4-6.
func TestRotationThreeRegionsSixModes(t *testing.T) {
	ctl := newFakeControl(map[int]modeapi.ModeID{0: "cycle", 1: "x", 2: "x"}, "m1", "m2", "m3", "m4", "m5", "m6")
	rt, clock := rig(t, Policy{Interval: 10 * time.Second, Regions: []int{1, 2}}, ctl, 0)

	expectPages(t, rt, clock, ctl, []int{0, 1, 2}, 10*time.Second, [][]modeapi.ModeID{{"m1", "m2", "m3"}, {"m4", "m5", "m6"}, {"m1", "m2", "m3"}})
}

// TestRotationWrapsAnUnevenLoop checks five modes over two regions: the third
// page wraps to 5-1, so no region is left idle.
func TestRotationWrapsAnUnevenLoop(t *testing.T) {
	ctl := newFakeControl(map[int]modeapi.ModeID{0: "cycle", 1: "x"}, "m1", "m2", "m3", "m4", "m5")
	rt, clock := rig(t, Policy{Interval: 10 * time.Second, Regions: []int{1}}, ctl, 0)

	expectPages(t, rt, clock, ctl, []int{0, 1}, 10*time.Second,
		[][]modeapi.ModeID{{"m1", "m2"}, {"m3", "m4"}, {"m5", "m1"}, {"m2", "m3"}})
}

// TestRotationSkipsAModeARegionMayNotShow checks a region that may not show
// the mode its slot would get takes the next one it may that is not already on
// the page.
func TestRotationSkipsAModeARegionMayNotShow(t *testing.T) {
	ctl := newFakeControl(map[int]modeapi.ModeID{0: "cycle", 1: "x"}, "m1", "m2", "m3", "m4")
	ctl.allowed = map[int][]modeapi.ModeID{1: {"m1", "m3", "m4"}}
	rt, clock := rig(t, Policy{Interval: 10 * time.Second, Regions: []int{1}}, ctl, 0)

	expectPages(t, rt, clock, ctl, []int{0, 1}, 10*time.Second, [][]modeapi.ModeID{{"m1", "m3"}, {"m3", "m4"}})
}

// TestRotationKeepsCyclingItsOwnRegion is the case that used to stop after
// one step: with no regions configured the cycle rotates the region it runs
// on, starting at once and continuing past the placeholder, never returning
// to cycle itself.
func TestRotationKeepsCyclingItsOwnRegion(t *testing.T) {
	ctl := newFakeControl(map[int]modeapi.ModeID{0: "cycle"}, "cycle", "clock", "dashboard")
	rt, clock := rig(t, Policy{Interval: 10 * time.Second}, ctl, 0)

	expectPages(t, rt, clock, ctl, []int{0}, 10*time.Second,
		[][]modeapi.ModeID{{"clock"}, {"dashboard"}, {"clock"}, {"dashboard"}})
}

// TestFollowerHandsActionsToTheCycle checks an action on a cycled region other
// than the cycle's own turns the page, and that once the cycle's own region
// has been taken the leftover follower does nothing.
func TestFollowerHandsActionsToTheCycle(t *testing.T) {
	ctl := newFakeControl(map[int]modeapi.ModeID{0: "cycle", 1: "x"}, "m1", "m2", "m3", "m4")
	rt, clock := rig(t, Policy{Interval: 10 * time.Second, Regions: []int{1}}, ctl, 0)
	ctl.seq[0] = rt // the region installs the rotation when the cycle activates
	rt.Tick(clock.Now())

	f, ok := ctl.Sequencer(1).(modeapi.ActionInterceptor)
	if !ok {
		t.Fatal("region 1 has no follower after the first page")
	}
	if !f.Intercept("next_style") || !sameModes(ctl.shows(0, 1), []modeapi.ModeID{"m3", "m4"}) {
		t.Fatalf("next_style from region 1: regions show %v, want m3 m4", ctl.shows(0, 1))
	}
	if !f.Intercept("prev_style") || !sameModes(ctl.shows(0, 1), []modeapi.ModeID{"m1", "m2"}) {
		t.Fatalf("prev_style from region 1: regions show %v, want m1 m2", ctl.shows(0, 1))
	}

	ctl.seq[0] = nil // something else switched the cycle's region
	if f.Intercept("next_style") {
		t.Fatal("a follower of a finished cycle took an action")
	}
}

// TestRotationStyleActionsStepTheLoop checks next and previous style move the
// cycled region along the loop and restart the interval.
func TestRotationStyleActionsStepTheLoop(t *testing.T) {
	ctl := newFakeControl(map[int]modeapi.ModeID{0: "cycle"}, "cycle", "clock", "dashboard", "ticker")
	rt, clock := rig(t, Policy{Interval: 10 * time.Second, Modes: []string{"clock", "dashboard", "ticker"}}, ctl, 0)
	rt.Tick(clock.Now())

	if !rt.Intercept("next_style") || ctl.Current(0) != "dashboard" {
		t.Fatalf("next_style: region on %q, want dashboard", ctl.Current(0))
	}
	if !rt.Intercept("prev_style") || !rt.Intercept("prev_style") || ctl.Current(0) != "ticker" {
		t.Fatalf("prev_style twice: region on %q, want ticker", ctl.Current(0))
	}
	if rt.Intercept("select") {
		t.Fatal("an action that is not the cycle's was taken")
	}

	clock.Advance(9 * time.Second)
	rt.Tick(clock.Now())
	if got := ctl.Current(0); got != "ticker" {
		t.Fatalf("interval did not restart at the action: moved to %q", got)
	}
}

// TestSceneShiftSwitchesLoop checks next_scene makes the next scene active,
// puts the region on its first mode, and that the scene's own interval and
// modes govern from then on.
func TestSceneShiftSwitchesLoop(t *testing.T) {
	ctl := newFakeControl(map[int]modeapi.ModeID{0: "cycle"}, "cycle", "clock", "dashboard", "ticker", "system")
	rt, clock := rig(t, Policy{
		Interval: 30 * time.Second,
		Scenes: []Scene{
			{Name: "night", Modes: []string{"ticker", "system"}, Interval: 5 * time.Second},
			{Name: "day", Modes: []string{"clock"}},
		},
	}, ctl, 0)
	rt.Tick(clock.Now())
	if got := ctl.Current(0); got != "clock" {
		t.Fatalf("default set started on %q, want clock", got)
	}

	rt.Intercept("next_scene")
	if p := GetPolicy(); p.Scene != "night" {
		t.Fatalf("scene = %q, want night", p.Scene)
	}
	if got := ctl.Current(0); got != "ticker" {
		t.Fatalf("scene night started on %q, want ticker", got)
	}

	clock.Advance(5 * time.Second)
	rt.Tick(clock.Now())
	if got := ctl.Current(0); got != "system" {
		t.Fatalf("after the scene's 5s interval region on %q, want system", got)
	}

	rt.Intercept("prev_scene")
	rt.Intercept("prev_scene")
	if p := GetPolicy(); p.Scene != "day" {
		t.Fatalf("scene = %q after two prev_scene from night, want day", p.Scene)
	}
}

// TestSceneChangeFromPolicyRestartsLoop checks a scene chosen through the
// console takes effect at the next tick.
func TestSceneChangeFromPolicyRestartsLoop(t *testing.T) {
	ctl := newFakeControl(map[int]modeapi.ModeID{0: "cycle"}, "cycle", "clock", "ticker")
	rt, clock := rig(t, Policy{Scenes: []Scene{{Name: "tk", Modes: []string{"ticker"}}}}, ctl, 0)
	rt.Tick(clock.Now())

	policy.Update(func(p *Policy) { p.Scene = "tk" })
	clock.Advance(time.Second)
	rt.Tick(clock.Now())
	if got := ctl.Current(0); got != "ticker" {
		t.Fatalf("region on %q after choosing scene tk, want ticker", got)
	}
}

// TestSceneCommands checks the scene sub-command edits the policy and
// refuses what a scene cannot hold.
func TestSceneCommands(t *testing.T) {
	prev := GetPolicy()
	t.Cleanup(func() { SetPolicy(prev) })
	SetPolicy(Policy{})

	if got := policy.Handle([]string{"scene", "add", "night", "modes=clock,thermal", "interval=20s"}); got != "OK cycle scenes=1" {
		t.Fatalf("add = %q", got)
	}
	for _, bad := range [][]string{
		{"scene", "add", "default", "modes=clock"},
		{"scene", "add", "bad name"},
		{"scene", "add", "x", "modes=cycle"},
		{"scene", "add", "x", "modes=nosuchmode"},
		{"scene", "add", "x", "interval=1s"},
		{"scene", "use", "nope"},
		{"scene", "remove", "nope"},
	} {
		if got := policy.Handle(bad); len(got) < 3 || got[:3] != "ERR" {
			t.Errorf("%v = %q, want ERR", bad, got)
		}
	}
	if got := policy.Handle([]string{"scene", "use", "night"}); got != "OK cycle scene=night" {
		t.Fatalf("use = %q", got)
	}
	if got := policy.Handle([]string{"scene=nope"}); got[:3] != "ERR" {
		t.Fatalf("scene=nope = %q, want ERR", got)
	}
	if got := policy.Handle([]string{"scene", "remove", "night"}); got != "OK cycle scenes=0" {
		t.Fatalf("remove = %q", got)
	}
	if p := GetPolicy(); p.Scene != "" {
		t.Fatalf("removing the active scene left scene %q, want the default", p.Scene)
	}
}

// TestScenesKeyEditsTheList checks the scenes key, which the web form and
// `display cycle scenes=...` use, replaces the whole list and refuses what a
// scene cannot hold.
func TestScenesKeyEditsTheList(t *testing.T) {
	prev := GetPolicy()
	t.Cleanup(func() { SetPolicy(prev) })
	SetPolicy(Policy{})

	if got := policy.Handle([]string{"scenes=night:clock,thermal@20s;day:clock"}); got[:2] != "OK" {
		t.Fatalf("scenes = %q", got)
	}
	scenes := GetPolicy().Scenes
	if len(scenes) != 2 || scenes[0].Name != "night" || scenes[0].Interval != 20*time.Second || len(scenes[0].Modes) != 2 || scenes[1].Name != "day" {
		t.Fatalf("scenes after the key = %+v", scenes)
	}
	for _, bad := range []string{"scenes=x:nosuchmode", "scenes=x:cycle", "scenes=x:clock@1s", "scenes=bad name:clock", "scenes=default:clock"} {
		if got := policy.Handle([]string{bad}); got[:3] != "ERR" {
			t.Errorf("%s = %q, want ERR", bad, got)
		}
	}
	if n := len(GetPolicy().Scenes); n != 2 {
		t.Fatalf("a refused command changed the list to %d scenes", n)
	}
	if got := policy.Handle([]string{"scenes="}); got[:2] != "OK" || len(GetPolicy().Scenes) != 0 {
		t.Fatalf("scenes= = %q, scenes %+v; want the list cleared", got, GetPolicy().Scenes)
	}
}

// TestScenesSurviveSaveAndRestore checks the saved form round-trips.
func TestScenesSurviveSaveAndRestore(t *testing.T) {
	prev := GetPolicy()
	t.Cleanup(func() { SetPolicy(prev) })
	SetPolicy(Policy{
		Scene:  "a",
		Scenes: []Scene{{Name: "a", Modes: []string{"clock"}, Interval: 12 * time.Second}, {Name: "b"}},
	})
	saved := policy.ToMap(GetPolicy())
	SetPolicy(Policy{})
	policy.Restore(map[string]any{"scene": saved["scene"], "scenes": saved["scenes"]})
	got := GetPolicy()
	if got.Scene != "a" || len(got.Scenes) != 2 || got.Scenes[0].Interval != 12*time.Second || got.Scenes[0].Modes[0] != "clock" {
		t.Fatalf("restored policy = %+v", got)
	}
}
