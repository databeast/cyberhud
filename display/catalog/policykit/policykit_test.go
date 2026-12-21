package policykit_test

import (
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/databeast/cyberhud/display/catalog/policykit"
)

type testPolicy struct {
	Hold  time.Duration
	Style string
}

func newTestState() *policykit.State[testPolicy] {
	return policykit.New(policykit.Spec[testPolicy]{
		Verb:    "policykit-test",
		Default: func() testPolicy { return testPolicy{Hold: 5 * time.Second, Style: "a"} },
		Keys: []policykit.Key[testPolicy]{
			policykit.Field("hold", policykit.DurationS(2*time.Second, 60*time.Second),
				func(p *testPolicy) *time.Duration { return &p.Hold }, "Hold time."),
			policykit.Field("style", policykit.Enum("a", "b", "c"),
				func(p *testPolicy) *string { return &p.Style }, "Style.",
				policykit.Allowed("a", "b"), policykit.Hidden()),
		},
	})
}

func TestDurationSParsesWholeSecondsWithinRange(t *testing.T) {
	s := newTestState()
	if got := s.Handle([]string{"hold=10"}); strings.HasPrefix(got, "ERR") {
		t.Fatalf("hold=10 rejected: %s", got)
	}
	if got := s.Get().Hold; got != 10*time.Second {
		t.Errorf("hold = %v, want 10s", got)
	}
	for _, bad := range []string{"hold=1", "hold=61", "hold=x"} {
		if got := s.Handle([]string{bad}); !strings.HasPrefix(got, "ERR") {
			t.Errorf("%s accepted: %q", bad, got)
		}
	}
	if got := s.Get().Hold; got != 10*time.Second {
		t.Errorf("a rejected value changed the policy: %v", got)
	}
}

func TestDurationSRoundTripsThroughSnapshot(t *testing.T) {
	s := newTestState()
	m := s.ToMap(testPolicy{Hold: 7 * time.Second, Style: "b"})
	other := newTestState()
	other.Restore(m)
	if got := other.Get(); got.Hold != 7*time.Second {
		t.Errorf("restored hold = %v, want 7s", got.Hold)
	}
}

func TestHiddenKeyIsOutOfUsageAndOptionsButStillSettable(t *testing.T) {
	s := newTestState()
	if usage := s.Usage(); !strings.Contains(usage, "hold") || strings.Contains(usage, "style") {
		t.Errorf("usage should list hold only: %q", usage)
	}
	var keys []string
	for _, o := range s.Options() {
		keys = append(keys, o.Key)
	}
	if !reflect.DeepEqual(keys, []string{"hold"}) {
		t.Errorf("options = %v, want [hold]", keys)
	}
	if got := s.Handle([]string{"style=b"}); strings.HasPrefix(got, "ERR") {
		t.Fatalf("hidden key rejected: %s", got)
	}
	if got := s.Get().Style; got != "b" {
		t.Errorf("hidden style = %q, want b", got)
	}
}

func TestAllowedReplacesTheCodecList(t *testing.T) {
	s := policykit.New(policykit.Spec[testPolicy]{
		Verb:    "policykit-test-allowed",
		Default: func() testPolicy { return testPolicy{Style: "a"} },
		Keys: []policykit.Key[testPolicy]{
			policykit.Field("style", policykit.Enum("a", "b", "c"),
				func(p *testPolicy) *string { return &p.Style }, "Style.",
				policykit.Allowed("a", "b")),
		},
	})
	opts := s.Options()
	if len(opts) != 1 || !reflect.DeepEqual(opts[0].Allowed, []string{"a", "b"}) {
		t.Errorf("allowed = %+v, want [a b]", opts)
	}
	none := policykit.New(policykit.Spec[testPolicy]{
		Verb:    "policykit-test-allowed-none",
		Default: func() testPolicy { return testPolicy{Style: "a"} },
		Keys: []policykit.Key[testPolicy]{
			policykit.Field("style", policykit.Enum("a", "b"),
				func(p *testPolicy) *string { return &p.Style }, "Style.",
				policykit.Allowed()),
		},
	})
	if got := none.Options()[0].Allowed; len(got) != 0 {
		t.Errorf("Allowed() should list none, got %v", got)
	}
}
