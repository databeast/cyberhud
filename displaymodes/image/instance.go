package image

import (
	"image"
	"math/rand/v2"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/databeast/cyberhud/display"
	"github.com/databeast/cyberhud/display/action"
	"github.com/databeast/cyberhud/display/modeapi"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/image/source"
)

func init() {
	display.RegisterFactory("image", newInstance)
}

// instance implements modeapi.ModeInstance for the image mode. It owns where
// its region is in the slideshow: which image is up, since when, and the
// transition in progress.
type instance struct {
	modeapi.RegionClock
	modeapi.PanelHints

	mu  sync.Mutex
	rng *rand.Rand

	listKey string   // the list and order the play order was built from
	order   []string // entry keys in the order they play
	pending int      // images to step by on the next frame, from the actions

	cur       string // the entry on show
	curStart  time.Time
	finished  bool // a show that does not loop has reached its last image
	moving    bool // a transition is under way, from prev to cur
	prev      string
	prevStart time.Time
	kind      source.Transition
	moveStart time.Time
}

func newInstance(env modeapi.Env) modeapi.ModeInstance {
	clock := modeapi.NewRegionClock(env)
	seed := uint64(clock.Clock().Now().UnixNano())
	return &instance{
		PanelHints:  modeapi.NewPanelHints(env),
		RegionClock: clock,
		rng:         rand.New(rand.NewPCG(seed, seed>>7|1)),
	}
}

func (i *instance) ID() string  { return "image" }
func (i *instance) Activate()   {} // image has no background work
func (i *instance) Deactivate() {} // image has no background work

func (i *instance) BuildView() style.ViewData {
	hints, ok := i.Hints()
	if !ok {
		return style.PlainText("error")
	}
	p := GetPolicy()
	res := style.ResolveStyle(imageRegistry, hints, "image", p.Substyle)
	ctx := res.Context(hints)
	inset := ctx.Decor().Border.Inset()
	v := source.View{Empty: noImage}
	if w, h := hints.PixelWidth-2*inset, hints.PixelHeight-2*inset; w > 0 && h > 0 {
		fast := hints.Capability.Fast()
		spec := fitSpec{w: w, h: h, fit: p.Fit, bg: p.BackgroundColor(), animate: p.Animate && fast}
		v.Frame = i.frame(p, spec, fast, i.Clock().Now())
	}
	return res.Finish(res.Style.Build(v, ctx))
}

// frame is the picture to draw at now: the one on show, or the blend of it
// with the one leaving. It is nil when there is nothing to show.
func (i *instance) frame(p Policy, spec fitSpec, fast bool, now time.Time) *image.RGBA {
	list := entries(p, now)
	byKey := make(map[string]entry, len(list))
	for _, e := range list {
		byKey[e.key] = e
	}

	i.mu.Lock()
	defer i.mu.Unlock()
	i.reconcile(list, p)
	n := len(i.order)
	if n == 0 {
		return nil
	}
	if i.cur == "" {
		i.cur, i.curStart, i.moving = i.order[0], now, false
	}

	// Start the next picture loading while this one is up.
	if n > 1 {
		fit(byKey[i.order[(i.index(i.cur)+1)%n]], spec)
	}
	curF := i.settle(byKey, spec, now)
	if curF == nil {
		return nil
	}

	dwell := p.Dwell
	if !fast {
		dwell = max(dwell, SlowPanelDwell)
	}
	hold := max(dwell, curF.total)
	if i.moving && now.Sub(i.moveStart) >= p.TransitionTime {
		i.moving = false
	}

	target, dir := "", 1
	switch {
	case i.pending != 0:
		dir = 1
		if i.pending < 0 {
			dir = -1
		}
		target = i.order[mod(i.index(i.cur)+i.pending, n)]
		i.pending, i.finished = 0, false
	case n > 1 && !i.finished && !i.moving && now.Sub(i.curStart) >= hold:
		if pos := i.index(i.cur); pos+1 < n {
			target = i.order[pos+1]
		} else if p.Loop {
			target = i.nextRound(p)
		} else {
			i.finished = true
		}
	}
	if target != "" && target != i.cur {
		if f := i.switchTo(byKey, target, dir, spec, now); f != nil {
			curF = f
			i.kind = p.Transition
			if i.kind == source.TransitionRandom {
				i.kind = source.Pick(i.rng.IntN(1 << 20))
			}
			_, leaving := byKey[i.prev]
			i.moving = fast && leaving && i.kind != source.TransitionCut && p.TransitionTime > 0
			i.moveStart = now
		}
	}

	frame := curF.frameAt(now.Sub(i.curStart))
	if i.moving {
		pf := fit(byKey[i.prev], spec)
		pf.wait()
		if pf.err == nil {
			t := now.Sub(i.moveStart).Seconds() / p.TransitionTime.Seconds()
			frame = source.Blend(pf.frameAt(now.Sub(i.prevStart)), frame, i.kind, source.Ease(t))
		}
	}
	return frame
}

