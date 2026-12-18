package ticker

import "github.com/databeast/cyberhud/display/modeapi"

// Handler implements modeapi.Handler for ticker mode.
// Ticker is externally driven, so local button actions are no-ops for now.
type Handler struct{}

func (Handler) HandleAction(act modeapi.Action) modeapi.Result {
	return modeapi.Result{}
}
