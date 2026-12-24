package styles

import (
	"github.com/databeast/cyberhud/display/feedkit"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/tiercatalog"
)

// MonoSlow250x122Style renders the MQTT message feed on a 250x122 mono-slow panel.
var MonoSlow250x122Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 250, H: 122},
	p:  Params{BuildFn: buildMonoSlow250x122},
}

func buildMonoSlow250x122(snap feedkit.Data, ctx style.StyleContext, _ def) style.ViewData {
	return feedkit.BuildItemsOnly(snap, ctx, feedkit.ItemsConfig{
		Tier:       tiercatalog.TierNormal,
		PaddingPct: 2,
	})
}
