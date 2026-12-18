// Package image provides a display mode for displaying externally-supplied images.
package image

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"os"
	"strings"
	"sync"

	"github.com/databeast/cyberhud/display/catalog"
	"github.com/databeast/cyberhud/display/modeapi"
)

// Sub-styles of the image mode: how the image is presented.
const (
	StyleDefault  = "default"
	StyleBordered = "bordered"
)

var allowedStyles = []string{StyleDefault, StyleBordered}

func init() {
	catalog.Register(catalog.Definition{
		ID:       "image",
		Title:    "Image",
		Category: "Data",
		Scope:    "any",
		Summary:  "Externally supplied image displayed full-panel with configurable scaling policy.",
		Order:    80,
		Options:  policy.Options(),
	})
	// The sub-commands reach the policy state, so they are added here rather
	// than in its Spec.
	policy.Subcommand("set", handleSet)
	policy.Subcommand("clear", func([]string) string {
		Clear()
		return "OK image cleared"
	})
	policy.Register("Manage externally supplied images and fit policy.")
}

// noImage is the info line with no image loaded.
const noImage = "(no image)"

// imageState is the externally supplied image. Its policy is the mode's
// policy state.
var imageState = struct {
	sync.RWMutex
	current image.Image
}{}

// Handler implements modeapi.Handler for image mode.
type Handler struct{}

func (Handler) HandleAction(act modeapi.Action) modeapi.Result {
	switch act {
	case modeapi.Primary, modeapi.Secondary:
		return modeapi.Result{Navigate: "menu"}
	}
	return modeapi.Result{}
}

// SetImage replaces the displayed image with a new one, under policy p.
func SetImage(img image.Image, p Policy) {
	imageState.Lock()
	imageState.current = img
	imageState.Unlock()
	SetPolicy(p)
}

// Current returns the currently displayed image and its scaling policy.
func Current() (image.Image, Policy) {
	imageState.RLock()
	defer imageState.RUnlock()
	return imageState.current, PolicySnapshot()
}

// Info returns a brief text description of the current image.
func Info() string {
	img, p := Current()
	if img == nil {
		return noImage
	}
	bounds := img.Bounds()
	return fmt.Sprintf("%dx%d (%s)", bounds.Dx(), bounds.Dy(), p.Fit)
}

// Clear removes the current image and restores the default policy.
func Clear() {
	imageState.Lock()
	imageState.current = nil
	imageState.Unlock()
	SetPolicy(DefaultPolicy())
}

// BuildItems returns text items for the image mode panel.
func BuildItems() []string {
	info := Info()
	if info == noImage {
		return []string{info}
	}
	return []string{
		fmt.Sprintf("Image: %s", info),
		"",
		"(full-panel rendering)",
	}
}

// handleSet is the "image set <file|base64> <data>" sub-command; args are the
// words after "set".
func handleSet(args []string) string {
	if len(args) < 2 {
		return "ERR usage: image set <file|base64> <data>"
	}
	source := strings.ToLower(strings.TrimSpace(args[0]))
	data := strings.TrimSpace(strings.Join(args[1:], " "))
	switch source {
	case "file":
		return setFromFile(data)
	case "base64":
		return setFromBase64(data)
	default:
		return "ERR source must be 'file' or 'base64'"
	}
}

func setFromFile(path string) string {
	if path == "" {
		return "ERR image file path must not be empty"
	}
	f, err := os.Open(path)
	if err != nil {
		return fmt.Sprintf("ERR failed to open image file: %v", err)
	}
	defer f.Close()

	var img image.Image
	switch {
	case strings.HasSuffix(strings.ToLower(path), ".png"):
		decoded, err := png.Decode(f)
		if err != nil {
			return fmt.Sprintf("ERR failed to decode PNG: %v", err)
		}
		img = decoded
	case strings.HasSuffix(strings.ToLower(path), ".jpg"), strings.HasSuffix(strings.ToLower(path), ".jpeg"):
		decoded, err := jpeg.Decode(f)
		if err != nil {
			return fmt.Sprintf("ERR failed to decode JPEG: %v", err)
		}
		img = decoded
	default:
		return "ERR unsupported image format (PNG or JPEG required)"
	}

	SetImage(img, PolicySnapshot())
	bounds := img.Bounds()
	return fmt.Sprintf("OK image loaded %dx%d", bounds.Dx(), bounds.Dy())
}

func setFromBase64(data string) string {
	if data == "" {
		return "ERR base64 image data must not be empty"
	}
	decoded, err := base64.StdEncoding.DecodeString(data)
	if err != nil {
		return fmt.Sprintf("ERR failed to decode base64: %v", err)
	}

	var img image.Image
	pngImg, pngErr := png.Decode(bytes.NewReader(decoded))
	if pngErr == nil {
		img = pngImg
	} else {
		jpgImg, jpgErr := jpeg.Decode(bytes.NewReader(decoded))
		if jpgErr == nil {
			img = jpgImg
		}
	}

	if img == nil {
		return "ERR failed to decode image (PNG or JPEG required)"
	}

	SetImage(img, PolicySnapshot())
	bounds := img.Bounds()
	return fmt.Sprintf("OK image loaded %dx%d", bounds.Dx(), bounds.Dy())
}
