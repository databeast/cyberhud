package styles

import (
	"github.com/databeast/cyberhud/display/modes/zmq/content"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/tiercatalog"
)

// MonoFast128x32Style renders the ZMQ message feed on a 128x32 mono-fast panel.
var MonoFast128x32Style = def{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 32},
	p:  Params{BuildFn: buildMonoFast128x32},
}

func buildMonoFast128x32(snap content.ZMQData, ctx style.StyleContext, _ def) style.ViewData {
	return buildItemsOnly(snap, ctx, itemsConfig{
		tier:       tiercatalog.TierSmall,
		paddingPct: 0,
	})
}
