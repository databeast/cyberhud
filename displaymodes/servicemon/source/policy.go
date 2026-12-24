package source

import (
	"time"

	"github.com/databeast/cyberhud/display/catalog"
	"github.com/databeast/cyberhud/display/catalog/policykit"
	sharedcolor "github.com/databeast/cyberhud/display/style/color"
)

// Bounds on the intervals. A slow panel never pages faster than SlowPageFloor,
// so an e-paper panel is not refreshed every few seconds.
const (
	DefaultPoll   = 5 * time.Second
	MinPoll       = 1 * time.Second
	MaxPoll       = 5 * time.Minute
	DefaultPage   = 6 * time.Second
	MinPage       = 2 * time.Second
	MaxPage       = 10 * time.Minute
	SlowPageFloor = 30 * time.Second
)

// DefaultPorts is the port list a fresh install watches: ssh, and the port
// cyberhudweb is set to listen on while that is beyond loopback.
const DefaultPorts = "ssh=tcp/22,cyberhudweb=tcp/cyberhudweb-lan"

// Accent is the color of the corner brackets.
type Accent = sharedcolor.AccentName

// Accents is the accent codec: the colors the brackets may take.
var Accents = policykit.Enum[Accent]("amber", "green", "white", sharedcolor.AccentNone)

// Orders is the codec of the list order.
var Orders = policykit.Enum(SortPort, SortConfig, SortDownFirst)

// portList is the codec of the port list: text that ParsePorts accepts. A
// stored list that no longer parses is replaced by the default.
func portList() policykit.Codec[string] {
	valid := func(s string) string {
		if _, err := ParsePorts(s); err != nil {
			return err.Error()
		}
		return ""
	}
	c := policykit.String(valid)
	c.Usage = "[label=]proto/port,..."
	c.Normalize = func(v, def string) string {
		if valid(v) != "" {
			return def
		}
		return v
	}
	return c
}

// Effects switches each visual effect off. It stores opt-outs so its zero
// value is every effect on. A slow panel draws none of the animated effects
// regardless. Read the switches through the methods.
type Effects struct {
	NoDecrypt  bool
	NoFade     bool
	NoFlash    bool
	NoSweep    bool
	NoBrackets bool
}

// Decrypt: a port's cells resolve out of scrambled glyphs when its state changes.
func (e Effects) Decrypt() bool { return !e.NoDecrypt }

// Fade: a port fades in when its state changes, and pages fade into each other.
func (e Effects) Fade() bool { return !e.NoFade }

// Flash: a port that just changed state shows in its new color, on panels with
// color.
func (e Effects) Flash() bool { return !e.NoFlash }

// Sweep: a scanline pass over a port's row when its state changes.
func (e Effects) Sweep() bool { return !e.NoSweep }

// Brackets: the corner brackets.
func (e Effects) Brackets() bool { return !e.NoBrackets }

// AllEffects is every effect on: the default look.
func AllEffects() Effects { return Effects{} }

// boolAllowed is the allowed-values list of every effect switch.
var boolAllowed = []string{"true", "false"}

// EffectKeys lists every effect switch, in display order. Each carries its
// catalog option as a literal OptionDefinition, which is what buildtools/doccheck
// matches against the documentation.
var EffectKeys = []policykit.Switch[Effects]{
	{Option: catalog.OptionDefinition{Key: "decrypt", Type: "bool", Summary: "Resolve a port's text out of scrambled glyphs when its state changes.", Default: "true", Allowed: boolAllowed},
		Off: func(e *Effects) *bool { return &e.NoDecrypt }},
	{Option: catalog.OptionDefinition{Key: "fade", Type: "bool", Summary: "Fade a port in when its state changes, and fade between pages.", Default: "true", Allowed: boolAllowed},
		Off: func(e *Effects) *bool { return &e.NoFade }},
	{Option: catalog.OptionDefinition{Key: "flash", Type: "bool", Summary: "Show a port that just changed state in its new color.", Default: "true", Allowed: boolAllowed},
		Off: func(e *Effects) *bool { return &e.NoFlash }},
	{Option: catalog.OptionDefinition{Key: "sweep", Type: "bool", Summary: "Scanline pass over a port's row when its state changes.", Default: "true", Allowed: boolAllowed},
		Off: func(e *Effects) *bool { return &e.NoSweep }},
	{Option: catalog.OptionDefinition{Key: "brackets", Type: "bool", Summary: "Corner brackets framing the panel.", Default: "true", Allowed: boolAllowed},
		Off: func(e *Effects) *bool { return &e.NoBrackets }},
}

