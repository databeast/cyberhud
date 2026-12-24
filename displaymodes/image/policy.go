package image

import (
	"fmt"
	"image/color"
	"strings"
	"time"

	"github.com/databeast/cyberhud/display/catalog/cmdutil"
	"github.com/databeast/cyberhud/display/catalog/policykit"
	"github.com/databeast/cyberhud/displaymodes/image/source"
)

// Fit is how an image fits the panel bounds.
type Fit = source.Fit

const (
	FitTruncate = source.FitTruncate
	FitCenter   = source.FitCenter
	FitScale    = source.FitScale
	FitFill     = source.FitFill
	FitStretch  = source.FitStretch
)

// Order is how the next image of the slideshow is picked.
type Order = source.Order

const (
	OrderSequential = source.OrderSequential
	OrderShuffle    = source.OrderShuffle
)

// Transition is how the slideshow changes from one image to the next.
type Transition = source.Transition

// Backgrounds are the colors the panel shows around and behind an image.
const (
	BackgroundBlack = "black"
	BackgroundWhite = "white"
)

const (
	// DefaultDwell is how long each image stays up before the next.
	DefaultDwell = 10 * time.Second
	// MinDwell and MaxDwell bound the dwell option.
	MinDwell = time.Second
	MaxDwell = time.Hour
	// SlowPanelDwell is the shortest dwell on a slow panel, whose refresh is
	// too slow and too wearing to change every few seconds.
	SlowPanelDwell = 30 * time.Second
	// DefaultTransitionTime is how long a transition takes.
	DefaultTransitionTime = 800 * time.Millisecond
	// MinTransitionTime and MaxTransitionTime bound the transition_ms option.
	MinTransitionTime = 100 * time.Millisecond
	MaxTransitionTime = 5 * time.Second
)

// Policy controls how images are fitted to the panel and how the slideshow
// moves through them. Paths is saved with the policy but edited with the add,
// remove and clear sub-commands, not as a key=value option.
type Policy struct {
	Fit            Fit
	Substyle       string // StyleDefault or StyleBordered
	Background     string // BackgroundBlack or BackgroundWhite
	Order          Order
	Dwell          time.Duration
	Transition     Transition
	TransitionTime time.Duration
	Loop           bool // false stops the show on the last image
	Animate        bool // false shows only the first frame of an animated GIF
	// Paths are the files and directories the slideshow shows, after any
	// images pushed as data.
	Paths []string
}

// DefaultPolicy returns the baseline image policy.
func DefaultPolicy() Policy {
	return Policy{
		Fit:            FitScale,
		Substyle:       StyleDefault,
		Background:     BackgroundBlack,
		Order:          OrderSequential,
		Dwell:          DefaultDwell,
		Transition:     source.TransitionFade,
		TransitionTime: DefaultTransitionTime,
		Loop:           true,
		Animate:        true,
	}
}

// BackgroundColor is the color the policy names.
func (p Policy) BackgroundColor() color.RGBA {
	if p.Background == BackgroundWhite {
		return color.RGBA{255, 255, 255, 255}
	}
	return color.RGBA{0, 0, 0, 255}
}

// pathsCodec persists the path list as a list of strings, so it survives a
// JSON round trip. It has no console form: the add, remove and clear
// sub-commands edit the list.
func pathsCodec() policykit.Codec[[]string] {
	return policykit.Codec[[]string]{
		Type: "list",
		Parse: func(string) ([]string, error) {
			return nil, fmt.Errorf("paths are edited with add, remove and clear")
		},
		Format: func(paths []string) string { return strings.Join(paths, "|") },
		Encode: func(paths []string) any {
			out := make([]interface{}, len(paths))
			for i, p := range paths {
				out[i] = p
			}
			return out
		},
		Decode: func(v any) ([]string, bool) {
			switch list := v.(type) {
			case []string:
				return append([]string(nil), list...), true
			case []interface{}:
				var out []string
				for _, item := range list {
					if s, ok := item.(string); ok {
						out = append(out, s)
					}
				}
				return out, true
			}
			return nil, false
		},
		Normalize: func(paths, _ []string) []string {
			var kept []string
			seen := map[string]bool{}
			for _, p := range paths {
				if p = strings.TrimSpace(p); p != "" && !seen[p] {
					seen[p] = true
					kept = append(kept, p)
				}
			}
			return kept
		},
	}
}

