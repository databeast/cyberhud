//go:build linux

package host

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"golang.org/x/sys/unix"
)

// byLabelDir is where udev publishes one symlink per labeled filesystem,
// named after the label and pointing at the device node.
const byLabelDir = "/dev/disk/by-label"

// volumeLabels returns each labeled block device's filesystem label, read
// from udev's by-label symlinks. Any user can read them; no privilege is
// needed. A host without udev has no such directory and gets an empty map.
func volumeLabels() map[DeviceID]string {
	return labelsFrom(byLabelDir, nodeDeviceID)
}

// labelsFrom reads label symlinks in dir, resolving each to a device through
// devOf, so tests can supply both.
func labelsFrom(dir string, devOf func(path string) (DeviceID, bool)) map[DeviceID]string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	labels := make(map[DeviceID]string, len(entries))
	for _, e := range entries {
		id, ok := devOf(filepath.Join(dir, e.Name()))
		if !ok {
			continue
		}
		if label := unescapeUdev(e.Name()); label != "" {
			labels[id] = label
		}
	}
	return labels
}

// nodeDeviceID returns the major:minor of the device node path names (its
// st_rdev), following symlinks.
func nodeDeviceID(path string) (DeviceID, bool) {
	var st unix.Stat_t
	if err := unix.Stat(path, &st); err != nil {
		return DeviceID{}, false
	}
	rdev := uint64(st.Rdev) // st.Rdev is not uint64 on every architecture
	return DeviceID{Major: unix.Major(rdev), Minor: unix.Minor(rdev)}, true
}

// unescapeUdev decodes the \xNN escapes udev uses in by-label names for
// characters unsafe in a filename (e.g. "My\x20Disk" is "My Disk").
func unescapeUdev(s string) string {
	if !strings.Contains(s, `\x`) {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && i+3 < len(s) && s[i+1] == 'x' {
			if v, err := strconv.ParseUint(s[i+2:i+4], 16, 8); err == nil {
				b.WriteByte(byte(v))
				i += 3
				continue
			}
		}
		b.WriteByte(s[i])
	}
	return b.String()
}
