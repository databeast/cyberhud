//go:build !linux

package host

// ReadDiskInfo reports no disk hardware off Linux.
func ReadDiskInfo(DeviceID) (DiskInfo, bool) { return DiskInfo{}, false }
