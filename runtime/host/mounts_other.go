//go:build !linux

package host

// Mounts returns no filesystems off Linux (no portable mount table or statfs
// is wired here).
func Mounts(showAll bool) ([]Mount, error) {
	_ = showAll
	return nil, nil
}
