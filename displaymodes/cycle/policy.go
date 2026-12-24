package cycle

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/databeast/cyberhud/display/catalog"
	"github.com/databeast/cyberhud/display/catalog/policykit"
)

// intervalCodec is a duration in time.ParseDuration form, of at least
// MinInterval. Stored values are clamped to [MinInterval, MaxInterval].
func intervalCodec() policykit.Codec[time.Duration] {
	return policykit.Codec[time.Duration]{
		Type: "duration",
		Parse: func(s string) (time.Duration, error) {
			d, err := time.ParseDuration(strings.TrimSpace(s))
			if err != nil {
				return 0, fmt.Errorf("must be a valid duration (e.g., 10s, 1m)")
			}
			if d < MinInterval {
				return 0, fmt.Errorf("must be >= %v", MinInterval)
			}
			return d, nil
		},
		Format: time.Duration.String,
		Encode: func(d time.Duration) any { return d.String() },
		Decode: func(a any) (time.Duration, bool) {
			s, ok := a.(string)
			if !ok {
				return 0, false
			}
			d, err := time.ParseDuration(s)
			return d, err == nil
		},
		Usage:     "duration",
		Normalize: func(d, _ time.Duration) time.Duration { return normalizeInterval(d) },
	}
}

// modesCodec is a comma-separated list of mode IDs. The console accepts any
// ID; a restored list keeps only IDs the catalog knows.
func modesCodec() policykit.Codec[[]string] {
	return policykit.Codec[[]string]{
		Type: "string-list",
		Parse: func(s string) ([]string, error) {
			if s = strings.TrimSpace(s); s == "" {
				return nil, nil
			}
			parts := strings.Split(s, ",")
			for i := range parts {
				parts[i] = strings.TrimSpace(parts[i])
			}
			return parts, nil
		},
		Format: func(m []string) string { return strings.Join(m, ",") },
		Encode: func(m []string) any {
			out := make([]any, len(m))
			for i, v := range m {
				out[i] = v
			}
			return out
		},
		Decode: func(a any) ([]string, bool) {
			items, ok := a.([]any)
			if !ok {
				return nil, false
			}
			var out []string
			for _, item := range items {
				if s, ok := item.(string); ok {
					if _, known := catalog.Describe(s); known {
						out = append(out, s)
					}
				}
			}
			return out, true
		},
		Usage: "id,id,...",
	}
}

// regionsCodec is a comma-separated list of non-negative region indices.
func regionsCodec() policykit.Codec[[]int] {
	return policykit.Codec[[]int]{
		Type: "int-list",
		Parse: func(s string) ([]int, error) {
			if s = strings.TrimSpace(s); s == "" {
				return nil, nil
			}
			tokens := strings.Split(s, ",")
			out := make([]int, 0, len(tokens))
			for _, tok := range tokens {
				n, err := strconv.Atoi(strings.TrimSpace(tok))
				if err != nil || n < 0 {
					return nil, fmt.Errorf("must be non-negative integers")
				}
				out = append(out, n)
			}
			return out, nil
		},
		Format: func(r []int) string {
			parts := make([]string, len(r))
			for i, v := range r {
				parts[i] = strconv.Itoa(v)
			}
			return strings.Join(parts, ",")
		},
		Encode: func(r []int) any {
			out := make([]any, len(r))
			for i, v := range r {
				out[i] = v
			}
			return out
		},
		Decode: func(a any) ([]int, bool) {
			items, ok := a.([]any)
			if !ok {
				return nil, false
			}
			var out []int
			for _, item := range items {
				if f, ok := item.(float64); ok && f >= 0 {
					out = append(out, int(f))
				}
			}
			return out, true
		},
		Usage: "0,1,...",
	}
}

// policy is the cycle mode's live policy.
var policy = policykit.New(policykit.Spec[Policy]{
	Verb:    ModeID,
	Default: func() Policy { return Policy{Interval: DefaultInterval} },
	Keys: []policykit.Key[Policy]{
		policykit.Field("interval", intervalCodec(), func(p *Policy) *time.Duration { return &p.Interval },
			"Time between automatic mode switches."),
		policykit.Field("modes", modesCodec(), func(p *Policy) *[]string { return &p.Modes },
			"Ordered list of mode IDs to cycle through."),
		policykit.Field("regions", regionsCodec(), func(p *Policy) *[]int { return &p.Regions },
			"Other region indices to cycle along with the region cycle runs on."),
		policykit.Field("scene", sceneCodec(), func(p *Policy) *string { return &p.Scene },
			"Active scene: default (the modes and interval above) or the name of a scene added with the scene sub-command."),
		policykit.Field("scenes", scenesCodec(), func(p *Policy) *[]Scene { return &p.Scenes },
			"User-defined cycle sets, as name:id,id@interval entries separated by ';' (the @interval is optional)."),
	},
	// Modes and Regions are deduplicated, and Regions capped at maxRegions.
	// Scenes are cleaned, and an active scene that does not exist falls back
	// to the default set.
	Normalize: func(p Policy) Policy {
		p.Modes = dedup(p.Modes)
		p.Regions = dedupInts(p.Regions)
		if len(p.Regions) > maxRegions {
			p.Regions = p.Regions[:maxRegions]
		}
		p.Scenes = normalizeScenes(p.Scenes)
		if _, ok := p.scene(p.Scene); !ok {
			p.Scene = ""
		}
		return p
	},
	Validate:   validatePolicy,
	ExtraUsage: " | scene add|remove|list|use ...",
})

// GetPolicy returns a copy of the current cycle mode policy.
func GetPolicy() Policy { return policy.Get() }

// SetPolicy updates the cycle mode policy, normalizing it first.
func SetPolicy(p Policy) { policy.Set(p) }
