//go:build linux

package wayland

import (
	"bytes"
	"image"
	"image/color"
	"net"
	"os"
	"sync"
	"testing"
	"time"

	"golang.org/x/sys/unix"

	"github.com/databeast/cyberhud/hardware/driver"
)

// fakeCompositor is the server end of the small part of Wayland the client
// uses. It answers like cage would: it advertises the globals, configures
// the window on its first commit, pings, and releases each committed buffer.
type fakeCompositor struct {
	t       *testing.T
	conn    *net.UnixConn
	formats []shmFormat
	width   int32
	height  int32

	mu         sync.Mutex
	iface      map[objectID]string
	pool       []byte
	buffers    map[objectID]fakeBuffer
	attached   objectID
	configured bool
	acked      []uint32
	pongs      []uint32
	frames     [][]byte
	frameSeen  chan struct{}
}

type fakeBuffer struct{ offset, w, h, stride int32 }

func newFakePair(t *testing.T, formats []shmFormat, w, h int32) (*fakeCompositor, *client) {
	t.Helper()
	fds, err := unix.Socketpair(unix.AF_UNIX, unix.SOCK_STREAM|unix.SOCK_CLOEXEC, 0)
	if err != nil {
		t.Fatal(err)
	}
	toConn := func(fd int) *net.UnixConn {
		f := os.NewFile(uintptr(fd), "socketpair")
		defer f.Close()
		c, err := net.FileConn(f)
		if err != nil {
			t.Fatal(err)
		}
		return c.(*net.UnixConn)
	}
	fc := &fakeCompositor{
		t: t, conn: toConn(fds[0]), formats: formats, width: w, height: h,
		iface:     map[objectID]string{displayID: "wl_display"},
		buffers:   map[objectID]fakeBuffer{},
		frameSeen: make(chan struct{}, 16),
	}
	go fc.serve()
	c := newClient(toConn(fds[1]))
	t.Cleanup(func() {
		c.close(nil)
		_ = fc.conn.Close()
	})
	return fc, c
}

func (fc *fakeCompositor) send(m *message) {
	b, err := m.bytes()
	if err != nil {
		fc.t.Error(err)
		return
	}
	_, _ = fc.conn.Write(b)
}

func (fc *fakeCompositor) serve() {
	buf := make([]byte, 0, 8192)
	chunk := make([]byte, 4096)
	oob := make([]byte, unix.CmsgSpace(4*4))
	var fds []int
	for {
		n, oobn, _, _, err := fc.conn.ReadMsgUnix(chunk, oob)
		if err != nil || n == 0 {
			return
		}
		if oobn > 0 {
			msgs, _ := unix.ParseSocketControlMessage(oob[:oobn])
			for _, m := range msgs {
				got, _ := unix.ParseUnixRights(&m)
				fds = append(fds, got...)
			}
		}
		buf = append(buf, chunk[:n]...)
		for {
			sender, op, size, err := parseHeader(buf)
			if err != nil {
				fc.t.Error(err)
				return
			}
			if size == 0 || len(buf) < size {
				break
			}
			ev := &event{sender: sender, op: op, body: append([]byte(nil), buf[headerSize:size]...)}
			buf = buf[size:]
			fds = fc.handle(ev, fds)
		}
		buf = append(buf[:0], buf...)
	}
}

// handle processes one request. fds is the queue of received descriptors.
func (fc *fakeCompositor) handle(r *event, fds []int) []int {
	fc.mu.Lock()
	defer fc.mu.Unlock()
	switch fc.iface[r.sender] {
	case "wl_display":
		switch r.op {
		case displaySync:
			cb := r.object()
			fc.send(newMessage(cb, callbackEventDone).uint(0))
			fc.send(newMessage(displayID, displayEventDeleteID).uint(uint32(cb)))
		case displayGetRegistry:
			reg := r.object()
			fc.iface[reg] = "wl_registry"
			fc.send(newMessage(reg, registryEventGlobal).uint(1).string("wl_compositor").uint(5))
			fc.send(newMessage(reg, registryEventGlobal).uint(2).string("wl_shm").uint(1))
			fc.send(newMessage(reg, registryEventGlobal).uint(3).string("xdg_wm_base").uint(6))
		}
	case "wl_registry":
		r.uint() // name
		name := r.string()
		r.uint() // version
		id := r.object()
		fc.iface[id] = name
		if name == "wl_shm" {
			for _, f := range fc.formats {
				fc.send(newMessage(id, shmEventFormat).uint(uint32(f)))
			}
		}
	case "wl_compositor":
		fc.iface[r.object()] = "wl_surface"
	case "xdg_wm_base":
		switch r.op {
		case wmBaseGetXDGSurface:
			fc.iface[r.object()] = "xdg_surface"
		case wmBasePong:
			fc.pongs = append(fc.pongs, r.uint())
		}
	case "xdg_surface":
		switch r.op {
		case xdgSurfaceGetToplevel:
			fc.iface[r.object()] = "xdg_toplevel"
		case xdgSurfaceAckConfigure:
			fc.acked = append(fc.acked, r.uint())
		}
	case "wl_shm":
		pool := r.object()
		size := r.int()
		fc.iface[pool] = "wl_shm_pool"
		fd := fds[0]
		fds = fds[1:]
		mem, err := unix.Mmap(fd, 0, int(size), unix.PROT_READ, unix.MAP_SHARED)
		_ = unix.Close(fd)
		if err != nil {
			fc.t.Errorf("mmap pool: %v", err)
		}
		fc.pool = mem
	case "wl_shm_pool":
		id := r.object()
		fc.iface[id] = "wl_buffer"
		fc.buffers[id] = fakeBuffer{offset: r.int(), w: r.int(), h: r.int(), stride: r.int()}
	case "wl_surface":
		switch r.op {
		case surfaceAttach:
			fc.attached = r.object()
		case surfaceCommit:
			if fc.attached == 0 {
				if !fc.configured {
					fc.configured = true
					for id, name := range fc.iface {
						switch name {
						case "xdg_toplevel":
							fc.send(newMessage(id, toplevelEventConfigure).int(fc.width).int(fc.height).uint(0))
						case "xdg_wm_base":
							fc.send(newMessage(id, wmBaseEventPing).uint(99))
						}
					}
					for id, name := range fc.iface {
						if name == "xdg_surface" {
							fc.send(newMessage(id, xdgSurfaceEventConfigure).uint(7))
						}
					}
				}
				return fds
			}
			b := fc.buffers[fc.attached]
			frame := append([]byte(nil), fc.pool[b.offset:b.offset+b.stride*b.h]...)
			fc.frames = append(fc.frames, frame)
			fc.send(newMessage(fc.attached, bufferEventRelease))
			fc.attached = 0
			fc.frameSeen <- struct{}{}
		}
	}
	return fds
}

