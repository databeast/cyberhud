//go:build !race

package snapshot

import "testing"

// skipUnderRace is a no-op unless the tests are built with -race.
func skipUnderRace(t *testing.T) { t.Helper() }
