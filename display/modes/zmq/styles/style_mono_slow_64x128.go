package styles

import (
	"github.com/databeast/cyberhud/display/modes/zmq/content"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/tiercatalog"
)

// MonoSlow64x128Style renders the ZMQ message feed on a 64x128 mono-slow panel.
var MonoSlow64x128Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 64, H: 128},
	p:  Params{BuildFn: buildMonoSlow64x128},
}

func buildMonoSlow64x128(snap content.ZMQData, ctx style.StyleContext, _ def) style.ViewData {
	return buildItemsOnly(snap, ctx, itemsConfig{
		tier:       tiercatalog.TierNormal,
		paddingPct: 2,
	})
}
