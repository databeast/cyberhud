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

// StorageSnapshot captures the usage of all monitored filesystems at a point in time.
// Mounts are ordered with the root filesystem first, then most-used first.
type StorageSnapshot struct {
	Mounts    []MountUsage
	Timestamp time.Time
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

// View is what a storage style places. Mounts are ranked by the mode, root
// first, then most used first, so a style that cannot show them all keeps
// the leading ones. Focus is the mount the focus view shows; HasFocus is
// false only with no mounts.
type View struct {
	Mounts   []MountView
	Focus    MountView
	HasFocus bool
	Unit     textfmt.ByteUnit
}

// ViewOf is the view of s under policy p.
func ViewOf(s StorageSnapshot, p Policy) View {
	v := View{Unit: p.Unit, Mounts: make([]MountView, len(s.Mounts))}
	for i, m := range s.Mounts {
		v.Mounts[i] = MountView{MountUsage: m, Pressure: PressureOf(m.Percent())}
	}
	if f, ok := s.Focus(p.FocusMount); ok {
		v.Focus, v.HasFocus = MountView{MountUsage: f, Pressure: PressureOf(f.Percent())}, true
	}
	return v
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
