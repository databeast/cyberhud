package styles

import (
	"github.com/databeast/cyberhud/display/feedkit"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/tiercatalog"
)

// MonoSlow400x300Style renders the MQTT message feed on a 400x300 mono-slow panel.
var MonoSlow400x300Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 400, H: 300},
	p:  Params{BuildFn: buildMonoSlow400x300},
}

func buildMonoSlow400x300(snap feedkit.Data, ctx style.StyleContext, _ def) style.ViewData {
	return feedkit.BuildItemsOnly(snap, ctx, feedkit.ItemsConfig{
		Tier:       tiercatalog.TierNormal,
		PaddingPct: 2,
	})
}
