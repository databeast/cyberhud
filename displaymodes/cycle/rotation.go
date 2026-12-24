package cycle

import (
	"log"
	"slices"
	"strings"
	"time"

	"github.com/databeast/cyberhud/display/action"
	"github.com/databeast/cyberhud/display/catalog/cmdutil"
	"github.com/databeast/cyberhud/display/catalog/policykit"
	"github.com/databeast/cyberhud/display/modeapi"
	hostport "github.com/databeast/cyberhud/runtime"
)

// The cycle's actions. Next and previous style, which other modes use to step
// their sub-style, move the cycled regions one page along the loop instead.
var (
	actNextScene = action.Def{ID: "next_scene", Label: "Next scene"}
	actPrevScene = action.Def{ID: "prev_scene", Label: "Previous scene"}

	// actions are the cycle's advertised actions, in priority order.
	actions = []action.Def{policykit.NextStyle, policykit.PrevStyle, actNextScene, actPrevScene}
)

// rotation is the cycle's sequencer. The cycled regions share one loop of
// modes and page through it together: each region shows the next mode after
// the one before it, so three regions over six modes show 1-3, then 4-6. It
// implements modeapi.Sequencer and modeapi.ActionInterceptor, and runs on the
// render goroutine only, so it holds no lock. Policy is read on every use, so
// edits apply at once.
type rotation struct {
	modeapi.RegionClock

	// self is the index of the region the cycle was activated on.
	self int

	started bool
	last    time.Time // when the page last changed
	scene   string    // the scene the loop last restarted for
	pos     int       // loop position of the current page's first mode
}

func newRotation(env modeapi.Env) *rotation {
	return &rotation{RegionClock: modeapi.NewRegionClock(env), self: ownIndex(env)}
}

// ownIndex is the index of env's region in the layout, which is how the mode
// control addresses it. Without a layout it is region 0.
func ownIndex(env modeapi.Env) int {
	if env.Peers == nil {
		return 0
	}
	for i, ri := range env.Peers() {
		if ri.Name == env.Region {
			return i
		}
	}
	return 0
}

// cycled are the regions the cycle moves, in page order: the region it runs
// on, then the policy's other regions that exist. The cycle's own region is
// always among them, because a cycle that only drove other regions would hold
// its own region for a placeholder and show nothing on it.
func (rt *rotation) cycled(ctl hostport.ModeControl, p Policy) []int {
	out := []int{rt.self}
	for _, region := range p.Regions {
		if _, ok := ctl.Modes(region); ok && !slices.Contains(out, region) {
			out = append(out, region)
		}
	}
	return out
}

// Tick implements modeapi.Sequencer. The first tick shows the first page at
// once instead of leaving the placeholder up for a whole interval. Later ticks
// turn the page when the interval has passed, and go back to the first page
// when the active scene has changed.
func (rt *rotation) Tick(now time.Time) {
	ctl := getControl()
	if ctl == nil {
		return
	}
	p := GetPolicy()
	_, interval := p.loop()
	switch {
	case !rt.started:
		rt.started = true
		rt.restart(now)
	case !strings.EqualFold(p.Scene, rt.scene):
		rt.restart(now)
	case now.Sub(rt.last) >= interval:
		rt.turn(+1, now)
	}
}

// turn moves delta pages along the loop and shows the page. The interval
// restarts from now rather than adding to the last deadline: after a stall
// that would fire a burst of catch-up turns.
func (rt *rotation) turn(delta int, now time.Time) {
	ctl := getControl()
	if ctl == nil {
		return
	}
	rt.pos += delta * len(rt.cycled(ctl, GetPolicy()))
	rt.last = now
	rt.show(ctl)
}

// restart shows the first page of the active set and restarts the interval.
func (rt *rotation) restart(now time.Time) {
	ctl := getControl()
	if ctl == nil {
		return
	}
	rt.scene, rt.last, rt.pos = GetPolicy().Scene, now, 0
	rt.show(ctl)
}

// show puts the page at rt.pos on the cycled regions, and makes each region
// other than the cycle's own hand the cycle's actions on to it.
func (rt *rotation) show(ctl hostport.ModeControl) {
	p := GetPolicy()
	set, _ := p.loop()
	regions := rt.cycled(ctl, p)
	loop := sharedLoop(ctl, regions, set)
	if len(loop) == 0 {
		return
	}
	rt.pos = ((rt.pos % len(loop)) + len(loop)) % len(loop)
	for region, mode := range page(ctl, regions, loop, rt.pos) {
		if err := ctl.Set(region, mode); err != nil {
			log.Printf("cycle: region %d to %q: %v", region, mode, err)
		}
	}
	for _, region := range regions {
		if region == rt.self {
			continue
		}
		// Another cycle's own sequencer is left alone; one of ours that
		// outlived its cycle is replaced.
		if cur := ctl.Sequencer(region); cur == nil || isFollower(cur) {
			ctl.Follow(region, follower{rt})
		}
	}
}

// shiftScene makes the scene delta steps along sceneOrder active and restarts
// the loop on it. With no scenes defined it does nothing.
func (rt *rotation) shiftScene(delta int) {
	if len(GetPolicy().Scenes) == 0 {
		return
	}
	policy.Update(func(p *Policy) { p.Scene = p.shiftScene(delta) })
	// The change is the user's, so the policy store captures it as it does a
	// console edit, and `freeze policy` keeps it.
	if cmdutil.OnApplied != nil {
		cmdutil.OnApplied(ModeID)
	}
	rt.restart(rt.Clock().Now())
}

// Intercept implements modeapi.ActionInterceptor.
func (rt *rotation) Intercept(id action.ID) bool {
	switch id {
	case policykit.NextStyle.ID:
		rt.turn(+1, rt.Clock().Now())
	case policykit.PrevStyle.ID:
		rt.turn(-1, rt.Clock().Now())
	case actNextScene.ID:
		rt.shiftScene(+1)
	case actPrevScene.ID:
		rt.shiftScene(-1)
	default:
		return false
	}
	return true
}

// follower is the sequencer on a cycled region other than the cycle's own. It
// never moves the region; it hands the cycle's actions to the rotation, so an
// input bound on any cycled region does the same thing. It does nothing once
// the rotation is no longer the sequencer of its own region.
type follower struct{ rt *rotation }

func isFollower(s modeapi.Sequencer) bool { _, ok := s.(follower); return ok }

// Tick implements modeapi.Sequencer.
func (follower) Tick(time.Time) {}

// Intercept implements modeapi.ActionInterceptor.
func (f follower) Intercept(id action.ID) bool {
	ctl := getControl()
	if ctl == nil || ctl.Sequencer(f.rt.self) != modeapi.Sequencer(f.rt) {
		return false
	}
	return f.rt.Intercept(id)
}
