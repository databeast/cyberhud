//go:build linux

package wayland

import (
	"errors"
	"fmt"
	"image"
	"image/draw"
	"log"
	"sync"
	"time"

	"golang.org/x/sys/unix"

	"github.com/databeast/cyberhud/display/surface/textlayout"
	"github.com/databeast/cyberhud/hardware/driver"
)

// wl_compositor
const compositorCreateSurface opcode = 0

// wl_shm
const (
	shmCreatePool  opcode = 0
	shmEventFormat opcode = 0
)

// wl_shm_pool
const shmPoolCreateBuffer opcode = 0

// wl_buffer
const bufferEventRelease opcode = 0

// wl_surface
const (
	surfaceAttach       opcode = 1
	surfaceDamage       opcode = 2
	surfaceCommit       opcode = 6
	surfaceDamageBuffer opcode = 9 // since version 4
)

// xdg_wm_base
const (
	wmBaseGetXDGSurface opcode = 2
	wmBasePong          opcode = 3
	wmBaseEventPing     opcode = 0
)

// xdg_surface
const (
	xdgSurfaceGetToplevel    opcode = 1
	xdgSurfaceAckConfigure   opcode = 4
	xdgSurfaceEventConfigure opcode = 0
)

// xdg_toplevel
const (
	toplevelSetTitle      opcode = 2
	toplevelSetAppID      opcode = 3
	toplevelSetFullscreen opcode = 11

	toplevelEventConfigure opcode = 0
	toplevelEventClose     opcode = 1
)

const (
	// compositorVersion is the wl_compositor version wanted, for
	// wl_surface.damage_buffer. Older compositors fall back to damage.
	compositorVersion = 4
	// configureTimeout bounds the wait for the compositor to size the window.
	configureTimeout = 5 * time.Second
	// bufferTimeout bounds the wait for the compositor to hand a buffer back.
	bufferTimeout = 2 * time.Second
	// bufferCount is how many buffers the surface rotates through.
	bufferCount = 2
)

// output is a full-screen Wayland window that cyberhud draws frames into.
// It implements driver.DrawTarget and textlayout.TextHintProvider.
type output struct {
	c    *client
	cage *cageProcess // nil when cyberhud joined a compositor it did not start

	surface    objectID
	damageOp   opcode
	format     shmFormat
	width      int
	height     int
	stride     int
	mem        []byte
	buffers    []*shmBuffer
	bufferFree chan struct{}

	drawMu    sync.Mutex
	closeOnce sync.Once
}

// shmBuffer is one wl_buffer in the shared pool. busy is guarded by c.mu.
type shmBuffer struct {
	id     objectID
	offset int
	busy   bool
}

// newOutput connects to the compositor at socketPath and opens a full-screen
// window. cfg.Width and cfg.Height are used only if the compositor leaves the
// window size to the client.
func newOutput(socketPath string, cfg driver.DriverConfig) (*output, error) {
	c, err := connect(socketPath)
	if err != nil {
		return nil, err
	}
	return newOutputOn(c, cfg)
}

// newOutputOn opens the window over an established connection.
func newOutputOn(c *client, cfg driver.DriverConfig) (*output, error) {
	o := &output{c: c, bufferFree: make(chan struct{}, 1)}
	if err := o.setup(cfg); err != nil {
		c.close(err)
		o.unmap()
		return nil, err
	}
	return o, nil
}

