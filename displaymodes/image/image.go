// Package image provides a display mode for displaying externally-supplied
// images, one or many: a still, a GIF, or a slideshow of files, directories and
// images pushed as data.
package image

import (
	"image"

	"github.com/databeast/cyberhud/display/catalog"
	"github.com/databeast/cyberhud/displaymodes/image/source"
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
		Summary:  "Externally supplied images, from files, directories or pushed data, shown as a slideshow with transitions.",
		Order:    80,
		Options:  policy.Options(),
		Actions:  actions,
	})
	// The sub-commands reach the policy state, so they are added here rather
	// than in its Spec.
	policy.Subcommand("set", handleSet)
	policy.Subcommand("add", handleAdd)
	policy.Subcommand("remove", handleRemove)
	policy.Subcommand("list", func([]string) string { return handleList() })
	policy.Subcommand("clear", func([]string) string {
		Clear()
		return applied("OK image cleared")
	})
	policy.Register("Manage externally supplied images, the slideshow and fit policy.")
}

// noImage is the line shown with no image loaded.
const noImage = "(no image)"

// SetImage replaces the images shown with img, under policy p.
func SetImage(img image.Image, p Policy) {
	pushImages(source.Clip{Frames: []image.Image{img}})
	dropCached()
	SetPolicy(p)
}

// Clear removes every image and restores the default policy.
func Clear() {
	clearLibrary()
	SetPolicy(DefaultPolicy())
}
