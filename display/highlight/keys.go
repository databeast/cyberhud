package highlight

import (
	"time"

	"github.com/databeast/cyberhud/display/decorations"
	"github.com/databeast/cyberhud/display/modeid"
)

// Highlight policy keys, in display order.
const (
	KeySelect decorations.Key = "highlight_select"
	KeyIdle   decorations.Key = "highlight_idle"
)

// Name is the highlight decoration's name.
const Name = "highlight"

// globalDefault is the bottom layer: no effects. A mode opts in with
// Decoration.RegisterModeDefault.
func globalDefault() Settings {
	return Settings{Select: SelectNone, Idle: IdleNone}
}

// Decoration is the highlight's decoration: its keys, store, and defaults.
var Decoration = decorations.New(Name, globalDefault,
	decorations.Spec[Settings]{
		Key: KeySelect, Kind: decorations.KindEnum,
		Summary: "Effect played on a list's selected row when the selection moves, or none.",
		Allowed: SelectNames,
		Set:     func(s *Settings, v string) { s.Select = Select(v) },
	},
	decorations.Spec[Settings]{
		Key: KeyIdle, Kind: decorations.KindEnum,
		Summary: "Effect that runs on a list's selected row while it rests, or none.",
		Allowed: IdleNames,
		Set:     func(s *Settings, v string) { s.Idle = Idle(v) },
	},
)

// Resolve returns a mode's effective highlight on a panel; see
// decorations.Feature.Resolve.
func Resolve(modeID modeid.ID, styleDefault decorations.DefaultFunc, panel decorations.Panel) Settings {
	return Decoration.Resolve(modeID, styleDefault, panel)
}

// frameTick is the render interval a mode gets while a highlight effect can
// animate, the same 33 ms the animated modes run at.
const frameTick = 33 * time.Millisecond

// Register registers the highlight's keys with the command and policy
// plumbing. The composition root (displaymodes/all) calls it, and registers
// TickFloor with modeapi.RegisterTickFloor.
func Register() { Decoration.Register() }

// TickFloor is the render interval a mode needs for its highlight on a fast
// or slow panel: the animation rate when an effect is on and the panel is
// fast, so a mode whose highlight animates renders fast enough to show it,
// and zero otherwise. Slow panels never animate the highlight.
func TickFloor(modeID string, fast bool) time.Duration {
	if fast && Resolve(modeid.ID(modeID), nil, decorations.Panel{Fast: true}).Active() {
		return frameTick
	}
	return 0
}

// Use is the style default for a style whose design includes the given
// effects. Use it as (or Merge it into) a style's Params.Decor.
func Use(sel Select, idle Idle) decorations.Defaults {
	return Decoration.Default(decorations.Static(decorations.Values{KeySelect: string(sel), KeyIdle: string(idle)}))
}