// reconcile rebuilds the play order when the list of pictures or the order
// policy changed, keeping the picture on show if it is still there.
func (i *instance) reconcile(list []entry, p Policy) {
	keys := make([]string, len(list))
	for k, e := range list {
		keys[k] = e.key
	}
	sig := string(p.Order) + "\x00" + strings.Join(keys, "\x00")
	if p.Loop {
		i.finished = false
	}
	if sig == i.listKey {
		return
	}
	i.listKey = sig
	if p.Order == OrderShuffle {
		i.rng.Shuffle(len(keys), func(a, b int) { keys[a], keys[b] = keys[b], keys[a] })
		if at := indexOf(keys, i.cur); at > 0 {
			keys[0], keys[at] = keys[at], keys[0]
		}
	}
	i.order = keys
	if indexOf(keys, i.cur) < 0 {
		i.cur, i.moving, i.finished = "", false, false
	}
}

// nextRound is the first picture of the next round: the first in the list, or
// a fresh shuffle that does not start with the picture just shown.
func (i *instance) nextRound(p Policy) string {
	if p.Order == OrderShuffle {
		i.rng.Shuffle(len(i.order), func(a, b int) { i.order[a], i.order[b] = i.order[b], i.order[a] })
		if len(i.order) > 1 && i.order[0] == i.cur {
			i.order[0], i.order[1] = i.order[1], i.order[0]
		}
	}
	return i.order[0]
}

// settle is the fitted picture of the one on show, waiting for it if it is
// still loading. A picture that cannot be read is passed over, to the next in
// the play order; nil means none can be read.
func (i *instance) settle(byKey map[string]entry, spec fitSpec, now time.Time) *fitted {
	for range i.order {
		f := fit(byKey[i.cur], spec)
		f.wait()
		if f.err == nil {
			return f
		}
		i.cur, i.curStart, i.moving = i.order[(i.index(i.cur)+1)%len(i.order)], now, false
	}
	return nil
}

// switchTo puts the picture at target on show, or the first after it (in
// direction dir) that can be read. It returns that picture, or nil when there
// is none other than the one on show.
func (i *instance) switchTo(byKey map[string]entry, target string, dir int, spec fitSpec, now time.Time) *fitted {
	n := len(i.order)
	at := indexOf(i.order, target)
	for k := 0; k < n; k++ {
		key := i.order[mod(at+k*dir, n)]
		if key == i.cur {
			return nil
		}
		f := fit(byKey[key], spec)
		f.wait()
		if f.err != nil {
			continue
		}
		i.prev, i.prevStart = i.cur, i.curStart
		i.cur, i.curStart = key, now
		return f
	}
	return nil
}

// index is the position of key in the play order, or -1.
func (i *instance) index(key string) int { return indexOf(i.order, key) }

func indexOf(keys []string, key string) int {
	for k, s := range keys {
		if s == key {
			return k
		}
	}
	return -1
}

// mod is a modulo that is never negative.
func mod(a, n int) int { return ((a % n) + n) % n }

// step moves the slideshow delta images on, at the next frame.
func (i *instance) step(delta int) {
	i.mu.Lock()
	i.pending += delta
	i.mu.Unlock()
}

// animTick is the render interval while the mode has something to animate: a
// transition to play or a GIF.
const animTick = 60 * time.Millisecond

// idleTick is the render interval of a still picture.
const idleTick = 500 * time.Millisecond

// tickRate is the mode's render cadence: fast enough to play transitions and
// GIFs when it could be showing them, slow otherwise.
type tickRate struct{}

func (tickRate) PreferredTickInterval() time.Duration {
	if library.motion.Load() {
		return animTick
	}
	p := GetPolicy()
	if p.Transition != source.TransitionCut && (pushedImages()+len(p.Paths) > 1 || hasDirectory(p)) {
		return animTick
	}
	return idleTick
}

// hasDirectory reports whether any of the policy's paths is a directory.
func hasDirectory(p Policy) bool {
	for _, path := range p.Paths {
		if st, err := os.Stat(path); err == nil && st.IsDir() {
			return true
		}
	}
	return false
}

func init() {
	modeapi.RegisterTickRate("image", tickRate{})
}

// The image mode's actions: step through the slideshow.
const (
	actNextImage action.ID = "next_image"
	actPrevImage action.ID = "prev_image"
)
