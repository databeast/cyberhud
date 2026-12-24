package host

// DiskKind is the kind of hardware a block device sits on.
type DiskKind int

const (
	// DiskUnknown is a device whose hardware could not be told.
	DiskUnknown DiskKind = iota
	// DiskSD is an SD card.
	DiskSD
	// DiskEMMC is soldered-on eMMC flash.
	DiskEMMC
	// DiskNVMe is an NVMe drive.
	DiskNVMe
	// DiskUSB is a drive or stick on a USB bus.
	DiskUSB
	// DiskSSD is a SATA or SCSI solid-state drive.
	DiskSSD
	// DiskHDD is a rotating hard disk.
	DiskHDD
	// DiskVirtual is a device with no hardware of its own that could be
	// traced to one: zram, loop and RAM disks.
	DiskVirtual
)

// String is the kind's short name, as a style shows it.
func (k DiskKind) String() string {
	switch k {
	case DiskSD:
		return "SD"
	case DiskEMMC:
		return "eMMC"
	case DiskNVMe:
		return "NVMe"
	case DiskUSB:
		return "USB"
	case DiskSSD:
		return "SSD"
	case DiskHDD:
		return "HDD"
	case DiskVirtual:
		return "virtual"
	default:
		return "disk"
	}
}

// Celsius is a temperature in degrees Celsius.
type Celsius float64

// DiskInfo describes the whole disk behind a block device: for a partition,
// the disk it is on; for a stacked device (device-mapper, RAID), the first
// physical disk underneath it.
type DiskInfo struct {
	// Name is the kernel name of the whole disk (e.g. "mmcblk0", "nvme0n1").
	// Empty when the device could not be traced.
	Name string
	// Disk is the whole disk's major:minor, the key to its DiskState counters.
	Disk DeviceID
	// Kind is the hardware the disk sits on.
	Kind DiskKind
	// Model is the disk's model or product name, empty when it reports none.
	Model string
	// SizeBytes is the whole disk's capacity, zero when unknown.
	SizeBytes uint64
	// Temp is the disk's own temperature sensor reading; HasTemp is false when
	// the disk exposes none.
	Temp    Celsius
	HasTemp bool
}
