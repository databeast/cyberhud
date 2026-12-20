package policykit_test

import (
	"testing"

	"github.com/databeast/cyberhud/display/catalog/policykit"
)

type substylePolicy struct{ Substyle string }

func newSubstyleState() *policykit.State[substylePolicy] {
	names := []string{"alpha", "beta", "gamma"}
	return policykit.New(policykit.Spec[substylePolicy]{
		Verb:    "nextsubstyle-test",
		Default: func() substylePolicy { return substylePolicy{} },
		Keys: []policykit.Key[substylePolicy]{
			policykit.Field("substyle", policykit.Substyle(names, func(s string) string { return s }),
				func(p *substylePolicy) *string { return &p.Substyle }, "sub-style"),
		},
	})
}

func TestNextSubstyleStepsThroughTheListAndWraps(t *testing.T) {
	s := newSubstyleState()
	for _, want := range []string{"alpha", "beta", "gamma", "alpha"} {
		if !s.NextSubstyle() {
			t.Fatal("NextSubstyle reported no substyle key")
		}
		if got := s.Get().Substyle; got != want {
			t.Fatalf("substyle = %q, want %q", got, want)
		}
	}
}

func TestNextSubstyleRunsOnChange(t *testing.T) {
	var changes int
	s := policykit.New(policykit.Spec[substylePolicy]{
		Verb:     "nextsubstyle-onchange-test",
		Default:  func() substylePolicy { return substylePolicy{} },
		OnChange: func(_, _ substylePolicy) { changes++ },
		Keys: []policykit.Key[substylePolicy]{
			policykit.Field("substyle", policykit.Substyle([]string{"alpha", "beta"}, func(s string) string { return s }),
				func(p *substylePolicy) *string { return &p.Substyle }, "sub-style"),
		},
	})
	s.NextSubstyle()
	if changes != 1 {
		t.Fatalf("OnChange ran %d times, want 1", changes)
	}
}

func TestNextSubstyleWithoutASubstyleKey(t *testing.T) {
	type noSub struct{ Speed int }
	s := policykit.New(policykit.Spec[noSub]{
		Verb:    "nextsubstyle-none-test",
		Default: func() noSub { return noSub{} },
	})
	if s.NextSubstyle() {
		t.Fatal("NextSubstyle reported success on a policy with no substyle key")
	}
}