// dwellCodec is dwell: whole seconds from MinDwell to MaxDwell. A stored value
// outside the range is the default.
func dwellCodec() policykit.Codec[time.Duration] {
	c := policykit.DurationS(MinDwell, MaxDwell)
	c.Normalize = func(d, def time.Duration) time.Duration {
		if d < MinDwell || d > MaxDwell {
			return def
		}
		return d
	}
	return c
}

// policy is the mode's live policy. The add, remove, set and clear
// sub-commands manage the images themselves.
var policy = policykit.New(policykit.Spec[Policy]{
	Verb:    "image",
	Default: DefaultPolicy,
	Keys: []policykit.Key[Policy]{
		policykit.Field("fit", policykit.Enum(FitTruncate, FitCenter, FitScale, FitFill, FitStretch), func(p *Policy) *Fit { return &p.Fit },
			"How an image fits the panel: truncate (native size from the top left), center (native size), scale (whole image, aspect kept), fill (covers the panel, edges cropped) or stretch."),
		policykit.Field("substyle", policykit.Enum(allowedStyles...), func(p *Policy) *string { return &p.Substyle },
			"Presentation: default, or bordered with a frame."),
		policykit.Field("background", policykit.Enum(BackgroundBlack, BackgroundWhite), func(p *Policy) *string { return &p.Background },
			"Color around and behind an image that does not cover the panel."),
		policykit.Field("order", policykit.Enum(OrderSequential, OrderShuffle), func(p *Policy) *Order { return &p.Order },
			"Show the images in list order, or shuffle them: every image once per round, in a fresh order each round."),
		policykit.Field("dwell", dwellCodec(), func(p *Policy) *time.Duration { return &p.Dwell },
			"Seconds each image stays up (1-3600). An animated GIF stays up for at least one play. Slow panels never go below 30."),
		policykit.Field("transition", policykit.Enum(source.Transitions...), func(p *Policy) *Transition { return &p.Transition },
			"How the slideshow changes images: cut, fade, push-left, push-right, push-up, push-down, wipe, scan, iris, blinds, dissolve, glitch or random. Slow panels always cut."),
		policykit.Field("transition_ms", policykit.DurationMS(MinTransitionTime, MaxTransitionTime), func(p *Policy) *time.Duration { return &p.TransitionTime },
			"Milliseconds a transition takes (100-5000)."),
		policykit.Field("loop", policykit.Bool(), func(p *Policy) *bool { return &p.Loop },
			"Start over after the last image. Off, the show stops on the last image."),
		policykit.Field("animate", policykit.Bool(), func(p *Policy) *bool { return &p.Animate },
			"Play the frames of animated GIFs. Off, a GIF shows its first frame. Slow panels never animate."),
		policykit.Field("paths", pathsCodec(), func(p *Policy) *[]string { return &p.Paths }, "", policykit.PersistOnly()),
	},
	Usage: "image [fit=<truncate|center|scale|fill|stretch>] [substyle=<default|bordered>] [background=<black|white>] " +
		"[order=<sequential|shuffle>] [dwell=<1-3600>] [transition=<cut|fade|push-left|...|random>] [transition_ms=<100-5000>] " +
		"[loop=<true|false>] [animate=<true|false>] | image set <file|base64> <data> | image add <file|base64> <data> | " +
		"image remove <number|path> | image clear | image list",
})

// GetPolicy returns a copy of the active policy.
func GetPolicy() Policy { return clonePolicy(policy.Get()) }

// SetPolicy replaces the active policy after normalizing it.
func SetPolicy(p Policy) { policy.Set(clonePolicy(p)) }

// PolicySnapshot returns a copy of the current policy.
func PolicySnapshot() Policy { return GetPolicy() }

// NormalizePolicy returns p as SetPolicy would store it.
func NormalizePolicy(p Policy) Policy { return policy.Normalize(clonePolicy(p)) }

// updatePolicy applies edit to a copy of the active policy under the lock,
// then normalizes the result.
func updatePolicy(edit func(*Policy)) {
	policy.Update(func(p *Policy) {
		*p = clonePolicy(*p)
		edit(p)
	})
}

// clonePolicy copies the path list, so a caller editing its copy cannot touch
// the active policy.
func clonePolicy(p Policy) Policy {
	p.Paths = append([]string(nil), p.Paths...)
	return p
}

// applied fires the policy-change bridge, so `freeze policy` captures an edit
// of the path list the same way it captures a key=value one, and returns reply.
func applied(reply string) string {
	if cmdutil.OnApplied != nil {
		cmdutil.OnApplied("image")
	}
	return reply
}
