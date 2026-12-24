package audio

import (
	"bytes"
	"encoding/binary"
	"errors"
	"sort"
)

// Frame layout of the PulseAudio native protocol: a 20 byte big-endian
// descriptor (payload length, channel, 64-bit offset, flags) followed by the
// payload. Channel controlChannel carries tagstruct commands and replies; any
// other channel is the index of a stream and carries raw sample data.
const (
	frameHeaderLen = 20
	controlChannel = 0xFFFFFFFF
	maxFrameLen    = 4 << 20

	// undefinedIndex is the protocol's "unset" value for indexes, buffer
	// lengths and volumes.
	undefinedIndex = 0xFFFFFFFF

	// protocolVersion is the newest protocol version this client speaks.
	// minServerVersion is the oldest it accepts: from 22 on, every field of
	// the few messages used here is present, so no per-version gating exists.
	protocolVersion  = 35
	minServerVersion = 22
)

// Command opcodes, from the native protocol's command table.
const (
	opError              = 0
	opReply              = 2
	opCreateRecordStream = 5
	opDeleteRecordStream = 6
	opAuth               = 8
	opSetClientName      = 9
	opCreateUploadStream = 15
	opDeleteUploadStream = 16
	opFinishUploadStream = 17
	opPlaySample         = 18
	opRemoveSample       = 19
	opGetServerInfo      = 20
	opRecordStreamKilled = 65 // server to client
)

var errProtocol = errors.New("audio: protocol error")

// appendFrame appends one frame carrying payload on channel to dst.
func appendFrame(dst []byte, channel uint32, payload []byte) []byte {
	dst = binary.BigEndian.AppendUint32(dst, uint32(len(payload)))
	dst = binary.BigEndian.AppendUint32(dst, channel)
	dst = binary.BigEndian.AppendUint64(dst, 0) // offset
	dst = binary.BigEndian.AppendUint32(dst, 0) // flags: relative seek
	return append(dst, payload...)
}

// encoder builds one tagstruct payload.
type encoder struct{ b []byte }

// newCommand starts a command payload: opcode then request tag.
func newCommand(op, tag uint32) *encoder {
	e := &encoder{}
	e.u32(op)
	e.u32(tag)
	return e
}

func (e *encoder) u32(v uint32) {
	e.b = append(e.b, 'L')
	e.b = binary.BigEndian.AppendUint32(e.b, v)
}

// str writes a string, or the null string for "".
func (e *encoder) str(s string) {
	if s == "" {
		e.b = append(e.b, 'N')
		return
	}
	e.b = append(e.b, 't')
	e.b = append(e.b, s...)
	e.b = append(e.b, 0)
}

func (e *encoder) boolean(v bool) {
	if v {
		e.b = append(e.b, '1')
	} else {
		e.b = append(e.b, '0')
	}
}

func (e *encoder) sampleSpec(f Format, channels, rate int) {
	e.b = append(e.b, 'a', byte(f), byte(channels))
	e.b = binary.BigEndian.AppendUint32(e.b, uint32(rate))
}

func (e *encoder) channelMap(m []byte) {
	e.b = append(e.b, 'm', byte(len(m)))
	e.b = append(e.b, m...)
}

// emptyVolumes writes a channel volume list with no channels.
func (e *encoder) emptyVolumes() { e.b = append(e.b, 'v', 0) }

// emptyFormats writes a format list with no entries.
func (e *encoder) emptyFormats() { e.b = append(e.b, 'B', 0) }

func (e *encoder) arbitrary(x []byte) {
	e.b = append(e.b, 'x')
	e.b = binary.BigEndian.AppendUint32(e.b, uint32(len(x)))
	e.b = append(e.b, x...)
}

// propList writes a property list. Values are sent NUL-terminated, as the
// server expects for string properties.
func (e *encoder) propList(p map[string]string) {
	e.b = append(e.b, 'P')
	keys := make([]string, 0, len(p))
	for k := range p {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		v := p[k]
		e.b = append(e.b, 't')
		e.b = append(e.b, k...)
		e.b = append(e.b, 0)
		e.b = append(e.b, 'L')
		e.b = binary.BigEndian.AppendUint32(e.b, uint32(len(v)+1))
		e.b = append(e.b, 'x')
		e.b = binary.BigEndian.AppendUint32(e.b, uint32(len(v)+1))
		e.b = append(e.b, v...)
		e.b = append(e.b, 0)
	}
	e.b = append(e.b, 'N')
}

// decoder reads a tagstruct payload. After the first malformed read err is
// set and every later read returns a zero value.
type decoder struct {
	b   []byte
	err error
}

func (d *decoder) take(n int) []byte {
	if d.err != nil {
		return nil
	}
	if len(d.b) < n {
		d.err = errProtocol
		return nil
	}
	v := d.b[:n]
	d.b = d.b[n:]
	return v
}

func (d *decoder) expect(tag byte) bool {
	t := d.take(1)
	if t == nil {
		return false
	}
	if t[0] != tag {
		d.err = errProtocol
		return false
	}
	return true
}

func (d *decoder) u32() uint32 {
	if !d.expect('L') {
		return 0
	}
	v := d.take(4)
	if v == nil {
		return 0
	}
	return binary.BigEndian.Uint32(v)
}

// str reads a string or the null string.
func (d *decoder) str() string {
	t := d.take(1)
	if t == nil {
		return ""
	}
	switch t[0] {
	case 'N':
		return ""
	case 't':
		i := bytes.IndexByte(d.b, 0)
		if i < 0 {
			d.err = errProtocol
			return ""
		}
		s := string(d.b[:i])
		d.b = d.b[i+1:]
		return s
	}
	d.err = errProtocol
	return ""
}

// skipSampleSpec discards a sample spec: format, channels, rate.
func (d *decoder) skipSampleSpec() {
	if d.expect('a') {
		d.take(6)
	}
}
