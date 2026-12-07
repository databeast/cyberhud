package region

import (
	"image"
	"testing"
	"time"

	"github.com/databeast/cyberhud/display/frameclock"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface"
	"github.com/databeast/cyberhud/display/surface/textlayout"
	"github.com/databeast/cyberhud/runtime/action"
)

// clockedInstance records the clock it is given and the instant it saw at
// Activate.
type clockedInstance struct {
	id          string
	clock       *frameclock.Clock
	activatedAt time.Time
	speed       frameclock.Speed
}

func (c *clockedInstance) ID() string                             { return c.id }
func (c *clockedInstance) Deactivate()                            {}
func (c *clockedInstance) ActionHandler() action.Handler          { return nil }
func (c *clockedInstance) BuildView() style.ViewData              { return style.ViewData{} }
func (c *clockedInstance) RenderCacheKey() uint32                 { return 0 }
func (c *clockedInstance) SetRegionClock(clock *frameclock.Clock) { c.clock = clock }
func (c *clockedInstance) Activate() {
	c.activatedAt = c.clock.Now()
	if c.speed != 0 {
		_ = c.clock.SetSpeed(c.speed)
	}
}

func TestSetModeInjectsRegionClockBeforeActivate(t *testing.T) {
	bounds := image.Rect(0, 0, 64, 32)
	r := NewRegion("r", bounds, surface.New(bounds))
	start := time.Date(2024, 1, 15, 12, 0, 0, 0, time.UTC)
	clock := frameclock.NewManual(start)
	r.SetClock(clock)

	slow := &clockedInstance{id: "slow", speed: 0.25}
	plain := &clockedInstance{id: "plain"}
	r.SetModeFactory(func(id string, _ textlayout.TextHints) (ModeInstance, bool) {
		switch id {
		case "slow":
			return slow, true
		case "plain":
			return plain, true
		}
		return nil, false
	})

	if err := r.SetMode("slow"); err != nil {
		t.Fatal(err)
	}
	if slow.clock != clock {
		t.Fatal("instance did not receive the region clock")
	}
	if !slow.activatedAt.Equal(start) {
		t.Fatalf("Activate saw %v, want %v", slow.activatedAt, start)
	}
	if clock.Speed() != 0.25 {
		t.Fatalf("speed %v after slow mode activated, want 0.25", clock.Speed())
	}

	// A mode without a speed policy must not inherit the previous mode's speed.
	if err := r.SetMode("plain"); err != nil {
		t.Fatal(err)
	}
	if clock.Speed() != frameclock.Normal {
		t.Fatalf("speed %v carried over into a mode with no speed policy", clock.Speed())
	}
}
