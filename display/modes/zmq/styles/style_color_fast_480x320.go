package styles

import (
	"github.com/databeast/cyberhud/display/modes/zmq/content"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/tiercatalog"
)

// ColorFast480x320Style renders the ZMQ message feed on a 480x320 color-fast panel.
var ColorFast480x320Style = def{
	id: style.ID{Cap: style.ColorFast, W: 480, H: 320},
	p:  Params{BuildFn: buildColorFast480x320},
}

func buildColorFast480x320(snap content.ZMQData, ctx style.StyleContext, _ def) style.ViewData {
	return buildColorItemsOnly(snap, ctx, itemsConfig{
		tier:       tiercatalog.TierNormal,
		paddingPct: 0,
	})
}
