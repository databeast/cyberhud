package styles

import (
	"github.com/databeast/cyberhud/display/feedkit"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/tiercatalog"
)

// MonoFast320x240Style renders the MQTT message feed on a 320x240 mono-fast panel.
var MonoFast320x240Style = def{
	id: style.ID{Cap: style.MonoFast, W: 320, H: 240},
	p:  Params{BuildFn: buildMonoFast320x240},
}

func buildMonoFast320x240(snap feedkit.Data, ctx style.StyleContext, _ def) style.ViewData {
	return feedkit.BuildItemsOnly(snap, ctx, feedkit.ItemsConfig{
		Tier:       tiercatalog.TierNormal,
		PaddingPct: 0,
	})
}
