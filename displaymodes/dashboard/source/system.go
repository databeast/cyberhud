package source

import (
	"github.com/databeast/cyberhud/display/surface/textfmt"
	"github.com/databeast/cyberhud/runtime/host"
)

// GetUptime returns the formatted system uptime string.
func GetUptime() string { return textfmt.Uptime(host.Uptime()) }