func (fc *fakeCompositor) waitFrames(t *testing.T, n int) [][]byte {
	t.Helper()
	for {
		fc.mu.Lock()
		got := len(fc.frames)
		fc.mu.Unlock()
		if got >= n {
			break
		}
		select {
		case <-fc.frameSeen:
		case <-time.After(2 * time.Second):
			t.Fatalf("saw %d frames, want %d", got, n)
		}
	}
	fc.mu.Lock()
	defer fc.mu.Unlock()
	return fc.frames
}

func TestOutputOpensFullScreenWindowAndShowsFrames(t *testing.T) {
	fc, c := newFakePair(t, []shmFormat{0, formatXRGB8888, formatXBGR8888}, 4, 2)
	o, err := newOutputOn(c, driver.DriverConfig{Width: 480, Height: 800})
	if err != nil {
		t.Fatalf("newOutputOn: %v", err)
	}
	if o.Bounds() != image.Rect(0, 0, 4, 2) {
		t.Errorf("bounds = %v, want the configured 4x2", o.Bounds())
	}
	if o.format != formatXBGR8888 || o.damageOp != surfaceDamageBuffer {
		t.Errorf("format %s, damage op %d", o.format, o.damageOp)
	}

	img := image.NewRGBA(image.Rect(0, 0, 4, 2))
	img.Set(3, 1, color.RGBA{R: 10, G: 20, B: 30, A: 255})
	for i := 0; i < 5; i++ { // more frames than buffers: needs releases
		if err := o.DrawImage(img); err != nil {
			t.Fatalf("DrawImage %d: %v", i, err)
		}
	}
	frames := fc.waitFrames(t, 6) // the black first frame plus five
	if black := frames[0]; !bytes.Equal(black[:4], []byte{0, 0, 0, 0xff}) {
		t.Errorf("first frame starts %v, want opaque black", black[:4])
	}
	last := frames[5]
	if px := last[1*16+3*4:][:4]; !bytes.Equal(px, []byte{10, 20, 30, 0xff}) {
		t.Errorf("pixel (3,1) = %v", px)
	}

	fc.mu.Lock()
	acked, pongs := fc.acked, fc.pongs
	fc.mu.Unlock()
	if len(acked) == 0 || acked[0] != 7 {
		t.Errorf("acked configures %v, want serial 7", acked)
	}
	if len(pongs) != 1 || pongs[0] != 99 {
		t.Errorf("pongs %v, want 99", pongs)
	}
	if err := o.Close(); err != nil {
		t.Error(err)
	}
}

func TestOutputUsesMandatoryFormatAndPanelSize(t *testing.T) {
	// No XBGR8888 on offer, and a configure that leaves the size to the client.
	fc, c := newFakePair(t, []shmFormat{0, formatXRGB8888}, 0, 0)
	o, err := newOutputOn(c, driver.DriverConfig{Width: 3, Height: 1})
	if err != nil {
		t.Fatalf("newOutputOn: %v", err)
	}
	defer o.Close()
	if o.format != formatXRGB8888 || o.Bounds() != image.Rect(0, 0, 3, 1) {
		t.Errorf("format %s bounds %v", o.format, o.Bounds())
	}
	img := image.NewRGBA(image.Rect(0, 0, 3, 1))
	img.Set(0, 0, color.RGBA{R: 1, G: 2, B: 3, A: 255})
	if err := o.DrawImage(img); err != nil {
		t.Fatal(err)
	}
	frames := fc.waitFrames(t, 2)
	if px := frames[1][:4]; !bytes.Equal(px, []byte{3, 2, 1, 0xff}) {
		t.Errorf("pixel (0,0) = %v, want BGRX", px)
	}
}

func TestOutputReportsCompositorError(t *testing.T) {
	fc, c := newFakePair(t, []shmFormat{formatXRGB8888}, 2, 2)
	o, err := newOutputOn(c, driver.DriverConfig{})
	if err != nil {
		t.Fatal(err)
	}
	defer o.Close()
	fc.mu.Lock()
	fc.send(newMessage(displayID, displayEventError).object(5).uint(2).string("bad buffer"))
	fc.mu.Unlock()
	deadline := time.Now().Add(2 * time.Second)
	for c.err() == nil && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if err := o.DrawImage(image.NewRGBA(image.Rect(0, 0, 2, 2))); err == nil {
		t.Error("DrawImage after a protocol error: want an error")
	}
}

func TestBindMissingGlobal(t *testing.T) {
	_, c := newFakePair(t, nil, 2, 2)
	reg, err := c.loadGlobals()
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := c.bind(reg, "zwlr_output_manager_v1", 1, nil); err == nil {
		t.Error("binding a global the compositor does not offer: want an error")
	}
}
