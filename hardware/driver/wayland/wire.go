package wayland

import (
	"encoding/binary"
	"errors"
	"fmt"
)

// This file is the Wayland wire format: how one request or event is laid out
// on the socket. It has no I/O and no protocol knowledge beyond the encoding.
//
// A message is an 8-byte header followed by its arguments, all in host byte
// order (little-endian on every platform cyberhud runs on):
//
//	word 0: object ID the message is sent to (request) or from (event)
//	word 1: message size in bytes, header included, in the high 16 bits;
//	        opcode in the low 16 bits
//
// Arguments are 32-bit words. A string is its length including the trailing
// NUL, then the bytes and the NUL, padded to a word boundary; length 0 means a
// null string. An array is its length, then the bytes, padded. A file
// descriptor occupies no bytes: it travels beside the message as SCM_RIGHTS.

// objectID identifies a protocol object on one connection. 0 is "null".
type objectID uint32

// opcode is a request or event number within an interface.
type opcode uint16

const (
	headerSize = 8
	// maxMessageSize is the largest message libwayland accepts.
	maxMessageSize = 4096
)

var byteOrder = binary.LittleEndian

// message is one encoded request under construction.
type message struct {
	target objectID
	op     opcode
	body   []byte
	fds    []int
}

func newMessage(target objectID, op opcode) *message {
	return &message{target: target, op: op}
}

func (m *message) uint(v uint32) *message {
	m.body = byteOrder.AppendUint32(m.body, v)
	return m
}

func (m *message) int(v int32) *message { return m.uint(uint32(v)) }

func (m *message) object(id objectID) *message { return m.uint(uint32(id)) }

func (m *message) string(s string) *message {
	m.uint(uint32(len(s) + 1))
	m.body = append(m.body, s...)
	m.body = append(m.body, 0)
	return m.pad()
}

func (m *message) fd(fd int) *message {
	m.fds = append(m.fds, fd)
	return m
}

func (m *message) pad() *message {
	for len(m.body)%4 != 0 {
		m.body = append(m.body, 0)
	}
	return m
}

// bytes returns the complete message with its header.
func (m *message) bytes() ([]byte, error) {
	size := headerSize + len(m.body)
	if size > maxMessageSize {
		return nil, fmt.Errorf("wayland: message of %d bytes exceeds the %d byte limit", size, maxMessageSize)
	}
	out := make([]byte, 0, size)
	out = byteOrder.AppendUint32(out, uint32(m.target))
	out = byteOrder.AppendUint32(out, uint32(size)<<16|uint32(m.op))
	return append(out, m.body...), nil
}

// event is one decoded incoming message. Its arguments are read in order
// with the accessor methods, which record the first error.
type event struct {
	sender objectID
	op     opcode
	body   []byte
	off    int
	err    error
}

var errShortEvent = errors.New("wayland: event is shorter than its arguments")

// parseHeader reads the header at the start of buf. It returns the total
// message size, or 0 if buf does not hold a whole header yet.
func parseHeader(buf []byte) (sender objectID, op opcode, size int, err error) {
	if len(buf) < headerSize {
		return 0, 0, 0, nil
	}
	sender = objectID(byteOrder.Uint32(buf[0:4]))
	word := byteOrder.Uint32(buf[4:8])
	size = int(word >> 16)
	op = opcode(word & 0xffff)
	if size < headerSize || size%4 != 0 || size > maxMessageSize {
		return 0, 0, 0, fmt.Errorf("wayland: invalid message size %d from object %d", size, sender)
	}
	return sender, op, size, nil
}

func (e *event) word() uint32 {
	if e.err != nil {
		return 0
	}
	if e.off+4 > len(e.body) {
		e.err = errShortEvent
		return 0
	}
	v := byteOrder.Uint32(e.body[e.off:])
	e.off += 4
	return v
}

func (e *event) uint() uint32 { return e.word() }

func (e *event) int() int32 { return int32(e.word()) }

func (e *event) object() objectID { return objectID(e.word()) }

func (e *event) string() string {
	n := int(e.word())
	if e.err != nil || n == 0 {
		return ""
	}
	padded := (n + 3) &^ 3
	if e.off+padded > len(e.body) {
		e.err = errShortEvent
		return ""
	}
	s := string(e.body[e.off : e.off+n-1]) // drop the NUL
	e.off += padded
	return s
}

func (e *event) array() []byte {
	n := int(e.word())
	if e.err != nil {
		return nil
	}
	padded := (n + 3) &^ 3
	if e.off+padded > len(e.body) {
		e.err = errShortEvent
		return nil
	}
	a := e.body[e.off : e.off+n]
	e.off += padded
	return a
}
