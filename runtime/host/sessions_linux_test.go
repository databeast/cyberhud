//go:build linux

package host

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/godbus/dbus/v5"
)

// utmpRecord is one glibc utmp record.
func utmpRecord(kind int16, line, user, host string, sec int32) []byte {
	rec := make([]byte, utmpRecordSize)
	binary.NativeEndian.PutUint16(rec[0:2], uint16(kind))
	copy(rec[8:40], line)
	copy(rec[44:76], user)
	copy(rec[76:332], host)
	binary.NativeEndian.PutUint32(rec[340:344], uint32(sec))
	return rec
}

func TestParseUtmpKeepsUserProcessesOnly(t *testing.T) {
	dev := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dev, "pts"), 0o755); err != nil {
		t.Fatal(err)
	}
	var data []byte
	// A boot record, a console login, an ssh login, a login on an X display,
	// and a dead process.
	data = append(data, utmpRecord(2, "~", "reboot", "6.1.0", 100)...)
	data = append(data, utmpRecord(7, "tty1", "root", "", 200)...)
	data = append(data, utmpRecord(7, "pts/0", "pi", "192.168.1.20", 300)...)
	data = append(data, utmpRecord(7, ":0", "pi", ":0", 400)...)
	data = append(data, utmpRecord(8, "pts/9", "gone", "", 500)...)

	got := parseUtmp(data, dev)
	if len(got) != 3 {
		t.Fatalf("sessions = %d, want 3: %+v", len(got), got)
	}
	if s := got[0]; s.User != "root" || s.Remote || s.From != "" || s.TTY != "tty1" || !s.Since.Equal(time.Unix(200, 0)) {
		t.Errorf("console session = %+v", s)
	}
	if s := got[1]; s.User != "pi" || !s.Remote || s.From != "192.168.1.20" || s.TTY != "pts/0" {
		t.Errorf("ssh session = %+v", s)
	}
	if s := got[2]; s.Remote || s.From != "" {
		t.Errorf("a session at an X display should be local, got %+v", s)
	}
}

func TestParseUtmpIgnoresATruncatedTail(t *testing.T) {
	data := utmpRecord(7, "tty1", "root", "", 1)
	data = append(data, 1, 2, 3)
	if got := parseUtmp(data, t.TempDir()); len(got) != 1 {
		t.Fatalf("sessions = %d, want 1", len(got))
	}
}

func TestSessionFromPropsFiltersAndReads(t *testing.T) {
	dev := t.TempDir()
	props := func(class, state string) map[string]dbus.Variant {
		return map[string]dbus.Variant{
			"Id":         dbus.MakeVariant("12"),
			"Name":       dbus.MakeVariant("pi"),
			"Class":      dbus.MakeVariant(class),
			"State":      dbus.MakeVariant(state),
			"TTY":        dbus.MakeVariant("pts/0"),
			"Remote":     dbus.MakeVariant(true),
			"RemoteHost": dbus.MakeVariant("10.0.0.2"),
			"Timestamp":  dbus.MakeVariant(uint64(1_700_000_000_000_000)),
		}
	}
	s, ok := sessionFromProps(props("user", "active"), dev)
	if !ok {
		t.Fatal("a user session should be listed")
	}
	if s.ID != "12" || s.User != "pi" || s.TTY != "pts/0" || !s.Remote || s.From != "10.0.0.2" || !s.Since.Equal(time.UnixMicro(1_700_000_000_000_000)) {
		t.Errorf("session = %+v", s)
	}
	if _, ok := sessionFromProps(props("greeter", "active"), dev); ok {
		t.Error("a login greeter is not a person's session")
	}
	if _, ok := sessionFromProps(props("user", "closing"), dev); ok {
		t.Error("a closing session should not be listed")
	}
}

func TestTTYLastInputRejectsEscapes(t *testing.T) {
	dev := t.TempDir()
	for _, tty := range []TTYName{"", "../etc/passwd", "/etc/passwd"} {
		if got := ttyLastInput(dev, tty); !got.IsZero() {
			t.Errorf("ttyLastInput(%q) = %v, want zero", tty, got)
		}
	}
	name := filepath.Join(dev, "tty1")
	if err := os.WriteFile(name, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	at := time.Date(2024, 1, 15, 12, 0, 0, 0, time.UTC)
	if err := os.Chtimes(name, at, at); err != nil {
		t.Fatal(err)
	}
	if got := ttyLastInput(dev, "tty1"); !got.Equal(at) {
		t.Errorf("ttyLastInput = %v, want %v", got, at)
	}
}
