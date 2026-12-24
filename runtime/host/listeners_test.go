package host

import (
	"encoding/binary"
	"net/netip"
	"testing"
)

// littleEndianOnly skips a test whose fixture is a little-endian host's socket
// table, which is what the Pi and every machine the tests run on is.
func littleEndianOnly(t *testing.T) {
	t.Helper()
	if binary.NativeEndian.Uint16([]byte{1, 0}) != 1 {
		t.Skip("fixture is a little-endian socket table")
	}
}

const tcpTable = `  sl  local_address rem_address   st tx_queue rx_queue tr tm->when retrnsmt   uid  timeout inode
   0: 00000000:0016 00000000:0000 0A 00000000:00000000 00:00000000 00000000     0        0 12345 1 0000000000000000 100 0 0 10 0
   1: 0100007F:1F90 00000000:0000 0A 00000000:00000000 00:00000000 00000000  1000        0 22222 1 0000000000000000 100 0 0 10 0
   2: 0F01A8C0:D2A4 0A01A8C0:01BB 01 00000000:00000000 00:00000000 00000000  1000        0 33333 1 0000000000000000 100 0 0 10 0
`

func TestParseSocketTableKeepsOnlyListeningTCP(t *testing.T) {
	littleEndianOnly(t)
	got := parseSocketTable(tcpTable, ProtoTCP, false)
	if len(got) != 2 {
		t.Fatalf("got %d listeners, want 2 (the established socket is not one): %+v", len(got), got)
	}
	if got[0].Port != 22 || got[0].Addr != netip.IPv4Unspecified() || got[0].uid != 0 || got[0].inode != 12345 {
		t.Errorf("first listener = %+v, want port 22 on 0.0.0.0, uid 0, inode 12345", got[0])
	}
	if got[1].Port != 8080 || !got[1].Addr.IsLoopback() || got[1].uid != 1000 {
		t.Errorf("second listener = %+v, want port 8080 on loopback, uid 1000", got[1])
	}
	if !got[0].Network() || got[1].Network() {
		t.Errorf("Network() = %v, %v; want true for the wildcard bind and false for loopback", got[0].Network(), got[1].Network())
	}
}

func TestParseSocketTableUDPNeedsAnUnconnectedSocket(t *testing.T) {
	littleEndianOnly(t)
	const udp = `  sl  local_address rem_address   st tx_queue rx_queue tr tm->when retrnsmt   uid  timeout inode ref pointer drops
   0: 00000000:0035 00000000:0000 07 00000000:00000000 00:00000000 00000000   101        0 40001 2 0000000000000000 0
   1: 0F01A8C0:0044 0101A8C0:0043 01 00000000:00000000 00:00000000 00000000     0        0 40002 2 0000000000000000 0
`
	got := parseSocketTable(udp, ProtoUDP, false)
	if len(got) != 1 || got[0].Port != 53 || got[0].Proto != ProtoUDP {
		t.Fatalf("got %+v, want only the bound socket on 53", got)
	}
}

func TestParseSocketTableIPv6(t *testing.T) {
	littleEndianOnly(t)
	const tcp6 = `  sl  local_address                         remote_address                        st tx_queue rx_queue tr tm->when retrnsmt   uid  timeout inode
   0: 00000000000000000000000000000000:0016 00000000000000000000000000000000:0000 0A 00000000:00000000 00:00000000 00000000     0        0 50001 1 0000000000000000 100 0 0 10 0
   1: 00000000000000000000000001000000:1F90 00000000000000000000000000000000:0000 0A 00000000:00000000 00:00000000 00000000     0        0 50002 1 0000000000000000 100 0 0 10 0
   2: 0000000000000000FFFF00000501A8C0:0050 00000000000000000000000000000000:0000 0A 00000000:00000000 00:00000000 00000000     0        0 50003 1 0000000000000000 100 0 0 10 0
`
	got := parseSocketTable(tcp6, ProtoTCP, true)
	if len(got) != 3 {
		t.Fatalf("got %d listeners, want 3: %+v", len(got), got)
	}
	if got[0].Addr != netip.IPv6Unspecified() || !got[0].Network() {
		t.Errorf("first = %v, want :: reachable from the network", got[0].Addr)
	}
	if got[1].Addr != netip.IPv6Loopback() || got[1].Network() {
		t.Errorf("second = %v, want ::1, which is not reachable from the network", got[1].Addr)
	}
	if want := netip.MustParseAddr("192.168.1.5"); got[2].Addr != want {
		t.Errorf("third = %v, want the IPv4-mapped address read as %v", got[2].Addr, want)
	}
}

func TestParseSocketTableSkipsMalformedLines(t *testing.T) {
	const bad = `header
   0: ZZZZZZZZ:0016 00000000:0000 0A 00000000:00000000 00:00000000 00000000     0        0 1 1
   1: short
   2: 00000000:0016 00000000:0000 0A 00000000:00000000 00:00000000 00000000     x        0 1 1
`
	if got := parseSocketTable(bad, ProtoTCP, false); len(got) != 0 {
		t.Fatalf("got %+v, want no listeners", got)
	}
}

func TestProtoValid(t *testing.T) {
	for p, want := range map[Proto]bool{ProtoTCP: true, ProtoUDP: true, "sctp": false, "": false} {
		if got := p.Valid(); got != want {
			t.Errorf("Proto(%q).Valid() = %v, want %v", p, got, want)
		}
	}
}
