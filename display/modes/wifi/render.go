package wifi

import (
	"github.com/databeast/cyberhud/display/modes/wifi/source"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
	"github.com/databeast/cyberhud/display/widgets"
)

// BuildView renders the current wifi state for a region with hints.
func BuildView(hints textlayout.TextHints) style.ViewData {
	return buildView(hints, source.GatherWifiState())
}

func buildView(hints textlayout.TextHints, data source.WifiData) style.ViewData {
	res := style.ResolveStyle(wifiRegistry, hints, "wifi", "")
	v := source.View{Data: data, Settings: source.SettingsOf(GetPolicy())}
	vd := res.Finish(res.Style.Build(v, res.Context(hints)))
	if vd.Sprites == nil {
		vd.Sprites = []widgets.Sprite{}
	}
	return vd
}

// BuildViewWithHints renders WiFi view data with explicit panel hints.
func BuildViewWithHints(hints textlayout.TextHints) style.ViewData {
	return buildView(hints, source.GatherWifiState())
}