func (o *output) setup(cfg driver.DriverConfig) error {
	c := o.c
	reg, err := c.loadGlobals()
	if err != nil {
		return err
	}

	compositor, version, err := c.bind(reg, "wl_compositor", compositorVersion, nil)
	if err != nil {
		return err
	}
	o.damageOp = surfaceDamage
	if version >= 4 {
		o.damageOp = surfaceDamageBuffer
	}

	var formats []shmFormat
	shm, _, err := c.bind(reg, "wl_shm", 1, func(_ objectID, ev *event) {
		if ev.op == shmEventFormat {
			formats = append(formats, shmFormat(ev.uint()))
		}
	})
	if err != nil {
		return err
	}

	wmBase, _, err := c.bind(reg, "xdg_wm_base", 1, func(self objectID, ev *event) {
		if ev.op == wmBaseEventPing {
			_ = c.send(newMessage(self, wmBasePong).uint(ev.uint()))
		}
	})
	if err != nil {
		return err
	}
	if err := c.roundtrip(); err != nil { // collect the wl_shm formats
		return err
	}
	c.mu.Lock()
	o.format = chooseFormat(formats)
	c.mu.Unlock()

	// The window: a surface with the xdg toplevel role, asked to go full screen.
	o.surface = c.newObject(nil)
	if err := c.send(newMessage(compositor, compositorCreateSurface).object(o.surface)); err != nil {
		return err
	}

	var pendingW, pendingH int32
	configured := make(chan struct{})
	var configuredOnce sync.Once
	xdgSurface := c.newObject(func(self objectID, ev *event) {
		if ev.op != xdgSurfaceEventConfigure {
			return
		}
		// Every configure must be acknowledged before the next commit.
		_ = c.send(newMessage(self, xdgSurfaceAckConfigure).uint(ev.uint()))
		configuredOnce.Do(func() { close(configured) })
	})
	if err := c.send(newMessage(wmBase, wmBaseGetXDGSurface).object(xdgSurface).object(o.surface)); err != nil {
		return err
	}
	toplevel := c.newObject(func(_ objectID, ev *event) {
		switch ev.op {
		case toplevelEventConfigure:
			pendingW, pendingH = ev.int(), ev.int()
		case toplevelEventClose:
			log.Printf("wayland: compositor asked the cyberhud window to close")
		}
	})
	if err := c.send(newMessage(xdgSurface, xdgSurfaceGetToplevel).object(toplevel)); err != nil {
		return err
	}
	for _, m := range []*message{
		newMessage(toplevel, toplevelSetTitle).string("cyberhud"),
		newMessage(toplevel, toplevelSetAppID).string("cyberhud"),
		newMessage(toplevel, toplevelSetFullscreen).object(0),
		// The first commit carries no buffer; it asks the compositor to
		// configure the window.
		newMessage(o.surface, surfaceCommit),
	} {
		if err := c.send(m); err != nil {
			return err
		}
	}

	select {
	case <-configured:
	case <-c.dead:
		return c.deadErr
	case <-time.After(configureTimeout):
		return errors.New("wayland: compositor did not configure the window")
	}

	c.mu.Lock()
	o.width, o.height = int(pendingW), int(pendingH)
	c.mu.Unlock()
	if o.width <= 0 || o.height <= 0 {
		o.width, o.height = cfg.Width, cfg.Height
	}
	if o.width <= 0 || o.height <= 0 {
		return errors.New("wayland: compositor left the window size open and the panel declares none")
	}

	if err := o.createBuffers(shm); err != nil {
		return err
	}
	log.Printf("wayland: window %dx%d, format %s, %d buffers", o.width, o.height, o.format, len(o.buffers))

	// Show a black frame straight away rather than nothing.
	return o.present(func([]byte) {})
}

