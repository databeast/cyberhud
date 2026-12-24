package styles

import (
	"github.com/databeast/cyberhud/display/feedkit"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/tiercatalog"
)

// MonoFast128x64Style renders the MQTT message feed on a 128x64 mono-fast panel.
var MonoFast128x64Style = def{
	id: style.ID{Cap: style.MonoFast, W: 128, H: 64},
	p:  Params{BuildFn: buildMonoFast128x64},
}

func buildMonoFast128x64(snap feedkit.Data, ctx style.StyleContext, _ def) style.ViewData {
	return feedkit.BuildItemsOnly(snap, ctx, feedkit.ItemsConfig{
		Tier:       tiercatalog.TierSmall,
		PaddingPct: 0,
	})
}
