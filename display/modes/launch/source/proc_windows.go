//go:build windows

package source

import "os/exec"

// isolate is a no-op on Windows: cancellation kills the process itself.
func isolate(cmd *exec.Cmd) {}
