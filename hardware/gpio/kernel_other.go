//go:build !linux

package gpio

// headerKernel is nil: the kernel GPIO character device is Linux's.
func headerKernel() kernelChip { return nil }
