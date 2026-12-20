package modeapi

import "github.com/databeast/cyberhud/display/action"

// Actor is implemented by a mode instance whose mode advertises actions in
// its catalog definition (catalog.Definition.Actions). A mode that advertises
// none does not implement it.
//
// Invoke is called on the render goroutine, and only with an ID from the
// mode's advertised list. The mode decides what the action means in its
// current state, and changes its own state; the region renders after every
// invocation, so the change shows at once. Nothing is returned, because
// nothing outside the mode needs anything back.
type Actor interface {
	Invoke(id action.ID)
}
