package host

// Mount is the usage of one mounted filesystem at the moment it was read.
type Mount struct {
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
	// Dev is the block device holding the filesystem, the key to its
	// DiskState counters. Zero when it could not be read.
	Dev DeviceID
	// Label is the filesystem's volume label (e.g. "rootfs"), empty when the
	// filesystem has none.
	Label string
}
