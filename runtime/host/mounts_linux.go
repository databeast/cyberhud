//go:build linux

package host

import (
	"strconv"
	"strings"

	"github.com/prometheus/procfs"
	"golang.org/x/sys/unix"
)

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

// Mounts reads the mount table (/proc/self/mountinfo, through procfs) and
// queries each filesystem with statfs(2), in the order the kernel lists them,
// attaching each one's volume label if it has one. Skipped: pseudo and
// virtual filesystems (tmpfs, overlay, cgroup, ...) unless showAll is set, a
// repeated mountpoint, a second mount of a filesystem already listed (a bind
// mount, of its root or of a subdirectory), and filesystems with no capacity.
func Mounts(showAll bool) ([]Mount, error) {
	f, err := procfs.NewDefaultFS()
	if err != nil {
		return nil, err
	}
	return mountsFS(f, showAll)
}

// mountsFS is Mounts against a given proc filesystem, so tests can supply
// their own mountinfo. procfs rejects the whole table if any line is
// malformed.
func mountsFS(f procfs.FS, showAll bool) ([]Mount, error) {
	infos, err := f.GetMounts()
	if err != nil {
		return nil, err
	}

	// statfs reports per filesystem, so every mount of one device shows the
	// same space; only the first is kept.
	seenPoint := make(map[string]bool)
	seenDev := make(map[DeviceID]bool)
	labels := volumeLabels()
	var mounts []Mount

	for _, mi := range infos {
		if !showAll && pseudoFstypes[mi.FSType] {
			continue
		}
		mountpoint := unescapeMount(mi.MountPoint)
		dev, _ := parseMajorMinor(mi.MajorMinorVer)
		if seenPoint[mountpoint] || seenDev[dev] {
			continue
		}

		usage, ok := statfsUsage(mountpoint)
		if !ok || usage.TotalBytes == 0 {
			continue
		}
		usage.Mountpoint = mountpoint
		usage.Device = unescapeMount(mi.Source)
		usage.Fstype = mi.FSType
		usage.Dev = dev
		usage.Label = labels[dev]

		seenPoint[mountpoint] = true
		seenDev[dev] = true
		mounts = append(mounts, usage)
	}
	return mounts, nil
}

// parseMajorMinor parses mountinfo's "major:minor" device field.
func parseMajorMinor(s string) (DeviceID, bool) {
	maj, min, ok := strings.Cut(s, ":")
	if !ok {
		return DeviceID{}, false
	}
	a, err1 := strconv.ParseUint(maj, 10, 32)
	b, err2 := strconv.ParseUint(min, 10, 32)
	if err1 != nil || err2 != nil {
		return DeviceID{}, false
	}
	return DeviceID{Major: uint32(a), Minor: uint32(b)}, true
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

// unescapeMount decodes the octal escapes the kernel uses in mount tables for
// spaces (\040), tabs (\011), newlines (\012) and backslashes (\134). procfs
// does not decode them.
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
