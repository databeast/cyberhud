//go:build linux

package host

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// sysfsSectorBytes is the unit of a block device's "size" file, always 512
// bytes whatever the device's real sector size.
const sysfsSectorBytes = 512

// maxStackDepth bounds how many layers of stacked devices (a device-mapper
// volume on a RAID on a partition) are followed down to the hardware.
const maxStackDepth = 4

// ReadDiskInfo describes the whole disk behind the block device dev, from
// sysfs. Any user can read it; no privilege is needed. ok is false when sysfs
// does not know the device.
func ReadDiskInfo(dev DeviceID) (DiskInfo, bool) {
	return diskInfoFrom(sysRoot, dev)
}

// diskInfoFrom is ReadDiskInfo against a given sysfs root, so tests can
// supply their own tree.
func diskInfoFrom(root string, dev DeviceID) (DiskInfo, bool) {
	dir, err := filepath.EvalSymlinks(filepath.Join(root, "dev", "block", strconv.FormatUint(uint64(dev.Major), 10)+":"+strconv.FormatUint(uint64(dev.Minor), 10)))
	if err != nil {
		return DiskInfo{}, false
	}
	dir = wholeDisk(dir)
	for range maxStackDepth {
		under := firstSlave(root, dir)
		if under == "" {
			break
		}
		dir = wholeDisk(under)
	}

	info := DiskInfo{Name: filepath.Base(dir)}
	if id, ok := readDeviceFile(filepath.Join(dir, "dev")); ok {
		info.Disk = id
	}
	info.Kind = kindOf(dir, info.Name)
	info.Model = firstLine(dir, "device/model", "device/name")
	if sectors, err := strconv.ParseUint(firstLine(dir, "size"), 10, 64); err == nil {
		info.SizeBytes = sectors * sysfsSectorBytes
	}
	info.Temp, info.HasTemp = readTemp(dir)
	return info, true
}

// wholeDisk is the disk directory for a sysfs block directory: its parent
// when dir is a partition, dir itself otherwise.
func wholeDisk(dir string) string {
	if _, err := os.Stat(filepath.Join(dir, "partition")); err == nil {
		return filepath.Dir(dir)
	}
	return dir
}

// firstSlave is the sysfs block directory of the first device a stacked
// device (device-mapper, RAID) is built on, or "" when dir is not stacked.
func firstSlave(root, dir string) string {
	slaves, err := os.ReadDir(filepath.Join(dir, "slaves"))
	if err != nil || len(slaves) == 0 {
		return ""
	}
	path, err := filepath.EvalSymlinks(filepath.Join(root, "class", "block", slaves[0].Name()))
	if err != nil {
		return ""
	}
	return path
}

// kindOf is the hardware kind of the whole disk in dir, from its kernel name,
// the bus it hangs off and whether it spins.
func kindOf(dir, name string) DiskKind {
	switch {
	case strings.HasPrefix(name, "mmcblk"):
		if firstLine(dir, "device/type") == "MMC" {
			return DiskEMMC
		}
		return DiskSD
	case strings.HasPrefix(name, "nvme"):
		return DiskNVMe
	case strings.HasPrefix(name, "zram"), strings.HasPrefix(name, "loop"), strings.HasPrefix(name, "ram"):
		return DiskVirtual
	}
	if resolved, err := filepath.EvalSymlinks(dir); err == nil && strings.Contains(resolved, "/usb") {
		return DiskUSB
	}
	if strings.HasPrefix(name, "sd") || strings.HasPrefix(name, "vd") || strings.HasPrefix(name, "hd") {
		if firstLine(dir, "queue/rotational") == "1" {
			return DiskHDD
		}
		return DiskSSD
	}
	return DiskUnknown
}

// readTemp reads the disk's own temperature sensor, which the kernel exposes
// as a hwmon device under the disk's controller (the nvme driver, and
// drivetemp for SATA). ok is false when there is none.
func readTemp(dir string) (Celsius, bool) {
	for _, pattern := range []string{"device/hwmon/hwmon*/temp1_input", "device/hwmon*/temp1_input"} {
		matches, _ := filepath.Glob(filepath.Join(dir, pattern))
		for _, m := range matches {
			milli, err := strconv.ParseInt(firstLine(filepath.Dir(m), filepath.Base(m)), 10, 64)
			if err == nil {
				return Celsius(float64(milli) / 1000), true
			}
		}
	}
	return 0, false
}

// firstLine is the trimmed text of the first of the files under dir that
// exists and is not empty, or "".
func firstLine(dir string, files ...string) string {
	for _, f := range files {
		b, err := os.ReadFile(filepath.Join(dir, f))
		if err != nil {
			continue
		}
		if s := strings.TrimSpace(string(b)); s != "" {
			return s
		}
	}
	return ""
}

// readDeviceFile parses a sysfs "dev" file ("259:0").
func readDeviceFile(path string) (DeviceID, bool) {
	b, err := os.ReadFile(path)
	if err != nil {
		return DeviceID{}, false
	}
	return parseMajorMinor(strings.TrimSpace(string(b)))
}
