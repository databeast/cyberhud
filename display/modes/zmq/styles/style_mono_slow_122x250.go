package styles

import (
	"github.com/databeast/cyberhud/display/modes/zmq/content"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/tiercatalog"
)

// MonoSlow122x250Style renders the ZMQ message feed on a 122x250 mono-slow panel.
var MonoSlow122x250Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 122, H: 250},
	p:  Params{BuildFn: buildMonoSlow122x250},
}

func buildMonoSlow122x250(snap content.ZMQData, ctx style.StyleContext, _ def) style.ViewData {
	return buildItemsOnly(snap, ctx, itemsConfig{
		tier:       tiercatalog.TierNormal,
		paddingPct: 2,
	})
}
