package styles

import (
	"github.com/databeast/cyberhud/display/modes/zmq/content"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/tiercatalog"
)

// GrayscaleSlow320x240Style renders the ZMQ message feed on a 320x240 grayscale-slow panel.
var GrayscaleSlow320x240Style = def{
	id: style.ID{Cap: style.GrayscaleSlow, W: 320, H: 240},
	p:  Params{BuildFn: buildGrayscaleSlow320x240},
}

func buildGrayscaleSlow320x240(snap content.ZMQData, ctx style.StyleContext, _ def) style.ViewData {
	return buildItemsOnly(snap, ctx, itemsConfig{
		tier:       tiercatalog.TierNormal,
		paddingPct: 2,
	})
}