// Policy captures the servicemon mode's runtime-configurable parameters.
type Policy struct {
	// Ports is the list of ports to watch, as ParsePorts reads it.
	Ports string
	Sort  SortOrder
	// ShowProcess names the process holding each port that is up, where no
	// label does.
	ShowProcess bool
	// ShowProto writes the protocol after each port number.
	ShowProto bool
	// LoopbackUp counts a socket bound to loopback alone as up.
	LoopbackUp bool
	// Poll is how often the host's sockets are read.
	Poll time.Duration
	// Page is how long each page of ports stays up when they do not all fit.
	Page        time.Duration
	ColorAccent Accent
	Effects     Effects
}

// DefaultPolicy returns the default servicemon policy.
func DefaultPolicy() Policy {
	return Policy{
		Ports:       DefaultPorts,
		Sort:        SortPort,
		ShowProcess: true,
		ShowProto:   true,
		Poll:        DefaultPoll,
		Page:        DefaultPage,
		ColorAccent: "amber",
		Effects:     AllEffects(),
	}
}

// Specs is the port list as entries. A list that does not parse, which
// normalization keeps out of a live policy, reads as the default list.
func (p Policy) Specs() []Spec {
	if specs, err := ParsePorts(p.Ports); err == nil {
		return specs
	}
	specs, _ := ParsePorts(DefaultPorts)
	return specs
}

// PageFor is how long a page stays up on a panel that is fast or slow.
func (p Policy) PageFor(fast bool) time.Duration {
	if fast {
		return p.Page
	}
	return max(p.Page, SlowPageFloor)
}

// Keys is the policy's declaration: the ports and how they show, the
// intervals, the accent, then one switch per effect.
var Keys = []policykit.Key[Policy]{
	policykit.Field("ports", portList(), func(p *Policy) *string { return &p.Ports },
		"Ports to watch: comma-separated [label=]proto/port entries, such as ssh=tcp/22,dns=udp/53. The port word cyberhudweb is the port cyberhudweb listens on; cyberhudweb-lan is the same, listed only while it listens beyond loopback."),
	policykit.Field("sort", Orders, func(p *Policy) *SortOrder { return &p.Sort },
		"Order of the list: by port number, as listed, or with the ports that are down first."),
	policykit.Field("show_process", policykit.Bool(), func(p *Policy) *bool { return &p.ShowProcess },
		"Name the process holding each port that is up, where no label does."),
	policykit.Field("show_proto", policykit.Bool(), func(p *Policy) *bool { return &p.ShowProto },
		"Write the protocol after each port number."),
	policykit.Field("loopback_counts_as_up", policykit.Bool(), func(p *Policy) *bool { return &p.LoopbackUp },
		"Count a socket bound to loopback alone as up."),
	policykit.Field("poll_s", policykit.DurationS(MinPoll, MaxPoll), func(p *Policy) *time.Duration { return &p.Poll },
		"Seconds between reads of the host's sockets."),
	policykit.Field("page_s", policykit.DurationS(MinPage, MaxPage), func(p *Policy) *time.Duration { return &p.Page },
		"Seconds each page of ports stays up when they do not all fit."),
	policykit.Field("color_accent", Accents, func(p *Policy) *Accent { return &p.ColorAccent }, "Corner bracket color."),
	policykit.Switches(func(p *Policy) *Effects { return &p.Effects }, EffectKeys...),
}
