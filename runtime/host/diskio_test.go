package host

import (
	"testing"
	"time"
)

func TestDiskRates(t *testing.T) {
	t0 := time.Unix(1000, 0)
	sda := DeviceID{Major: 8, Minor: 1}
	mmc := DeviceID{Major: 179, Minor: 2}
	usb := DeviceID{Major: 8, Minor: 17}

	prev := DiskState{At: t0, Devices: map[DeviceID]DiskCounters{
		sda: {ReadBytes: 1000, WrittenBytes: 5000},
		mmc: {ReadBytes: 9000, WrittenBytes: 9000},
	}}
	curr := DiskState{At: t0.Add(2 * time.Second), Devices: map[DeviceID]DiskCounters{
		sda: {ReadBytes: 3000, WrittenBytes: 5000}, // 1000 B/s read, idle write
		mmc: {ReadBytes: 100, WrittenBytes: 9400},  // read counter reset, 200 B/s write
		usb: {ReadBytes: 7, WrittenBytes: 7},       // appeared mid-interval
	}}

	got := DiskRates(prev, curr)
	if len(got) != 2 {
		t.Fatalf("got %d devices, want 2 (new device has no interval): %+v", len(got), got)
	}
	if r := got[sda]; r.Read != 1000 || r.Write != 0 {
		t.Errorf("sda = %+v, want read 1000 write 0", r)
	}
	if r := got[mmc]; r.Read != 0 || r.Write != 200 {
		t.Errorf("mmc = %+v, want read 0 (counter went backwards) write 200", r)
	}
}

func TestDiskRatesNoInterval(t *testing.T) {
	t0 := time.Unix(1000, 0)
	dev := map[DeviceID]DiskCounters{{Major: 8}: {ReadBytes: 1}}
	if got := DiskRates(DiskState{}, DiskState{At: t0, Devices: dev}); got != nil {
		t.Errorf("first reading: got %+v, want nil", got)
	}
	same := DiskState{At: t0, Devices: dev}
	if got := DiskRates(same, same); got != nil {
		t.Errorf("no elapsed time: got %+v, want nil", got)
	}
}
