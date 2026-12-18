package displaymode

import (
	"strings"
	"testing"

	"pgregory.net/rapid"
)

// substyleValues is every value the substyle key takes: "" (automatic) and
// each of the registry's sub-styles.
func substyleValues() []string {
	return append([]string{""}, templateRegistry.Substyles()...)
}

// =============================================================================
//
// For any of the registry's sub-styles, applying it via the console command and then
// reading the policy shall return the same value.

// =============================================================================

func TestPropertyCmdHandlerGetApplyRoundTrip(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		name := rapid.SampledFrom(templateRegistry.Substyles()).Draw(t, "substyle")

		result := policy.Handle([]string{"substyle=" + name})
		if strings.HasPrefix(result, "ERR") {
			t.Fatalf("valid substyle %q rejected: %s", name, result)
		}

		if got := GetPolicy().Substyle; got != name {
			t.Fatalf("round-trip failed: applied %q, got %q", name, got)
		}
	})
}

// =============================================================================
//
// For any string that is not a recognized key name or whose value fails
// validation, the console command shall return a response prefixed with "ERR " and
// the Policy state shall be unchanged from before the call.

// =============================================================================

func TestPropertyInvalidCommandRejection(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		before := GetPolicy()

		choice := rapid.IntRange(0, 2).Draw(t, "choice")
		var args []string
		switch choice {
		case 0:
			// Unrecognized key
			key := rapid.StringMatching(`[a-z]{3,10}`).Draw(t, "badKey")
			if key == "substyle" {
				key = "badkey"
			}
			args = []string{key + "=somevalue"}
		case 1:
			// Valid key, invalid value
			value := rapid.StringMatching(`[A-Z]{5,15}`).Draw(t, "badValue")
			for _, n := range templateRegistry.Substyles() {
				if strings.EqualFold(n, value) {
					value = "DEFINITELY_INVALID_SUBSTYLE_XYZ123"
					break
				}
			}
			args = []string{"substyle=" + value}
		case 2:
			// Bare token (no = sign)
			token := rapid.StringMatching(`[a-z]{3,8}`).Draw(t, "bareToken")
			args = []string{token}
		}

		result := policy.Handle(args)

		if !strings.HasPrefix(result, "ERR") {
			t.Fatalf("expected ERR prefix for args %v, got: %s", args, result)
		}

		if after := GetPolicy(); after.Substyle != before.Substyle {
			t.Fatalf("policy mutated on invalid command: before=%q, after=%q", before.Substyle, after.Substyle)
		}
	})
}

// =============================================================================
//
// For any Policy value, after SetPolicy(p) followed by GetPolicy(), the
// returned Substyle shall be one of the registry's sub-styles when the input
// was one (after trimming and lowercasing), and "" (automatic) otherwise.

// =============================================================================

func TestPropertyPolicyNormalizationCorrectness(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		subs := templateRegistry.Substyles()

		choice := rapid.IntRange(0, 2).Draw(t, "choice")
		var input string
		switch choice {
		case 0:
			base := rapid.SampledFrom(subs).Draw(t, "base")
			input = rapid.SampledFrom([]string{
				base,
				strings.ToUpper(base),
				"  " + base + "  ",
			}).Draw(t, "caseVariant")
		case 1:
			input = rapid.String().Draw(t, "randomSubstyle")
		case 2:
			input = rapid.SampledFrom([]string{"", "   ", "\t"}).Draw(t, "emptySubstyle")
		}

		SetPolicy(Policy{Substyle: input})
		got := GetPolicy().Substyle

		want := ""
		normalized := strings.ToLower(strings.TrimSpace(input))
		for _, s := range subs {
			if s == normalized {
				want = s
				break
			}
		}
		if got != want {
			t.Fatalf("input %q normalized to %q, want %q", input, got, want)
		}
	})
}
