package zmq

import (
	"github.com/databeast/cyberhud/display/modes/zmq/content"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
)

// BuildView returns the ZMQ mode view data for the display runtime.
//
// It assembles the mode snapshot (buffer lines plus the stream identity from
// the active policy), resolves the best-fit style for the panel, and delegates
// layout entirely to that style. Empty-buffer handling is the style's job, so
// each panel profile can present its own waiting state.
func BuildView(hints textlayout.TextHints) style.ViewData {
	p := GetPolicy()
	res := style.ResolveStyle(zmqRegistry, hints, "zmq", "")

	// Build the snapshot for style dispatch.
	snap := content.ZMQData{
		Lines:      content.SnapshotLines(),
		Endpoint:   p.Endpoint,
		SocketType: p.SocketType,
		Topic:      p.Topic,
	}
	return res.Finish(res.Style.Build(snap, res.Context(hints)))
}
