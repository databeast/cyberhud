package policykit

import (
	"strings"
	"sync"

	"github.com/databeast/cyberhud/display/action"
	"github.com/databeast/cyberhud/display/catalog"
	"github.com/databeast/cyberhud/display/catalog/cmdutil"
)

// Spec declares a mode's policy.
type Spec[P any] struct {
	// Verb is the mode's command verb and catalog ID.
	Verb string
	// Default returns the default policy.
	Default func() P
	// Keys are the policy's console keys, in display order.
	Keys []Key[P]
	// Normalize, when set, runs after every field is normalized, for rules
	// that span fields.
	Normalize func(P) P
	// OnChange, when set, is called after every change, outside the lock,
	// with the policy before and after.
	OnChange func(prev, next P)
	// Validate, when set, rejects a console command whose result breaks a
	// rule that spans keys; its text is the ERR reason. Set does not call it:
	// Normalize must repair such a policy, because Set cannot fail.
	Validate func(P) string
	// PostApply, when set, adds lines to a successful command's response
	// (fitness notes). p is the policy after the command.
	PostApply func(applied []string, p P, ctx cmdutil.CommandContext) []string
	// Subcommands are positional verbs, keyed by their first argument
	// (matched case-insensitively), handled before key=value parsing. Each
	// gets the arguments after its name and returns the response.
	Subcommands map[string]func(args []string) string
	// ExtraUsage is appended to the generated usage line, for the
	// sub-commands, e.g. " | launch clear".
	ExtraUsage string
	// Usage, when set, replaces the generated usage line entirely.
	Usage string
}

// State is a mode's live policy, guarded by a lock.
type State[P any] struct {
	spec   Spec[P]
	fields []field[P]
	def    P

	mu sync.RWMutex
	p  P

	// subs are the positional sub-commands, by lowercase name. They are
	// written only during package initialization.
	subs map[string]func([]string) string

	handlerOnce sync.Once
	handler     *cmdutil.CmdHandler
}

// New returns the policy state for spec, holding its normalized default.
func New[P any](spec Spec[P]) *State[P] {
	s := &State[P]{spec: spec, subs: map[string]func([]string) string{}}
	for name, f := range spec.Subcommands {
		s.subs[strings.ToLower(name)] = f
	}
	for _, k := range spec.Keys {
		s.fields = append(s.fields, k.fields()...)
	}
	s.def = spec.Default()
	s.p = s.normalize(spec.Default())
	return s
}

// Verb is the mode's command verb.
func (s *State[P]) Verb() string { return s.spec.Verb }

// Default returns the default policy.
func (s *State[P]) Default() P { return s.spec.Default() }

// Get returns the current policy.
func (s *State[P]) Get() P {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.p
}

// Set replaces the policy, normalizing it first.
func (s *State[P]) Set(p P) {
	s.Update(func(cur *P) { *cur = p })
}

// Update edits the policy in place under the lock, then normalizes it, so a
// read-modify-write cannot lose a concurrent change.
func (s *State[P]) Update(f func(*P)) {
	s.mu.Lock()
	prev := s.p
	next := s.p
	f(&next)
	next = s.normalize(next)
	s.p = next
	s.mu.Unlock()
	if s.spec.OnChange != nil {
		s.spec.OnChange(prev, next)
	}
}

// substyleKey is the policy key that NextSubstyle advances.
const substyleKey = "substyle"

// NextStyle is the action a mode with a substyle key advertises first, and
// handles with NextSubstyle.
var NextStyle = action.Def{ID: "next_style", Label: "Next style"}

// PrevStyle is NextStyle's reverse, handled with PrevSubstyle.
var PrevStyle = action.Def{ID: "prev_style", Label: "Previous style"}

// NextSubstyle advances the policy's "substyle" key to the next value of its
// allowed list, wrapping from the last to the first. An automatic (empty) or
// unknown value moves to the first. It runs through Update, so normalization
// and OnChange apply. It reports false when the policy has no substyle key or
// the key lists no values.
func (s *State[P]) NextSubstyle() bool { return s.stepSubstyle(1) }

// PrevSubstyle is NextSubstyle backwards: the previous value, wrapping from
// the first to the last; an automatic or unknown value moves to the last.
func (s *State[P]) PrevSubstyle() bool { return s.stepSubstyle(-1) }

func (s *State[P]) stepSubstyle(step int) bool {
	f, ok := lookup(s.fields, substyleKey)
	if !ok || len(f.opt.Allowed) == 0 {
		return false
	}
	allowed := f.opt.Allowed
	n := len(allowed)
	s.Update(func(p *P) {
		next := allowed[0]
		if step < 0 {
			next = allowed[n-1]
		}
		cur := f.get(*p)
		for i, v := range allowed {
			if strings.EqualFold(v, cur) {
				next = allowed[((i+step)%n+n)%n]
				break
			}
		}
		if set, r := f.parse(next); r == "" {
			set(p)
		}
	})
	return true
}

// Normalize returns p as Set would store it, without storing it.
func (s *State[P]) Normalize(p P) P { return s.normalize(p) }

func (s *State[P]) normalize(p P) P {
	for _, f := range s.fields {
		f.normalize(&p, s.def)
	}
	if s.spec.Normalize != nil {
		p = s.spec.Normalize(p)
	}
	return p
}

