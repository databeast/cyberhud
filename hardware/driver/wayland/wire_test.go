package wayland

import (
	"bytes"
	"strings"
	"testing"
)

func TestMessageEncoding(t *testing.T) {
	b, err := newMessage(5, 3).uint(7).int(-1).string("abc").object(9).bytes()
	if err != nil {
		t.Fatal(err)
	}
	want := []byte{
		5, 0, 0, 0, // object 5
		3, 0, 28, 0, // opcode 3, size 28
		7, 0, 0, 0,
		0xff, 0xff, 0xff, 0xff,
		4, 0, 0, 0, 'a', 'b', 'c', 0, // "abc" + NUL, already word aligned
		9, 0, 0, 0,
	}
	if !bytes.Equal(b, want) {
		t.Errorf("got  % x\nwant % x", b, want)
	}
}

func TestStringPadding(t *testing.T) {
	b, _ := newMessage(1, 0).string("wl_shm").bytes()
	// 8 header + 4 length + "wl_shm\0" (7) padded to 8
	if len(b) != 20 || byteOrder.Uint32(b[8:]) != 7 || b[18] != 0 || b[19] != 0 {
		t.Errorf("got % x", b)
	}
}

func TestMessageTooLarge(t *testing.T) {
	if _, err := newMessage(1, 0).string(strings.Repeat("x", maxMessageSize)).bytes(); err == nil {
		t.Error("want an error for a message over the size limit")
	}
}

func TestEventDecoding(t *testing.T) {
	raw, _ := newMessage(3, 0).uint(42).string("xdg_wm_base").uint(2).bytes()
	sender, op, size, err := parseHeader(raw)
	if err != nil || sender != 3 || op != 0 || size != len(raw) {
		t.Fatalf("header = %d %d %d %v", sender, op, size, err)
	}
	ev := &event{sender: sender, op: op, body: raw[headerSize:]}
	if ev.uint() != 42 || ev.string() != "xdg_wm_base" || ev.uint() != 2 || ev.err != nil {
		t.Errorf("decode failed: %v", ev.err)
	}
	if ev.uint(); ev.err == nil {
		t.Error("reading past the end: want an error")
	}
}

func TestEventArrayAndNullString(t *testing.T) {
	m := newMessage(1, 0).uint(0) // null string
	m.uint(3)
	m.body = append(m.body, 1, 2, 3)
	m.pad()
	raw, _ := m.bytes()
	ev := &event{body: raw[headerSize:]}
	if s := ev.string(); s != "" {
		t.Errorf("null string = %q", s)
	}
	if a := ev.array(); !bytes.Equal(a, []byte{1, 2, 3}) || ev.err != nil {
		t.Errorf("array = %v, %v", a, ev.err)
	}
}

func TestParseHeaderRejectsBadSize(t *testing.T) {
	for _, size := range []uint32{4, 10, maxMessageSize + 4} {
		raw := make([]byte, 8)
		byteOrder.PutUint32(raw[4:], size<<16)
		if _, _, _, err := parseHeader(raw); err == nil {
			t.Errorf("size %d: want an error", size)
		}
	}
	if _, _, size, err := parseHeader([]byte{1, 2, 3}); size != 0 || err != nil {
		t.Error("partial header: want size 0 and no error")
	}
}
