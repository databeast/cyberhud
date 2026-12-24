package host

import (
	"encoding/binary"
	"errors"
	"net/netip"
	"strconv"
	"strings"
)

// ErrNoSockets means the host has no socket table to read.
var ErrNoSockets = errors.New("host: no socket table")

// Proto is the transport protocol a socket is bound for.
type Proto string

// The protocols Listeners reports.
const (
	ProtoTCP Proto = "tcp"
	ProtoUDP Proto = "udp"
)

// Valid reports whether p is one of the protocols Listeners reports.
func (p Proto) Valid() bool { return p == ProtoTCP || p == ProtoUDP }

// Port is a TCP or UDP port number.
type Port uint16

// ProcessName is a process's short name, as the kernel keeps it (its comm).
type ProcessName string

// Listener is one socket bound to a local address and waiting for traffic: a
// TCP socket in the listen state, or a UDP socket that is not connected.
type Listener struct {
	Proto Proto
	// Addr is the address the socket is bound to; the unspecified address
	// (0.0.0.0 or ::) means every interface.
	Addr netip.Addr
	Port Port
	// User is the account that owns the socket. It is set when the account
	// can be looked up, and is empty otherwise.
	User UserName
	// Process is the process holding the socket. It is empty when the reader
	// may not look at that process: reading another account's file
	// descriptors takes CAP_SYS_PTRACE.
	Process ProcessName

	uid   uint32
	inode uint64
}

// Network reports whether the socket can be reached from a network interface,
// which is to say it is not bound to a loopback address alone.
func (l Listener) Network() bool { return !l.Addr.IsLoopback() }

// Socket-table states in the hex column of /proc/net/{tcp,udp}{,6}.
const (
	stateTCPListen = "0A"
	stateUDPBound  = "07"
)

// parseSocketTable reads the listening sockets out of the text of one
// /proc/net/{tcp,udp}{,6} table. The addresses are written as the kernel keeps
// them: each 32-bit word in the host's byte order.
func parseSocketTable(text string, proto Proto, v6 bool) []Listener {
	var out []Listener
	lines := strings.Split(text, "\n")
	for _, line := range lines[min(1, len(lines)):] {
		f := strings.Fields(line)
		if len(f) < 10 {
			continue
		}
		local, lport, ok := splitSocketAddr(f[1], v6)
		if !ok {
			continue
		}
		_, rport, ok := splitSocketAddr(f[2], v6)
		if !ok {
			continue
		}
		switch proto {
		case ProtoTCP:
			if f[3] != stateTCPListen {
				continue
			}
		case ProtoUDP:
			if f[3] != stateUDPBound || rport != 0 {
				continue
			}
		}
		uid, err := strconv.ParseUint(f[7], 10, 32)
		if err != nil {
			continue
		}
		inode, err := strconv.ParseUint(f[9], 10, 64)
		if err != nil {
			continue
		}
		out = append(out, Listener{
			Proto: proto, Addr: local, Port: Port(lport), uid: uint32(uid), inode: inode,
		})
	}
	return out
}

// splitSocketAddr reads "ADDR:PORT" as the socket tables write it.
func splitSocketAddr(s string, v6 bool) (netip.Addr, uint16, bool) {
	host, port, ok := strings.Cut(s, ":")
	if !ok {
		return netip.Addr{}, 0, false
	}
	p, err := strconv.ParseUint(port, 16, 16)
	if err != nil {
		return netip.Addr{}, 0, false
	}
	addr, ok := decodeSocketIP(host, v6)
	return addr, uint16(p), ok
}

// decodeSocketIP reads an address written as one 8-digit hex word for IPv4, or
// four for IPv6. An IPv4-mapped IPv6 address comes back as the IPv4 address.
func decodeSocketIP(s string, v6 bool) (netip.Addr, bool) {
	words := 1
	if v6 {
		words = 4
	}
	if len(s) != words*8 {
		return netip.Addr{}, false
	}
	var raw [16]byte
	for i := range words {
		w, err := strconv.ParseUint(s[i*8:i*8+8], 16, 32)
		if err != nil {
			return netip.Addr{}, false
		}
		binary.NativeEndian.PutUint32(raw[i*4:], uint32(w))
	}
	if !v6 {
		return netip.AddrFrom4([4]byte(raw[:4])), true
	}
	return netip.AddrFrom16(raw).Unmap(), true
}
