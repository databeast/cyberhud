package signcheck

import (
	"fmt"
	"hash/fnv"
	"strings"
	"testing"
)

// recorder collects Covers' failures instead of failing the test.
type recorder struct {
	testing.TB
	errs []string
}

func (r *recorder) Helper() {}
func (r *recorder) Errorf(format string, args ...any) {
	r.errs = append(r.errs, fmt.Sprintf(format, args...))
}

type face interface{ ID() string }
type namedFace string

func (f namedFace) ID() string { return string(f) }

type inner struct{ N int }

type cfg struct {
	A      int
	B      string
	P      *inner
	S      []inner
	F      face
	hidden float64
}

func full(c cfg) uint64 {
	h := fnv.New64a()
	fmt.Fprint(h, c.A, "|", c.B, "|", c.P != nil, "|")
	if c.P != nil {
		fmt.Fprint(h, c.P.N, "|")
	}
	fmt.Fprint(h, len(c.S), "|")
	for _, s := range c.S {
		fmt.Fprint(h, s.N, "|")
	}
	if c.F != nil {
		fmt.Fprint(h, c.F.ID())
	}
	fmt.Fprint(h, "|", c.hidden)
	return h.Sum64()
}

func base() cfg {
	return cfg{A: 1, B: "b", P: &inner{N: 2}, S: []inner{{N: 3}}, F: namedFace("x"), hidden: 0.5}
}

func TestCoversPassesAFullSignature(t *testing.T) {
	r := &recorder{TB: t}
	Covers(r, base(), full, []any{namedFace("x"), namedFace("y")})
	if len(r.errs) != 0 {
		t.Fatalf("unexpected failures: %v", r.errs)
	}
}

func TestCoversReportsEachIgnoredField(t *testing.T) {
	cases := map[string]func(cfg) cfg{
		"A":      func(c cfg) cfg { c.A = 0; return c },
		"P.*.N":  func(c cfg) cfg { c.P = &inner{N: 0}; return c },
		"S.[0]":  func(c cfg) cfg { c.S = []inner{{N: 0}}; return c },
		"F":      func(c cfg) cfg { c.F = nil; return c },
		"hidden": func(c cfg) cfg { c.hidden = 0; return c },
	}
	for field, blank := range cases {
		r := &recorder{TB: t}
		Covers(r, base(), func(c cfg) uint64 { return full(blank(c)) }, []any{namedFace("x"), namedFace("y")})
		found := false
		for _, e := range r.errs {
			if strings.Contains(e, field) {
				found = true
			}
		}
		if !found {
			t.Errorf("ignoring %s went unreported; got %v", field, r.errs)
		}
	}
}

func TestCoversLeavesBaseUntouched(t *testing.T) {
	b := base()
	r := &recorder{TB: t}
	Covers(r, b, full, []any{namedFace("y")})
	if b.P.N != 2 || b.S[0].N != 3 {
		t.Fatalf("base mutated: P.N=%d S[0].N=%d", b.P.N, b.S[0].N)
	}
}

func TestCoversHonoursSkip(t *testing.T) {
	r := &recorder{TB: t}
	ignoreA := func(c cfg) uint64 { c.A = 0; return full(c) }
	Covers(r, base(), ignoreA, []any{namedFace("y")}, "A")
	if len(r.errs) != 0 {
		t.Fatalf("skipped field reported: %v", r.errs)
	}
}
