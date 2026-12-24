package zmq

import (
	"strings"

	"github.com/databeast/cyberhud/display/feedkit"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
	"github.com/databeast/cyberhud/displaymodes/zmq/content"
)

// BuildView returns the ZMQ mode view data for the display runtime.
//
// It assembles the feed data (buffer lines plus the text to show while there
// are none), resolves the best-fit style for the panel, and delegates layout
// entirely to that style.
func BuildView(hints textlayout.TextHints) style.ViewData {
	p := GetPolicy()
	res := style.ResolveStyle(zmqRegistry, hints, "zmq", "")

	data := feedkit.Data{
		Lines:     content.SnapshotLines(),
		EmptyText: emptyText(p),
	}
	return res.Finish(res.Style.Build(data, res.Context(hints)))
}

// emptyText is what the feed shows with no messages: the lack of an endpoint
// when the mode is not configured yet, otherwise that it is waiting.
func emptyText(p content.Policy) string {
	if strings.TrimSpace(p.Endpoint) == "" {
		return "no endpoint set"
	}
	return "waiting for messages"
}
