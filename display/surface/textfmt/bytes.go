// Package textfmt formats values as short strings sized for small panels.
package textfmt

import "fmt"

// ByteUnit selects how Bytes scales and labels a byte count.
type ByteUnit string

const (
	// ByteUnitAuto scales by 1024 with single-letter suffixes (K, M, G, T, P),
	// the compact default.
	ByteUnitAuto ByteUnit = "auto"
	// ByteUnitSI scales by 1000 with KB/MB/GB/TB/PB suffixes.
	ByteUnitSI ByteUnit = "si"
	// ByteUnitIEC scales by 1024 with KiB/MiB/GiB/TiB/PiB suffixes.
	ByteUnitIEC ByteUnit = "iec"
)

// ByteUnitNames lists every ByteUnit as its wire string, for option metadata
// and validators.
func ByteUnitNames() []string {
	return []string{string(ByteUnitAuto), string(ByteUnitSI), string(ByteUnitIEC)}
}

// Bytes renders a byte count as a short human-readable string in the given
// unit. An unrecognized unit is treated as ByteUnitAuto.
//
// Values show one decimal place below 10 and none above, keeping each value
// narrow for small panels ("931G", "12G", "1.5G").
func Bytes(n uint64, unit ByteUnit) string {
	var base float64
	var suffixes []string
	switch unit {
	case ByteUnitSI:
		base = 1000
		suffixes = []string{"B", "KB", "MB", "GB", "TB", "PB"}
	case ByteUnitIEC:
		base = 1024
		suffixes = []string{"B", "KiB", "MiB", "GiB", "TiB", "PiB"}
	default:
		base = 1024
		suffixes = []string{"B", "K", "M", "G", "T", "P"}
	}

	v := float64(n)
	i := 0
	for v >= base && i < len(suffixes)-1 {
		v /= base
		i++
	}
	if i == 0 {
		return fmt.Sprintf("%d%s", n, suffixes[0])
	}
	if v < 10 {
		return fmt.Sprintf("%.1f%s", v, suffixes[i])
	}
	return fmt.Sprintf("%.0f%s", v, suffixes[i])
}
