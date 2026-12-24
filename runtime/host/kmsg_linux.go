//go:build linux

package host

import (
	"fmt"
	"syscall"
	"time"
)

// kmsgPath is the kernel log device.
const kmsgPath = "/dev/kmsg"

// kmsgBuf is the read buffer size: the kernel refuses a read into a buffer
// smaller than its largest record (8 KiB).
const kmsgBuf = 8192

// maxPollRecords bounds the records one Poll returns, so a flood in the log
// cannot hold a sampler tick.
const maxPollRecords = 4096

// KernelLog reads new kernel log messages from /dev/kmsg. It carries a read
// position, so each [KernelLog.Poll] returns only what is new. Opened with
// [OpenKernelLog], it first yields everything still in the kernel's ring
// buffer, which on a Raspberry Pi reaches back to boot.
//
// A KernelLog is not safe for concurrent use.
type KernelLog struct {
	fd   int
	boot time.Time
}

// OpenKernelLog opens /dev/kmsg for non-blocking reads. It returns an error
// wrapping [ErrKernelLogUnavailable] when the process may not read the log.
func OpenKernelLog() (*KernelLog, error) {
	return openKernelLogAt(kmsgPath, time.Now().Add(-Uptime()))
}

// openKernelLogAt is OpenKernelLog for the device at path and a given boot
// time, the seam a test points at a fake source.
func openKernelLogAt(path string, boot time.Time) (*KernelLog, error) {
	fd, err := syscall.Open(path, syscall.O_RDONLY|syscall.O_NONBLOCK|syscall.O_CLOEXEC, 0)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrKernelLogUnavailable, err)
	}
	return &KernelLog{fd: fd, boot: boot}, nil
}

// Poll returns the messages logged since the last call, oldest first, without
// waiting for more. A message the kernel overwrote before it was read is
// skipped.
func (k *KernelLog) Poll() ([]KernelRecord, error) {
	var out []KernelRecord
	buf := make([]byte, kmsgBuf)
	for len(out) < maxPollRecords {
		n, err := syscall.Read(k.fd, buf)
		switch err {
		case nil:
		case syscall.EAGAIN:
			return out, nil
		case syscall.EPIPE, syscall.EINTR:
			continue // overwritten record, or interrupted: read the next
		default:
			return out, err
		}
		if rec, ok := parseKernelRecord(string(buf[:n]), k.boot); ok {
			out = append(out, rec)
		}
	}
	return out, nil
}

// Close releases the device.
func (k *KernelLog) Close() error { return syscall.Close(k.fd) }
