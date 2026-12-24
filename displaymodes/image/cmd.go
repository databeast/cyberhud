package image

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/databeast/cyberhud/displaymodes/image/source"
)

// handleSet is the "image set <file|base64> <data>" sub-command: the one image
// shown, replacing every other.
func handleSet(args []string) string { return handleLoad("set", args) }

// handleAdd is the "image add <file|base64> <data>" sub-command: one more
// image in the show.
func handleAdd(args []string) string { return handleLoad("add", args) }

func handleLoad(verb string, args []string) string {
	if len(args) < 2 {
		return "ERR usage: image " + verb + " <file|base64> <data>"
	}
	data := strings.TrimSpace(strings.Join(args[1:], " "))
	switch strings.ToLower(strings.TrimSpace(args[0])) {
	case "file":
		return loadPath(data, verb == "set")
	case "base64":
		return loadBase64(data, verb == "set")
	default:
		return "ERR source must be 'file' or 'base64'"
	}
}

// loadPath adds the file or directory at path to the show; with replace, it
// is the only thing in it. A file must be an image now. A directory may be
// empty: images dropped into it later are picked up.
func loadPath(path string, replace bool) string {
	if path == "" {
		return "ERR image file path must not be empty"
	}
	if abs, err := filepath.Abs(path); err == nil {
		path = abs
	}
	st, err := os.Stat(path)
	if err != nil {
		return fmt.Sprintf("ERR failed to open image file: %v", err)
	}
	if !st.IsDir() {
		f, err := os.Open(path)
		if err != nil {
			return fmt.Sprintf("ERR failed to open image file: %v", err)
		}
		_, _, err = image.DecodeConfig(f)
		f.Close()
		if err != nil {
			return "ERR unsupported image format (PNG, JPEG, GIF, WebP or BMP required)"
		}
	}
	dropCached()
	if replace {
		pushImages()
	}
	updatePolicy(func(p *Policy) {
		if replace {
			p.Paths = nil
		}
		p.Paths = append(p.Paths, path)
	})
	return applied(fmt.Sprintf("OK image sources=%d", sources()))
}

// loadBase64 adds the image encoded in data to the show, in memory only;
// with replace, it is the only thing in it.
func loadBase64(data string, replace bool) string {
	if data == "" {
		return "ERR base64 image data must not be empty"
	}
	raw, err := base64.StdEncoding.DecodeString(data)
	if err != nil {
		return fmt.Sprintf("ERR failed to decode base64: %v", err)
	}
	clip, err := source.Decode(bytes.NewReader(raw))
	if err != nil {
		return "ERR failed to decode image (PNG, JPEG, GIF, WebP or BMP required)"
	}
	dropCached()
	if replace {
		pushImages(clip)
		updatePolicy(func(p *Policy) { p.Paths = nil })
	} else {
		addImage(clip)
	}
	return applied(fmt.Sprintf("OK image sources=%d", sources()))
}

// sources is the number of things in the show: pushed images and paths.
func sources() int { return pushedImages() + len(GetPolicy().Paths) }

// handleRemove is "image remove <number|path>": a source by its number in
// `image list`, or a path as it was added.
func handleRemove(args []string) string {
	if len(args) == 0 {
		return "ERR usage: image remove <number|path>"
	}
	target := strings.TrimSpace(strings.Join(args, " "))
	removed := false
	if n, err := strconv.Atoi(target); err == nil && n >= 1 {
		if pushes := pushedImages(); n <= pushes {
			removed = removePushed(n)
		} else {
			updatePolicy(func(p *Policy) {
				if at := n - pushes - 1; at < len(p.Paths) {
					p.Paths = append(p.Paths[:at], p.Paths[at+1:]...)
					removed = true
				}
			})
		}
	} else {
		abs, aerr := filepath.Abs(target)
		updatePolicy(func(p *Policy) {
			for at, path := range p.Paths {
				if path == target || (aerr == nil && path == abs) {
					p.Paths = append(p.Paths[:at], p.Paths[at+1:]...)
					removed = true
					return
				}
			}
		})
	}
	if !removed {
		return fmt.Sprintf("ERR no image source %q", target)
	}
	dropCached()
	return applied(fmt.Sprintf("OK image sources=%d", sources()))
}

// handleList is "image list": the sources, numbered as `image remove` takes
// them.
func handleList() string {
	var b strings.Builder
	n := 0
	lines := describePushed()
	for _, path := range GetPolicy().Paths {
		desc := path
		if st, err := os.Stat(path); err != nil {
			desc += " (missing)"
		} else if st.IsDir() {
			desc += fmt.Sprintf(" (directory, %d images)", len(imageFiles(path)))
		}
		lines = append(lines, desc)
	}
	for _, l := range lines {
		n++
		fmt.Fprintf(&b, " [%d] %s", n, l)
	}
	return fmt.Sprintf("OK image sources=%d%s", n, b.String())
}
