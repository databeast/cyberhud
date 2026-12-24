package source

import (
	"github.com/databeast/cyberhud/runtime/host"
)

// hostSampler is the production Sampler: it reads the host's mounted
// filesystems and block-device counters through runtime/host.
type hostSampler struct {
	// readMounts returns the host's filesystems; host.Mounts in production.
	readMounts func(showAll bool) ([]host.Mount, error)
	// readDisks returns the block-device counters; host.ReadDisks in production.
	readDisks func() host.DiskState
	// readDiskInfo describes the disk behind a block device;
	// host.ReadDiskInfo in production.
	readDiskInfo func(host.DeviceID) (host.DiskInfo, bool)
}

func newSampler() Sampler {
	return hostSampler{readMounts: host.Mounts, readDisks: host.ReadDisks, readDiskInfo: host.ReadDiskInfo}
}

func (s hostSampler) Sample(showAll bool) (StorageSnapshot, error) {
	read, err := s.readMounts(showAll)
	if err != nil {
		return StorageSnapshot{Timestamp: host.Now()}, err
	}
	mounts := make([]MountUsage, len(read))
	for i, m := range read {
		var disk host.DiskInfo
		if s.readDiskInfo != nil {
			disk, _ = s.readDiskInfo(m.Dev)
		}
		mounts[i] = MountUsage{
			Mountpoint: m.Mountpoint,
			Device:     m.Device,
			Fstype:     m.Fstype,
			TotalBytes: m.TotalBytes,
			UsedBytes:  m.UsedBytes,
			FreeBytes:  m.FreeBytes,
			Label:      m.Label,
			Dev:        m.Dev,
			Disk:       disk,
		}
	}
	sortMounts(mounts)
	return StorageSnapshot{Mounts: mounts, Timestamp: host.Now()}, nil
}

func (s hostSampler) ReadDisks() host.DiskState { return s.readDisks() }
