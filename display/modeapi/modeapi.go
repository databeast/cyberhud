// Package modeapi is the contract between display modes and the code that
// hosts them: the mode instance interface, mode identifiers, and the input
// action types. The region, the mode registry and the runtime all import it,
// and it imports none of them, so none of them has to import another to talk
// about a mode.
package modeapi

import (
	"github.com/databeast/cyberhud/display/modeid"
	"github.com/databeast/cyberhud/display/style"
)

// ModeID names a display mode, e.g. "clock" or "attract_matrix". It is
// defined in the leaf package modeid, so the render plane can name a mode.
type ModeID = modeid.ID

// ModeInstance is the per-region runtime object for an active display mode.
// It is constructed once per mode activation and dropped when the mode is
// deactivated. The Region hosts the instance and the renderer calls it.
type ModeInstance interface {
	// ID returns the mode identifier (e.g. "clock", "dashboard"). It is
	// non-empty, lowercase, and matches the ID used at factory registration.
	ID() string

	// Activate is called once when the mode becomes active on a region,
	// before any BuildView. Modes with background goroutines start them here.
	Activate()

	// Deactivate is called once when the mode is replaced or the region shuts
	// down. Modes with background goroutines stop them here. No BuildView call
	// happens after Deactivate returns.
	Deactivate()

	// ActionHandler returns the input handler for this instance, or nil when
	// the mode does not respond to input.
	ActionHandler() Handler

	// BuildView produces the rendering output for the current frame.
	//
	// The mode is responsible for layout; the renderer only draws. Everything
	// the renderer needs about geometry must be in the returned ViewData (see
	// the layout contract on style.ViewData). BuildView takes no arguments: a
	// style solves its own fit against real per-row font metrics and reports
	// it in the ViewData. Each row of ViewData.Text names the font it was
	// measured with, and the renderer draws it with exactly that font.
	BuildView() style.ViewData
}
