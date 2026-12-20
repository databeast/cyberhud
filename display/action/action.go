// Package action names the actions a display mode or the runtime advertises
// for something outside it to invoke. It is a leaf package, like modeid, so
// the catalog, the mode API, the input bindings and the dispatcher can all
// name an action without importing one another.
//
// An action knows nothing about what invokes it. A mode advertises an ordered,
// fixed list of actions and decides what each one means in its current state.
package action

// ID is an action's stable identifier within its owner (a mode, or the
// runtime). Saved bindings reference it, so it does not change between
// releases once published.
type ID string

// Def is one advertised action.
type Def struct {
	ID ID
	// Label is the action's name for a human reader, such as "Next style".
	Label string
}
