package tests_test

import (
	"testing"
	"time"

	"github.com/databeast/cyberhud/display/modes/stemma"
	"github.com/databeast/cyberhud/display/modes/stemma/source"
	"pgregory.net/rapid"
)

// Scanner lifecycle.
//
// There is one I2C scanner per process, shared by every region showing the
// stemma mode. It runs only while at least one instance is active:
//   - before any Activate, source.Current() is nil
//   - the first Activate starts it, and every active instance sees the same one
//   - Deactivate by one instance leaves it running for the others
//   - the last Deactivate stops it

// useNoBus points the shared scanner at a bus that does not exist, so the
// tests start and stop a real scanner without touching hardware.
func useNoBus() {
	stemma.SetScannerConfig([]string{"/dev/i2c-99"}, time.Second)
}

func TestScanner_runsOnlyWhileActive(t *testing.T) {
	useNoBus()
	inst := stemma.NewInstanceForTest()

	if got := source.Current(); got != nil {
		t.Fatalf("before Activate(), Current() = %v, want nil", got)
	}
	inst.Activate()
	if source.Current() == nil {
		t.Fatal("after Activate(), Current() is nil: scanner was not started")
	}
	inst.Deactivate()
	if got := source.Current(); got != nil {
		t.Fatalf("after Deactivate(), Current() = %v, want nil", got)
	}
}

func TestScanner_sharedBetweenInstances(t *testing.T) {
	useNoBus()
	a, b := stemma.NewInstanceForTest(), stemma.NewInstanceForTest()

	a.Activate()
	first := source.Current()
	b.Activate()
	if source.Current() != first {
		t.Fatal("a second instance started its own scanner instead of sharing")
	}

	a.Deactivate()
	if source.Current() != first {
		t.Fatal("one instance deactivating stopped the scanner another still uses")
	}
	b.Deactivate()
	if got := source.Current(); got != nil {
		t.Fatalf("after the last Deactivate(), Current() = %v, want nil", got)
	}
}

func TestScanner_activateAndDeactivateAreIdempotent(t *testing.T) {
	useNoBus()
	a, b := stemma.NewInstanceForTest(), stemma.NewInstanceForTest()

	a.Activate()
	a.Activate() // must not count as a second holder
	b.Activate()
	a.Deactivate()
	a.Deactivate() // must not release b's hold
	if source.Current() == nil {
		t.Fatal("repeated calls by one instance released another instance's hold")
	}
	b.Deactivate()
	if got := source.Current(); got != nil {
		t.Fatalf("Current() = %v after every instance deactivated, want nil", got)
	}
}

// For any sequence of Activate/Deactivate calls across several instances, the
// scanner exists exactly while some instance is active.
func TestScanner_followsActiveInstances(t *testing.T) {
	useNoBus()
	rapid.Check(t, func(t *rapid.T) {
		const n = 3
		insts := make([]interface {
			Activate()
			Deactivate()
		}, n)
		active := make([]bool, n)
		for i := range insts {
			insts[i] = stemma.NewInstanceForTest()
		}
		defer func() {
			for i := range insts {
				insts[i].Deactivate()
			}
		}()

		steps := rapid.IntRange(1, 30).Draw(t, "steps")
		for s := 0; s < steps; s++ {
			i := rapid.IntRange(0, n-1).Draw(t, "instance")
			if rapid.Bool().Draw(t, "activate") {
				insts[i].Activate()
				active[i] = true
			} else {
				insts[i].Deactivate()
				active[i] = false
			}

			anyActive := false
			for _, a := range active {
				anyActive = anyActive || a
			}
			if got := source.Current() != nil; got != anyActive {
				t.Fatalf("step %d: scanner running = %v, want %v (active = %v)", s, got, anyActive, active)
			}
		}
	})
}
