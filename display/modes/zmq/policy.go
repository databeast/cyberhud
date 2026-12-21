package zmq

import (
	"github.com/databeast/cyberhud/display/catalog/policykit"
	"github.com/databeast/cyberhud/display/modes/zmq/content"
)

// policy is the mode's live policy; content.Keys declares it. Every change is
// handed to the receiver, which reconnects when the endpoint, socket type or
// topic changed.
var policy = policykit.New(policykit.Spec[content.Policy]{
	Verb:     "zmq",
	Default:  content.DefaultPolicy,
	Keys:     content.Keys,
	OnChange: func(_, next content.Policy) { content.SetPolicy(next) },
	Subcommands: map[string]func([]string) string{
		"clear": func([]string) string {
			content.Clear()
			return "OK zmq cleared"
		},
	},
	ExtraUsage: " | zmq clear",
})

func GetPolicy() content.Policy { return policy.Get() }

func SetPolicy(p content.Policy) { policy.Set(p) }
