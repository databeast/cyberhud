//go:build !linux

package keyboard

// findHost finds nothing: evdev is Linux only.
func findHost(func(string) bool) []Device { return nil }
