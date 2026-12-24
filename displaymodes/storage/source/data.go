package source

import (
	"time"

	"github.com/databeast/cyberhud/display/surface/textfmt"
	"github.com/databeast/cyberhud/runtime/host"
)

// MountUsage captures the usage of a single mounted filesystem at a point in time.
type MountUsage struct {
	// Mountpoint is the path the filesystem is mounted at (e.g. "/", "/boot").
	Mountpoint string
	// Device is the backing device or source (e.g. "/dev/sda1", "tmpfs"). May be empty.
	Device string
	// Fstype is the filesystem type (e.g. "ext4", "vfat"). May be empty.
	Fstype string
	// TotalBytes is the total capacity of the filesystem.
	TotalBytes uint64
	// UsedBytes is the space in use: TotalBytes minus every free block, so
	// blocks reserved for root count as used, matching df's Use%.
	UsedBytes uint64
	// FreeBytes is the space available to unprivileged users (df's Avail).
	FreeBytes uint64
	// Label is the filesystem's volume label (e.g. "rootfs"), empty when it has none.
	Label string
	// Dev is the block device holding the filesystem, the key to its rates.
	Dev host.DeviceID
	// Disk is the whole disk the filesystem lives on. Its Name is empty when
	// the hardware could not be traced (network and virtual filesystems).
	Disk host.DiskInfo
	// Read and Write are the filesystem's block-device throughput over the last
	// RateIntervalMS. RatesKnown is false until two counter readings exist,
	// and for a filesystem with no block device of its own.
	Read       host.BytesPerSecond
	Write      host.BytesPerSecond
	RatesKnown bool
	// ReadHistory and WriteHistory are the recent rate samples, oldest first,
	// at most RateHistoryLen of them. They cover only the time the mode has
	// been active.
	ReadHistory  []host.BytesPerSecond
	WriteHistory []host.BytesPerSecond
}

// Percent returns the fraction of the filesystem in use in [0.0, 1.0].
// Returns 0 for a zero-capacity filesystem.
func (m MountUsage) Percent() float64 {
	if m.TotalBytes == 0 {
		return 0
	}
	p := float64(m.UsedBytes) / float64(m.TotalBytes)
	if p < 0 {
		return 0
	}
	if p > 1 {
		return 1
	}
	return p
}

// DiskUsage is one physical disk: what it is, how busy it is and the
// filesystems on it.
type DiskUsage struct {
	host.DiskInfo
	// Read and Write are the whole disk's throughput over the last
	// RateIntervalMS, all its partitions together. RatesKnown is false until
	// two counter readings exist.
	Read       host.BytesPerSecond
	Write      host.BytesPerSecond
	RatesKnown bool
	// ReadHistory and WriteHistory are the recent rate samples, oldest first
	// (see MountUsage).
	ReadHistory  []host.BytesPerSecond
	WriteHistory []host.BytesPerSecond
	// Mounts are the filesystems on the disk, in snapshot order.
	Mounts []MountUsage
}

// StorageSnapshot captures the usage of all monitored filesystems at a point in time.
// Mounts are ordered with the root filesystem first, then most-used first.
// Disks are the physical disks under them, ordered by their first mount.
type StorageSnapshot struct {
	Mounts    []MountUsage
	Disks     []DiskUsage
	Timestamp time.Time
}

// disksOf groups mounts by the whole disk they live on, in order of each
// disk's first mount. Mounts whose disk is unknown belong to none.
func disksOf(mounts []MountUsage) []DiskUsage {
	var disks []DiskUsage
	index := map[host.DeviceID]int{}
	for _, m := range mounts {
		if m.Disk.Name == "" {
			continue
		}
		i, ok := index[m.Disk.Disk]
		if !ok {
			i = len(disks)
			index[m.Disk.Disk] = i
			disks = append(disks, DiskUsage{DiskInfo: m.Disk})
		}
		disks[i].Mounts = append(disks[i].Mounts, m)
	}
	return disks
}

// Usage thresholds, as fractions of capacity. Below WarnFill a filesystem is
// healthy; from WarnFill its pressure rises, reaching full at CritFill. 85% is
// the common production warning level.
const (
	WarnFill = 0.85
	CritFill = 0.95
)

// Pressure is how urgently a filesystem needs attention, as the mode judges
// it: none (Warn false) below WarnFill; from there Level rises from 0 to 1 at
// CritFill and stays 1 above.
type Pressure struct {
	Warn  bool
	Level float64
}

// PressureOf judges a fill fraction in [0,1].
func PressureOf(fill float64) Pressure {
	if fill < WarnFill {
		return Pressure{}
	}
	return Pressure{Warn: true, Level: min(1, (fill-WarnFill)/(CritFill-WarnFill))}
}

// MountView is one filesystem as a style shows it: its usage and its
// pressure.
type MountView struct {
	MountUsage
	Pressure Pressure
}

// DiskView is one physical disk as a style shows it: its hardware and
// activity, the filesystems on it, and the pressure of the fullest of them.
type DiskView struct {
	DiskUsage
	Filesystems []MountView
	Pressure    Pressure
}

// View is what a storage style places. Mounts are ranked by the mode, root
// first, then most used first, so a style that cannot show them all keeps
// the leading ones. Focus is the mount the focus views show; HasFocus is
// false only with no mounts. Disks are the physical disks under the mounts,
// and FocusDisk is the disk holding the focus mount; HasFocusDisk is false
// when that mount's hardware is unknown.
type View struct {
	Mounts       []MountView
	Focus        MountView
	HasFocus     bool
	Disks        []DiskView
	FocusDisk    DiskView
	HasFocusDisk bool
	Unit         textfmt.ByteUnit
}

// ViewOf is the view of s under policy p.
func ViewOf(s StorageSnapshot, p Policy) View {
	v := View{Unit: p.Unit, Mounts: make([]MountView, len(s.Mounts)), Disks: make([]DiskView, len(s.Disks))}
	for i, m := range s.Mounts {
		v.Mounts[i] = MountView{MountUsage: m, Pressure: PressureOf(m.Percent())}
	}
	for i, d := range s.Disks {
		v.Disks[i] = diskViewOf(d)
	}
	if f, ok := s.Focus(p.FocusMount); ok {
		v.Focus, v.HasFocus = MountView{MountUsage: f, Pressure: PressureOf(f.Percent())}, true
		for _, d := range v.Disks {
			if d.Name != "" && d.Name == f.Disk.Name {
				v.FocusDisk, v.HasFocusDisk = d, true
				break
			}
		}
	}
	return v
}

// diskViewOf is the view of one disk: its filesystems with their pressure,
// and the highest of those pressures.
func diskViewOf(d DiskUsage) DiskView {
	dv := DiskView{DiskUsage: d, Filesystems: make([]MountView, len(d.Mounts))}
	for i, m := range d.Mounts {
		mv := MountView{MountUsage: m, Pressure: PressureOf(m.Percent())}
		dv.Filesystems[i] = mv
		if mv.Pressure.Warn && (!dv.Pressure.Warn || mv.Pressure.Level > dv.Pressure.Level) {
			dv.Pressure = mv.Pressure
		}
	}
	return dv
}

// Focus returns the mount the user selected for the focus view (the
// focus_mount policy key). An empty or absent mountpoint falls back to the
// first mount. ok is false only when the snapshot has no mounts.
func (s StorageSnapshot) Focus(mountpoint string) (MountUsage, bool) {
	if len(s.Mounts) == 0 {
		return MountUsage{}, false
	}
	for _, m := range s.Mounts {
		if m.Mountpoint == mountpoint {
			return m, true
		}
	}
	return s.Mounts[0], true
}
