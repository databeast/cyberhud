package styles

import (
	"github.com/databeast/cyberhud/display/feedkit"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/tiercatalog"
)

// MonoSlow300x400Style renders the MQTT message feed on a 300x400 mono-slow panel.
var MonoSlow300x400Style = def{
	id: style.ID{Cap: style.MonoSlow, W: 300, H: 400},
	p:  Params{BuildFn: buildMonoSlow300x400},
}

func buildMonoSlow300x400(snap feedkit.Data, ctx style.StyleContext, _ def) style.ViewData {
	return feedkit.BuildItemsOnly(snap, ctx, feedkit.ItemsConfig{
		Tier:       tiercatalog.TierLarge,
		PaddingPct: 2,
	})
}
