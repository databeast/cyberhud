package styles

import (
	"github.com/databeast/cyberhud/display/modes/zmq/content"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/tiercatalog"
)

// ColorFast320x240Style renders the ZMQ message feed on a 320x240 color-fast panel.
var ColorFast320x240Style = def{
	id: style.ID{Cap: style.ColorFast, W: 320, H: 240},
	p:  Params{BuildFn: buildColorFast320x240},
}

func buildColorFast320x240(snap content.ZMQData, ctx style.StyleContext, _ def) style.ViewData {
	return buildColorItemsOnly(snap, ctx, itemsConfig{
		tier:       tiercatalog.TierNormal,
		paddingPct: 0,
	})
}
