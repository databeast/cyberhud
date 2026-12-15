package displaymode

import (
	"testing"

	"github.com/databeast/cyberhud/runtime/action"
	"pgregory.net/rapid"
)

// =============================================================================
//
// For any fixed Policy state, calling RenderCacheKey() multiple times without
// changing the Policy shall return the same string on every call.

// =============================================================================

func TestPropertyRenderCacheKeyDeterminism(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		SetPolicy(Policy{Substyle: rapid.SampledFrom(substyleValues()).Draw(t, "substyle")})

		sig1 := RenderCacheKey()
		sig2 := RenderCacheKey()
		sig3 := RenderCacheKey()

		if sig1 != sig2 || sig2 != sig3 {
			t.Fatalf("RenderCacheKey not deterministic: %q, %q, %q", sig1, sig2, sig3)
		}
	})
}

// =============================================================================
//
// For any two distinct Policy.Substyle values, the strings returned by
// RenderCacheKey() shall be different.

// =============================================================================

func TestPropertyRenderCacheKeySensitivity(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		values := substyleValues()
		idx1 := rapid.IntRange(0, len(values)-1).Draw(t, "idx1")
		idx2 := rapid.IntRange(0, len(values)-1).Filter(func(i int) bool {
			return i != idx1
		}).Draw(t, "idx2")

		SetPolicy(Policy{Substyle: values[idx1]})
		sig1 := RenderCacheKey()

		SetPolicy(Policy{Substyle: values[idx2]})
		sig2 := RenderCacheKey()

		if sig1 == sig2 {
			t.Fatalf("RenderCacheKey same for different substyles %q and %q: %q",
				values[idx1], values[idx2], sig1)
		}
	})
}

// =============================================================================
//
// For any Policy state, len(RenderCacheKey()) shall be at most 512 bytes.

// =============================================================================

func TestPropertyRenderCacheKeyLengthInvariant(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		SetPolicy(Policy{Substyle: rapid.SampledFrom(substyleValues()).Draw(t, "substyle")})

		sig := RenderCacheKey()
		if len(sig) > 512 {
			t.Fatalf("RenderCacheKey length %d exceeds 512 bytes", len(sig))
		}
		if len(sig) == 0 {
			t.Fatal("RenderCacheKey returned empty string")
		}
	})
}

// =============================================================================
//
// For any action.Action value not equal to action.Left or action.Right,
// Handler{}.HandleAction(act, cursor, itemCount) shall return a zero-value
// action.Result{}.

// =============================================================================

func TestPropertyUnhandledActionsReturnZeroResult(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		// Generate any action that is NOT Left or Right
		act := action.Action(rapid.Uint8().Filter(func(a uint8) bool {
			return action.Action(a) != action.Left && action.Action(a) != action.Right
		}).Draw(t, "action"))

		cursor := rapid.IntRange(0, 100).Draw(t, "cursor")
		itemCount := rapid.IntRange(0, 100).Draw(t, "itemCount")

		result := Handler{}.HandleAction(act, cursor, itemCount)

		zero := action.Result{}
		if result != zero {
			t.Fatalf("action %d returned non-zero result: %+v", act, result)
		}
	})
}
