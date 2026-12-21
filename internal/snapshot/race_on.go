//go:build race

package snapshot

import "testing"

// skipUnderRace skips t: rendering snapshots runs tight per-pixel loops that
// the race detector slows by an order of magnitude, and a render is
// single-goroutine work with nothing for it to find.
//
// A test that reads rendered files must read them from the path the render
// returns, inside the same test: a skipped render leaves no file behind.
func skipUnderRace(t *testing.T) {
	t.Helper()
	t.Skip("snapshot rendering is excluded from -race")
}
