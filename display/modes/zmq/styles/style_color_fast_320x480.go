package styles

import (
	"github.com/databeast/cyberhud/display/modes/zmq/content"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/tiercatalog"
)

// ColorFast320x480Style renders the ZMQ message feed on a 320x480 color-fast panel.
var ColorFast320x480Style = def{
	id: style.ID{Cap: style.ColorFast, W: 320, H: 480},
	p:  Params{BuildFn: buildColorFast320x480},
}

func buildColorFast320x480(snap content.ZMQData, ctx style.StyleContext, _ def) style.ViewData {
	return buildColorItemsOnly(snap, ctx, itemsConfig{
		tier:       tiercatalog.TierLarge,
		paddingPct: 0,
	})
}
