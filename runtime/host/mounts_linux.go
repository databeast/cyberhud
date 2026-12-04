//go:build linux

package host

import (
	"bufio"
	"os"
	"strings"

	"golang.org/x/sys/unix"
)

// procMounts is the kernel's list of mounted filesystems.
const procMounts = "/proc/mounts"

// pseudoFstypes are filesystem types that do not represent real block storage.
// Mounts reports them only when showAll is set.
var pseudoFstypes = map[string]bool{
	"proc": true, "sysfs": true, "devtmpfs": true, "devpts": true,
	"tmpfs": true, "cgroup": true, "cgroup2": true, "pstore": true,
	"bpf": true, "tracefs": true, "debugfs": true, "securityfs": true,
	"mqueue": true, "hugetlbfs": true, "overlay": true, "squashfs": true,
	"autofs": true, "fusectl": true, "configfs": true, "ramfs": true,
	"binfmt_misc": true, "efivarfs": true, "nsfs": true,
}

// Mounts reads /proc/mounts and queries each filesystem with statfs(2), in the
// order the kernel lists them, attaching each one's volume label if it has one. Pseudo and virtual filesystems (tmpfs, overlay,
// cgroup, ...) are skipped unless showAll is set, as are repeated mountpoints
// (bind mounts) and filesystems with no capacity.
func Mounts(showAll bool) ([]Mount, error) {
	return mountsFrom(procMounts, showAll)
}

// mountsFrom is Mounts reading the mount table at path, so tests can supply
// their own.
func mountsFrom(path string, showAll bool) ([]Mount, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	seen := make(map[string]bool)
	labels := volumeLabels()
	var mounts []Mount

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) < 3 {
			continue
		}
		device := unescapeMount(fields[0])
		mountpoint := unescapeMount(fields[1])
		fstype := fields[2]

		if !showAll && pseudoFstypes[fstype] {
			continue
		}
		if seen[mountpoint] {
			continue
		}

		usage, ok := statfsUsage(mountpoint)
		if !ok || usage.TotalBytes == 0 {
			continue
		}
		usage.Mountpoint = mountpoint
		usage.Device = device
		usage.Fstype = fstype
		usage.Dev = deviceID(mountpoint)
		usage.Label = labels[usage.Dev]

		seen[mountpoint] = true
		mounts = append(mounts, usage)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return mounts, nil
}

// statfsUsage queries statfs(2) for a mountpoint and returns byte totals.
// Used/free are computed against the blocks available to unprivileged users,
// matching what `df` reports.
func statfsUsage(mountpoint string) (Mount, bool) {
	var st unix.Statfs_t
	if err := unix.Statfs(mountpoint, &st); err != nil {
		return Mount{}, false
	}
	bsize := uint64(st.Bsize)
	if bsize == 0 {
		return Mount{}, false
	}
	total := st.Blocks * bsize
	avail := st.Bavail * bsize
	// Used = total minus free-to-root; reserved blocks count as used so the bar
	// matches df's "Use%".
	freeToRoot := st.Bfree * bsize
	used := total - freeToRoot
	return Mount{
		TotalBytes: total,
		UsedBytes:  used,
		FreeBytes:  avail,
	}, true
}

// deviceID returns the major:minor of the device holding mountpoint (its
// st_dev), or zero if it cannot be stat'd.
func deviceID(mountpoint string) DeviceID {
	var st unix.Stat_t
	if err := unix.Stat(mountpoint, &st); err != nil {
		return DeviceID{}
	}
	dev := uint64(st.Dev) // st.Dev is not uint64 on every architecture
	return DeviceID{Major: unix.Major(dev), Minor: unix.Minor(dev)}
}

// unescapeMount decodes the octal escapes used in /proc/mounts for spaces (\040),
// tabs (\011), newlines (\012) and backslashes (\134).
func unescapeMount(s string) string {
	if !strings.ContainsRune(s, '\\') {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && i+3 < len(s) {
			// Attempt a 3-digit octal escape (e.g. \040 for space).
			if v, ok := parseOctal(s[i+1 : i+4]); ok {
				b.WriteByte(v)
				i += 3
				continue
			}
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

func parseOctal(s string) (byte, bool) {
	if len(s) != 3 {
		return 0, false
	}
	v := 0
	for _, c := range s {
		if c < '0' || c > '7' {
			return 0, false
		}
		v = v*8 + int(c-'0')
	}
	if v > 255 {
		return 0, false
	}
	return byte(v), true
}
