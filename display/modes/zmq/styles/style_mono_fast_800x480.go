package styles

import (
	"github.com/databeast/cyberhud/display/modes/zmq/content"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/tiercatalog"
)

// MonoFast800x480Style renders the ZMQ message feed on a 800x480 mono-fast panel.
var MonoFast800x480Style = def{
	id: style.ID{Cap: style.MonoFast, W: 800, H: 480},
	p:  Params{BuildFn: buildMonoFast800x480},
}

func buildMonoFast800x480(snap content.ZMQData, ctx style.StyleContext, _ def) style.ViewData {
	return buildItemsOnly(snap, ctx, itemsConfig{
		tier:       tiercatalog.TierLarge,
		paddingPct: 0,
	})
}
