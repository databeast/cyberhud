package attractkit

// Text pools. A scene keeps its wording in a pool of ready-made entries in its
// own package, so the words keep the scene's theme, and takes one entry per
// run. The pick comes from the run's Seed, which changes exactly when a new
// cycle starts: the text holds still for the whole of a run, differs from the
// last one, and is the same every time for the same seed (so a snapshot is
// stable).
//
// Pools are ASCII only: the bitmap faces have no glyphs beyond it.

// Choose is the pool entry this run uses. salt keeps two pools in one scene
// from always picking the same index. The pool must not be empty.
func Choose[T any](c *Canvas, pool []T, salt uint32) T {
	return pool[c.Pick(len(pool), salt, 0x7001)]
}

// Sample is n distinct entries of the pool, in an order set by the seed; all
// of the pool when it has fewer than n. The pool is left as it was.
func Sample[T any](c *Canvas, pool []T, n int, salt uint32) []T {
	idx := make([]int, len(pool))
	for i := range idx {
		idx[i] = i
	}
	n = min(n, len(pool))
	out := make([]T, 0, n)
	for i := 0; i < n; i++ {
		j := i + c.Pick(len(pool)-i, salt, 0x7002+uint32(i))
		idx[i], idx[j] = idx[j], idx[i]
		out = append(out, pool[idx[i]])
	}
	return out
}
