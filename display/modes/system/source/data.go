package source

import "image"

// SystemSnapshot captures all state fields needed by system mode styles for rendering.
type SystemSnapshot struct {
	Hostname string
	OSArch   string
	Uptime   string
	IPs      []string
	GetIcon  func(name string) (image.Image, bool)
}
