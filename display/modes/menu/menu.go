package menu

import (
	"image"

	"github.com/databeast/cyberhud/display/catalog"
	"github.com/databeast/cyberhud/display/modes/menu/source"
	"github.com/databeast/cyberhud/display/widgets"
)

// Allowed style values for the menu mode.
const (
	StyleFramed = "framed"
	StylePlain  = "plain"
)

func init() {
	catalog.Register(catalog.Definition{
		ID:       "menu",
		Title:    "Menu",
		Category: "Meta",
		Summary:  "Interactive main menu for navigating top-level screens.",
		Order:    10,
		Options:  policy.Options(),
	})
}

// Items returns the top-level menu entries for the primary UI mode.
func Items() []string { return source.Items() }

// Destinations maps cursor position to the mode to navigate to on select.
var Destinations = []string{"stemma", "gpio", "gpio-control", "usb", "serial", "system"}

// BorderBuilder is a function that builds border frame sprites for a given pixel bounds.
type BorderBuilder func(bounds image.Rectangle) []widgets.Sprite
