//go:build !linux

package host

// KernelLog reads kernel log messages. Off Linux there is none, so it is never
// constructed: [OpenKernelLog] always fails.
type KernelLog struct{}

// OpenKernelLog always fails off Linux with [ErrKernelLogUnavailable].
func OpenKernelLog() (*KernelLog, error) { return nil, ErrKernelLogUnavailable }

// Poll returns nothing off Linux.
func (k *KernelLog) Poll() ([]KernelRecord, error) { return nil, nil }

// Close does nothing off Linux.
func (k *KernelLog) Close() error { return nil }
