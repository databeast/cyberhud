// Package consoleproto is the cyberhud console protocol: the verb table,
// region identifiers, framing, and the formatters and parsers for the
// daemon's line-oriented text responses. The daemon, cyberhudctl, cyberhudweb
// and doccheck all use it, so the format is defined in one place.
//
// It imports only the standard library. External users depend on the text
// format on the socket, not on this package.
package consoleproto

import "strings"

// Verb is a top-level console command word.
type Verb string

const (
	Quit     Verb = "quit"
	Exit     Verb = "exit"
	Status   Verb = "status"
	GPIO     Verb = "gpio"
	Stemma   Verb = "stemma"
	Display  Verb = "display"
	Help     Verb = "help"
	Config   Verb = "config"
	Policy   Verb = "policy"
	Freeze   Verb = "freeze"
	Input    Verb = "input"
	Keyboard Verb = "keyboard"
)

// VerbSpec is one verb the daemon accepts: its sub-commands, in the order the
// usage text lists them, and its usage line.
type VerbSpec struct {
	Verb  Verb
	Subs  []string
	Usage string
}

// Verbs is every verb the daemon accepts. The display verb also
// accepts a mode ID in place of a sub-command; those come from the mode
// registry, not from this table.
var Verbs = []VerbSpec{
	{Verb: Status, Usage: "status"},
	{Verb: GPIO, Subs: []string{"status", "set", "in", "pins"}, Usage: "gpio <status|set|in|pins> ..."},
	{Verb: Stemma, Subs: []string{"status"}, Usage: "stemma status"},
	{Verb: Display, Subs: []string{"status", "list", "regions", "geometry", "screens", "presets", "modes", "layout", "orientation", "set", "config", "next", "prev", "policy"}, Usage: "display <status|regions|geometry|screens|presets|modes|layout|orientation|set|config|next|prev|<mode>> ..."},
	{Verb: Help, Subs: []string{"modes"}, Usage: "help [modes]"},
	{Verb: Config, Subs: []string{"dump"}, Usage: "config dump"},
	{Verb: Policy, Subs: []string{"dump"}, Usage: "policy dump"},
	{Verb: Freeze, Subs: []string{"policy", "layout", "orientation", "bindings", "all"}, Usage: "freeze [policy|layout|orientation|bindings|all]"},
	{Verb: Input, Subs: []string{"list", "actions", "bindings", "bind", "unbind", "timing"}, Usage: "input <list|actions|bindings|bind|unbind|timing> ..."},
	{Verb: Keyboard, Subs: []string{"status", "grab", "release", "toggle"}, Usage: "keyboard [status|grab|release|toggle]"},
	{Verb: Quit, Usage: "quit"},
	{Verb: Exit, Usage: "exit"},
}

// ParseVerb returns the verb s names, case-insensitively, and whether it is
// one the daemon accepts.
func ParseVerb(s string) (Verb, bool) {
	v := Verb(strings.ToLower(strings.TrimSpace(s)))
	for _, spec := range Verbs {
		if spec.Verb == v {
			return v, true
		}
	}
	return "", false
}
