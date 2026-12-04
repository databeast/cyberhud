//go:build linux

package host

import (
	"github.com/prometheus/procfs/blockdevice"
)

// diskstatsSectorBytes is the unit of the sector counts in /proc/diskstats.
// The kernel always reports them in 512-byte sectors, whatever the device's
// real sector size.
const diskstatsSectorBytes = 512

// ReadDisks returns every block device's cumulative transfer counters from
// /proc/diskstats. Any user can read it; no privilege is needed. Returns an
// empty DiskState when /proc is unreadable.
func ReadDisks() DiskState {
	f, err := blockdevice.NewDefaultFS()
	if err != nil {
		return DiskState{}
	}
	return readDisksFS(f)
}

// readDisksFS is ReadDisks against a given blockdevice filesystem, so tests
// can supply their own diskstats.
func readDisksFS(f blockdevice.FS) DiskState {
	stats, err := f.ProcDiskstats()
	if err != nil {
		return DiskState{}
	}
	devices := make(map[DeviceID]DiskCounters, len(stats))
	for _, s := range stats {
		devices[DeviceID{Major: s.MajorNumber, Minor: s.MinorNumber}] = DiskCounters{
			ReadBytes:    s.ReadSectors * diskstatsSectorBytes,
			WrittenBytes: s.WriteSectors * diskstatsSectorBytes,
		}
	}
	return DiskState{At: Now(), Devices: devices}
}
