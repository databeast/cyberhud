//go:build linux

package keyboard

import (
	"encoding/binary"
	"errors"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

// The evdev ioctl numbers are built from the Linux _IOC encoding, which is
// the same on every architecture the daemon runs on.
const (
	iocRead  = 2
	iocWrite = 1

	evKey = 0x01

	// keyBits is enough bytes for the key bitmap (KEY_MAX is 0x2ff).
	keyBits = 0x2ff/8 + 1
)

func ioc(dir, nr, size uintptr) uintptr {
	return dir<<30 | size<<16 | uintptr('E')<<8 | nr
}

var eviocgrab = ioc(iocWrite, 0x90, unsafe.Sizeof(int32(0)))

func eviocgbit(ev, size uintptr) uintptr { return ioc(iocRead, 0x20+ev, size) }
func eviocgname(size uintptr) uintptr    { return ioc(iocRead, 0x06, size) }

// eventSize is the kernel's struct input_event: a timeval, then type, code
// and value.
var eventSize = int(unsafe.Sizeof(syscall.Timeval{})) + 8

// evdevDevice is one /dev/input/event node.
type evdevDevice struct {
	path string
	name string
	f    *os.File
	buf  []byte
	// queue holds events decoded from the last read and not yet returned.
	queue []Event
	once  sync.Once
}

func (d *evdevDevice) Path() string { return d.path }
func (d *evdevDevice) Name() string { return d.name }

func (d *evdevDevice) ioctl(req, arg uintptr) (uintptr, error) {
	rc, err := d.f.SyscallConn()
	if err != nil {
		return 0, err
	}
	var r uintptr
	var errno syscall.Errno
	if cerr := rc.Control(func(fd uintptr) {
		r, _, errno = syscall.Syscall(syscall.SYS_IOCTL, fd, req, arg)
	}); cerr != nil {
		return 0, cerr
	}
	if errno != 0 {
		return 0, errno
	}
	return r, nil
}

// Grab implements Device.
func (d *evdevDevice) Grab(on bool) error {
	var v uintptr
	if on {
		v = 1
	}
	_, err := d.ioctl(eviocgrab, v)
	return err
}

// Close implements Device. It may be called more than once.
func (d *evdevDevice) Close() error {
	var err error
	d.once.Do(func() { err = d.f.Close() })
	return err
}

// Read implements Device: the next key event, skipping the sync and
// other event types a keyboard also reports.
func (d *evdevDevice) Read() (Event, error) {
	for len(d.queue) == 0 {
		n, err := d.f.Read(d.buf)
		if err != nil {
			return Event{}, err
		}
		for off := 0; off+eventSize <= n; off += eventSize {
			rec := d.buf[off : off+eventSize]
			tail := rec[eventSize-8:]
			if binary.NativeEndian.Uint16(tail[0:2]) != evKey {
				continue
			}
			d.queue = append(d.queue, Event{
				Code:  Code(binary.NativeEndian.Uint16(tail[2:4])),
				Value: Value(int32(binary.NativeEndian.Uint32(tail[4:8]))),
				At:    time.Now(),
			})
		}
	}
	ev := d.queue[0]
	d.queue = d.queue[1:]
	return ev, nil
}

// bit reports whether bit n is set in a kernel bitmap.
func bit(bits []byte, n int) bool {
	return n/8 < len(bits) && bits[n/8]&(1<<(n%8)) != 0
}

// isKeyboard reports whether the device has letter keys, which tells a
// keyboard from a mouse, a power button or a media-key node.
func (d *evdevDevice) isKeyboard() bool {
	types := make([]byte, 4)
	if _, err := d.ioctl(eviocgbit(0, uintptr(len(types))), uintptr(unsafe.Pointer(&types[0]))); err != nil {
		return false
	}
	if !bit(types, evKey) {
		return false
	}
	keys := make([]byte, keyBits)
	if _, err := d.ioctl(eviocgbit(evKey, uintptr(len(keys))), uintptr(unsafe.Pointer(&keys[0]))); err != nil {
		return false
	}
	return bit(keys, int(KeyA)) && bit(keys, int(KeyEnter)) && bit(keys, int(KeySpace))
}

func (d *evdevDevice) readName() string {
	buf := make([]byte, 256)
	n, err := d.ioctl(eviocgname(uintptr(len(buf))), uintptr(unsafe.Pointer(&buf[0])))
	if err != nil || n == 0 {
		return filepath.Base(d.path)
	}
	// The kernel's count includes the terminating NUL.
	return string(buf[:max(int(n)-1, 0)])
}

// warned holds the paths already reported as unreadable, so the periodic
// scan logs each once.
var warned sync.Map

// findHost is the default Finder: the host's /dev/input/event* keyboards.
func findHost(isOpen func(string) bool) []Device {
	paths, _ := filepath.Glob("/dev/input/event*")
	var out []Device
	for _, p := range paths {
		if isOpen(p) {
			continue
		}
		f, err := os.Open(p)
		if err != nil {
			if _, seen := warned.LoadOrStore(p, true); !seen && !errors.Is(err, fs.ErrNotExist) {
				log.Printf("keyboard: %s: %v (is the daemon's user in the \"input\" group?)", p, err)
			}
			continue
		}
		d := &evdevDevice{path: p, f: f, buf: make([]byte, eventSize*32)}
		if !d.isKeyboard() {
			_ = f.Close()
			continue
		}
		d.name = d.readName()
		warned.Delete(p)
		out = append(out, d)
	}
	return out
}
