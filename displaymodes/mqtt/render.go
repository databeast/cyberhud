package mqtt

import (
	"strings"

	"github.com/databeast/cyberhud/display/feedkit"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
	"github.com/databeast/cyberhud/displaymodes/mqtt/content"
)

// BuildView returns the MQTT mode view data for the display runtime.
//
// It assembles the feed data (buffer lines plus the text to show while there
// are none), resolves the best-fit style for the panel, and delegates layout
// entirely to that style.
func BuildView(hints textlayout.TextHints) style.ViewData {
	p := GetPolicy()
	res := style.ResolveStyle(mqttRegistry, hints, "mqtt", "")

	data := feedkit.Data{
		Lines:     content.SnapshotLines(),
		EmptyText: emptyText(p),
	}
	return res.Finish(res.Style.Build(data, res.Context(hints)))
}

// emptyText is what the feed shows with no messages: what is still missing
// when the mode is not configured yet, otherwise that it is waiting.
func emptyText(p content.Policy) string {
	switch {
	case strings.TrimSpace(p.Broker) == "":
		return "no broker set"
	case strings.TrimSpace(p.Topic) == "":
		return "no topic set"
	default:
		return "waiting for messages"
	}
}