// createBuffers maps one shared-memory pool and carves it into buffers.
func (o *output) createBuffers(shm objectID) error {
	o.stride = o.width * 4
	size := o.stride * o.height
	total := size * bufferCount

	fd, err := unix.MemfdCreate("cyberhud-wayland", unix.MFD_CLOEXEC)
	if err != nil {
		return fmt.Errorf("wayland: memfd_create: %w", err)
	}
	defer unix.Close(fd) // the compositor keeps its own copy once sent
	if err := unix.Ftruncate(fd, int64(total)); err != nil {
		return fmt.Errorf("wayland: size shared memory: %w", err)
	}
	o.mem, err = unix.Mmap(fd, 0, total, unix.PROT_READ|unix.PROT_WRITE, unix.MAP_SHARED)
	if err != nil {
		return fmt.Errorf("wayland: map shared memory: %w", err)
	}
	for i := 3; i < len(o.mem); i += 4 {
		o.mem[i] = 0xff // opaque black; only the unused byte is set
	}

	c := o.c
	pool := c.newObject(nil)
	if err := c.send(newMessage(shm, shmCreatePool).object(pool).fd(fd).int(int32(total))); err != nil {
		return err
	}
	for i := 0; i < bufferCount; i++ {
		b := &shmBuffer{offset: i * size}
		b.id = c.newObject(func(_ objectID, ev *event) {
			if ev.op != bufferEventRelease {
				return
			}
			b.busy = false
			select {
			case o.bufferFree <- struct{}{}:
			default:
			}
		})
		m := newMessage(pool, shmPoolCreateBuffer).object(b.id).
			int(int32(b.offset)).int(int32(o.width)).int(int32(o.height)).
			int(int32(o.stride)).uint(uint32(o.format))
		if err := c.send(m); err != nil {
			return err
		}
		o.buffers = append(o.buffers, b)
	}
	return nil
}

// present fills a free buffer with fill and shows it.
func (o *output) present(fill func(buf []byte)) error {
	b, err := o.freeBuffer()
	if err != nil {
		return err
	}
	fill(o.mem[b.offset : b.offset+o.stride*o.height])

	c := o.c
	for _, m := range []*message{
		newMessage(o.surface, surfaceAttach).object(b.id).int(0).int(0),
		newMessage(o.surface, o.damageOp).int(0).int(0).int(int32(o.width)).int(int32(o.height)),
		newMessage(o.surface, surfaceCommit),
	} {
		if err := c.send(m); err != nil {
			return err
		}
	}
	return nil
}

// freeBuffer returns a buffer the compositor is not reading, marked busy,
// waiting for one to be released if necessary.
func (o *output) freeBuffer() (*shmBuffer, error) {
	deadline := time.After(bufferTimeout)
	for {
		if err := o.c.err(); err != nil {
			return nil, err
		}
		if o.cage != nil {
			if err := o.cage.exitErr(); err != nil {
				return nil, err
			}
		}
		o.c.mu.Lock()
		for _, b := range o.buffers {
			if !b.busy {
				b.busy = true
				o.c.mu.Unlock()
				return b, nil
			}
		}
		o.c.mu.Unlock()
		select {
		case <-o.bufferFree:
		case <-o.c.dead:
		case <-deadline:
			return nil, errors.New("wayland: compositor has not released a buffer")
		}
	}
}

// Bounds implements driver.DrawTarget.
func (o *output) Bounds() image.Rectangle {
	return image.Rect(0, 0, o.width, o.height)
}

// DrawImage implements driver.DrawTarget.
func (o *output) DrawImage(src draw.Image) error {
	o.drawMu.Lock()
	defer o.drawMu.Unlock()
	return o.present(func(buf []byte) {
		copyFrame(buf, o.stride, o.width, o.height, o.format, src)
	})
}

// TextHints implements textlayout.TextHintProvider.
func (o *output) TextHints() textlayout.TextHints {
	return textlayout.TextHints{
		PixelWidth:               o.width,
		PixelHeight:              o.height,
		SupportsVerticalScroll:   true,
		SupportsHorizontalScroll: true,
		SupportsAutoScroll:       true,
		Capability:               textlayout.CapColorFast,
		DefaultTickerDirection:   textlayout.TickerDirectionVertical,
		DefaultLineMode:          textlayout.LineModeTruncate,
	}
}

// Close disconnects and, if cyberhud started the compositor, stops it.
func (o *output) Close() error {
	o.closeOnce.Do(func() {
		o.c.close(nil)
		o.unmap()
		if o.cage != nil {
			o.cage.stop()
		}
	})
	return nil
}

func (o *output) unmap() {
	if o.mem != nil {
		_ = unix.Munmap(o.mem)
		o.mem = nil
	}
}