// Handler returns the mode's console command handler. Zero args query the
// policy; key=value args are validated together, then applied.
func (s *State[P]) Handler() *cmdutil.CmdHandler {
	s.handlerOnce.Do(func() {
		keys := make([]cmdutil.KeyDef, 0, len(s.fields))
		for _, f := range s.fields {
			if f.persistOnly {
				continue
			}
			keys = append(keys, cmdutil.KeyDef{Name: f.opt.Key, Validate: func(v string) string {
				_, r := f.parse(v)
				return r
			}})
		}
		s.handler = &cmdutil.CmdHandler{
			Verb: s.spec.Verb,
			Keys: keys,
			Get: func(key string) string {
				if f, ok := lookup(s.fields, key); ok {
					return f.get(s.Get())
				}
				return ""
			},
			Apply: func(key, value string) {
				f, ok := lookup(s.fields, key)
				if !ok {
					return
				}
				if set, r := f.parse(value); r == "" {
					s.Update(set)
				}
			},
		}
		if post := s.spec.PostApply; post != nil {
			s.handler.PostApply = func(applied []string, ctx cmdutil.CommandContext) []string {
				return post(applied, s.Get(), ctx)
			}
		}
		if s.spec.Validate != nil {
			s.handler.Check = s.check
		}
	})
	return s.handler
}

// check is the handler's cross-key check: the policy the pairs would leave,
// against Spec.Validate. It reads the raw result, before Normalize repairs it.
func (s *State[P]) check(pairs []cmdutil.KeyValue) string {
	p := s.Get()
	for _, kv := range pairs {
		if f, ok := lookup(s.fields, kv.Key); ok {
			if set, r := f.parse(kv.Value); r == "" {
				set(&p)
			}
		}
	}
	return s.spec.Validate(p)
}

// Usage is the command's usage line: the verb and every visible key with its
// hint.
func (s *State[P]) Usage() string {
	if s.spec.Usage != "" {
		return s.spec.Usage
	}
	var b strings.Builder
	b.WriteString(s.spec.Verb)
	for _, f := range s.fields {
		if f.hidden {
			continue
		}
		b.WriteString(" [" + f.opt.Key + "=<" + f.usage + ">]")
	}
	b.WriteString(s.spec.ExtraUsage)
	return b.String()
}

// Handle is the command's handler with no context: a sub-command, or the
// key=value handler.
func (s *State[P]) Handle(args []string) string {
	return s.HandleWith(args, cmdutil.CommandContext{})
}

// HandleWith is Handle with the console's context, passed to PostApply.
func (s *State[P]) HandleWith(args []string, ctx cmdutil.CommandContext) string {
	if len(args) > 0 {
		if sub, ok := s.subs[strings.ToLower(args[0])]; ok {
			return sub(args[1:])
		}
	}
	return s.Handler().HandleWith(args, ctx)
}

// Subcommand adds the positional sub-command name, as Spec.Subcommands does,
// for a handler that itself reaches the state (which a Spec literal cannot
// refer to without an initialization cycle). Call it from init.
func (s *State[P]) Subcommand(name string, f func(args []string) string) {
	s.subs[strings.ToLower(name)] = f
}

// Options is the catalog option list: every visible key, with its default
// formatted from the default policy unless given as text.
func (s *State[P]) Options() []catalog.OptionDefinition {
	out := make([]catalog.OptionDefinition, 0, len(s.fields))
	for _, f := range s.fields {
		if f.hidden {
			continue
		}
		opt := f.opt
		if !f.defaultFixed {
			opt.Default = f.get(s.def)
		}
		if opt.Allowed != nil {
			opt.Allowed = append([]string(nil), opt.Allowed...)
		}
		out = append(out, opt)
	}
	return out
}

// ToMap is p as the saved-policy map.
func (s *State[P]) ToMap(p P) map[string]any {
	m := make(map[string]any, len(s.fields))
	for _, f := range s.fields {
		m[f.opt.Key] = f.encode(p)
	}
	return m
}

// Fingerprint encodes every key of p, so any policy change changes it.
func (s *State[P]) Fingerprint(p P) string { return fingerprint(s.fields, p) }

// Fingerprint is State.Fingerprint for code that has the keys but not the
// state, such as a mode's source package.
func Fingerprint[P any](keys []Key[P], p P) string {
	var fs []field[P]
	for _, k := range keys {
		fs = append(fs, k.fields()...)
	}
	return fingerprint(fs, p)
}

func fingerprint[P any](fs []field[P], p P) string {
	parts := make([]string, len(fs))
	for i, f := range fs {
		parts[i] = f.get(p)
	}
	return strings.Join(parts, "|")
}

// Restore applies a saved-policy map over the default policy. Keys of the
// wrong kind, and unknown keys, are ignored.
func (s *State[P]) Restore(data map[string]any) {
	p := s.spec.Default()
	for _, f := range s.fields {
		if v, ok := data[f.opt.Key]; ok {
			f.decode(&p, v)
		}
	}
	s.Set(p)
}

// Snapshotter returns the policy's catalog snapshotter.
func (s *State[P]) Snapshotter() catalog.PolicySnapshotter { return snapshotter[P]{s} }

type snapshotter[P any] struct{ s *State[P] }

func (sn snapshotter[P]) SnapshotPolicy() map[string]any { return sn.s.ToMap(sn.s.Get()) }

func (sn snapshotter[P]) RestorePolicy(data map[string]any) error {
	sn.s.Restore(data)
	return nil
}

// Register publishes the mode's command, with summary as its one-line
// description, and its snapshotter. The catalog definition, which also
// carries the mode's title and category, is the mode's to register, with
// Options from this state.
func (s *State[P]) Register(summary string) {
	catalog.RegisterCommand(catalog.CommandDefinition{
		Verb:       s.spec.Verb,
		Summary:    summary,
		Usage:      s.Usage(),
		Handle:     s.Handle,
		HandleWith: s.HandleWith,
	})
	catalog.RegisterSnapshotter(s.spec.Verb, s.Snapshotter())
}
