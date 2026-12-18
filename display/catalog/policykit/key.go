package policykit

import (
	"strings"

	"github.com/databeast/cyberhud/display/catalog"
)

// Key is one declared entry of a policy: a field, or a group of effect
// switches. Build keys with Field and Switches.
type Key[P any] interface {
	fields() []field[P]
}

// field is one console key, with its codec bound to a field of P.
type field[P any] struct {
	opt   catalog.OptionDefinition
	usage string
	// defaultFixed is true when opt.Default was given as text (DefaultText,
	// or a switch's literal option); otherwise New formats the default value.
	defaultFixed bool
	hidden       bool
	persistOnly  bool // no console key; see PersistOnly
	get          func(P) string
	// parse returns the setter for a valid value, or the ERR reason.
	parse  func(string) (func(*P), string)
	encode func(P) any
	decode func(*P, any)
	// normalize brings the field into range, against the default policy.
	normalize func(p *P, def P)
}

type fieldKey[P any] struct{ f field[P] }

func (k fieldKey[P]) fields() []field[P] { return []field[P]{k.f} }

// FieldOpt adjusts one field's metadata.
type FieldOpt func(*fieldMeta)

type fieldMeta struct {
	defaultText string
	allowed     []string
	allowedSet  bool
	usage       string
	hidden      bool
	persistOnly bool
}

// DefaultText sets the catalog Default text, where it differs from the
// formatted default value (plasma's speed default reads "1.0").
func DefaultText(s string) FieldOpt { return func(m *fieldMeta) { m.defaultText = s } }

// Allowed replaces the codec's allowed-values list in the catalog; with no
// values the option lists none.
func Allowed(values ...string) FieldOpt {
	return func(m *fieldMeta) { m.allowed, m.allowedSet = values, true }
}

// UsageHint replaces the codec's usage-line hint.
func UsageHint(s string) FieldOpt { return func(m *fieldMeta) { m.usage = s } }

// Hidden keeps the key out of the catalog options and the usage line. It is
// still settable, shown in the query response and saved.
func Hidden() FieldOpt { return func(m *fieldMeta) { m.hidden = true } }

// PersistOnly makes the field part of the saved policy, its restore,
// normalization and fingerprint, with no console key at all: a list the mode
// edits through its own sub-commands.
func PersistOnly() FieldOpt { return func(m *fieldMeta) { m.hidden, m.persistOnly = true, true } }

// Field declares the policy key name, stored at the field at returns, read
// and written through c.
func Field[P, V any](name string, c Codec[V], at func(*P) *V, summary string, opts ...FieldOpt) Key[P] {
	var meta fieldMeta
	for _, o := range opts {
		o(&meta)
	}
	allowed := c.Allowed
	if meta.allowedSet {
		allowed = meta.allowed
	}
	usage := c.Usage
	if meta.usage != "" {
		usage = meta.usage
	}
	value := func(p P) V { return *at(&p) }
	f := field[P]{
		opt: catalog.OptionDefinition{
			Key:     name,
			Type:    c.Type,
			Summary: summary,
			Default: meta.defaultText,
			Allowed: allowed,
		},
		usage:        usage,
		defaultFixed: meta.defaultText != "",
		hidden:       meta.hidden,
		persistOnly:  meta.persistOnly,
		get:          func(p P) string { return c.Format(value(p)) },
		parse: func(s string) (func(*P), string) {
			v, err := c.Parse(s)
			if err != nil {
				return nil, err.Error()
			}
			return func(p *P) { *at(p) = v }, ""
		},
		encode: func(p P) any { return c.Encode(value(p)) },
		decode: func(p *P, a any) {
			if v, ok := c.Decode(a); ok {
				*at(p) = v
			}
		},
		normalize: func(p *P, def P) {
			if c.Normalize != nil {
				*at(p) = c.Normalize(*at(p), value(def))
			}
		},
	}
	return fieldKey[P]{f}
}

// Switch is one effect switch over an effects struct E that stores opt-outs,
// so E's zero value is every effect on. Option is the switch's literal
// catalog entry; Off returns the opt-out flag behind it.
type Switch[E any] struct {
	Option catalog.OptionDefinition
	Off    func(*E) *bool
}

// Key is the switch's policy key, e.g. "glow".
func (s Switch[E]) Key() string { return s.Option.Key }

// Get reports whether the effect is on in e.
func (s Switch[E]) Get(e E) bool { return !*s.Off(&e) }

// Set turns the effect on or off in e.
func (s Switch[E]) Set(e *E, on bool) { *s.Off(e) = !on }

// LookupSwitch returns the switch named key.
func LookupSwitch[E any](sw []Switch[E], key string) (Switch[E], bool) {
	for _, s := range sw {
		if s.Key() == key {
			return s, true
		}
	}
	return Switch[E]{}, false
}

// Switches declares a group of effect switches stored in the E at returns,
// one bool key per switch, in order.
func Switches[P, E any](at func(*P) *E, sw ...Switch[E]) Key[P] {
	b := Bool()
	var fs []field[P]
	for _, s := range sw {
		fs = append(fs, field[P]{
			opt:          s.Option,
			usage:        b.Usage,
			defaultFixed: true,
			get:          func(p P) string { return b.Format(s.Get(*at(&p))) },
			parse: func(v string) (func(*P), string) {
				on, err := b.Parse(v)
				if err != nil {
					return nil, err.Error()
				}
				return func(p *P) { s.Set(at(p), on) }, ""
			},
			encode: func(p P) any { return s.Get(*at(&p)) },
			decode: func(p *P, a any) {
				if on, ok := b.Decode(a); ok {
					s.Set(at(p), on)
				}
			},
			normalize: func(*P, P) {},
		})
	}
	return switchKey[P]{fs}
}

// Nest lifts keys declared on X onto a policy P that holds an X at at, so a
// policy can embed another's keys unchanged: names, codecs, ERR text, saved
// values and fingerprint.
func Nest[P, X any](at func(*P) *X, keys ...Key[X]) Key[P] {
	var fs []field[P]
	for _, k := range keys {
		for _, f := range k.fields() {
			fs = append(fs, field[P]{
				opt:          f.opt,
				usage:        f.usage,
				defaultFixed: f.defaultFixed,
				hidden:       f.hidden,
				persistOnly:  f.persistOnly,
				get:          func(p P) string { return f.get(*at(&p)) },
				parse: func(s string) (func(*P), string) {
					set, r := f.parse(s)
					if r != "" {
						return nil, r
					}
					return func(p *P) { set(at(p)) }, ""
				},
				encode:    func(p P) any { return f.encode(*at(&p)) },
				decode:    func(p *P, a any) { f.decode(at(p), a) },
				normalize: func(p *P, def P) { f.normalize(at(p), *at(&def)) },
			})
		}
	}
	return switchKey[P]{fs}
}

type switchKey[P any] struct{ fs []field[P] }

func (k switchKey[P]) fields() []field[P] { return k.fs }

// lookup finds the console key named name, case-insensitively; persist-only
// fields have none.
func lookup[P any](fs []field[P], name string) (field[P], bool) {
	for _, f := range fs {
		if !f.persistOnly && strings.EqualFold(f.opt.Key, name) {
			return f, true
		}
	}
	return field[P]{}, false
}
