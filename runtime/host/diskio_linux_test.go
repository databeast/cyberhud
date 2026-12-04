//go:build linux

package host

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/prometheus/procfs/blockdevice"
)

func TestReadDisksFSParsesDiskstats(t *testing.T) {
	proc := t.TempDir()
	sys := t.TempDir()
	// major minor name reads merged sectors_read ms writes merged sectors_written ...
	diskstats := "" +
		" 179       0 mmcblk0 100 0 2048 10 50 0 4096 20 0 30 30\n" +
		" 179       2 mmcblk0p2 90 0 1024 9 40 0 800 18 0 27 27\n"
	if err := os.WriteFile(filepath.Join(proc, "diskstats"), []byte(diskstats), 0o644); err != nil {
		t.Fatal(err)
	}
	f, err := blockdevice.NewFS(proc, sys)
	if err != nil {
		t.Fatal(err)
	}

	st := readDisksFS(f)
	if st.At.IsZero() {
		t.Fatal("reading has no timestamp")
	}
	got, ok := st.Devices[DeviceID{Major: 179, Minor: 2}]
	if !ok {
		t.Fatalf("partition 179:2 missing: %+v", st.Devices)
	}
	if got.ReadBytes != 1024*512 || got.WrittenBytes != 800*512 {
		t.Errorf("179:2 = %+v, want read %d written %d", got, 1024*512, 800*512)
	}
	if len(st.Devices) != 2 {
		t.Errorf("got %d devices, want 2", len(st.Devices))
	}
}

func TestMountsFromCarriesDeviceID(t *testing.T) {
	dir := t.TempDir()
	table := filepath.Join(t.TempDir(), "mounts")
	if err := os.WriteFile(table, []byte("devA "+dir+" ext4 rw 0 0\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	mounts, err := mountsFrom(table, false)
	if err != nil || len(mounts) != 1 {
		t.Fatalf("mountsFrom: %v, %+v", err, mounts)
	}
	if mounts[0].Dev == (DeviceID{}) {
		t.Error("mount has no device ID")
	}
}
