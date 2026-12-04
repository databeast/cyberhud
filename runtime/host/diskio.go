package host

import "time"

// DeviceID identifies a block device by its kernel major:minor number. A
// mounted filesystem's st_dev and its /proc/diskstats line carry the same
// pair, so it joins a mount to its I/O counters without any name lookup
// (which /dev/root, /dev/mapper and /dev/disk/by-* aliases would defeat).
type DeviceID struct {
	Major uint32
	Minor uint32
}

// BytesPerSecond is a data transfer rate.
type BytesPerSecond float64

// DiskCounters is one block device's cumulative transfer since boot.
type DiskCounters struct {
	ReadBytes    uint64
	WrittenBytes uint64
}

// DiskState is a reading of every block device's counters, taken at At. Rates
// are a delta between two readings, so the caller keeps the previous one; as
// with CPUState, host retains nothing.
type DiskState struct {
	At      time.Time
	Devices map[DeviceID]DiskCounters
}

// DiskRate is one block device's read and write throughput over an interval.
type DiskRate struct {
	Read  BytesPerSecond
	Write BytesPerSecond
}

// DiskRates returns each device's throughput between two readings. It returns
// nil when prev is empty (first reading) or no time elapsed. A device absent
// from prev has no interval and is omitted. A counter that went backwards
// (device detached and re-attached) reads as zero for that direction.
func DiskRates(prev, curr DiskState) map[DeviceID]DiskRate {
	if len(prev.Devices) == 0 {
		return nil
	}
	secs := curr.At.Sub(prev.At).Seconds()
	if secs <= 0 {
		return nil
	}
	rate := func(was, now uint64) BytesPerSecond {
		if now < was {
			return 0
		}
		return BytesPerSecond(float64(now-was) / secs)
	}
	out := make(map[DeviceID]DiskRate, len(curr.Devices))
	for id, c := range curr.Devices {
		p, ok := prev.Devices[id]
		if !ok {
			continue
		}
		out[id] = DiskRate{Read: rate(p.ReadBytes, c.ReadBytes), Write: rate(p.WrittenBytes, c.WrittenBytes)}
	}
	return out
}
