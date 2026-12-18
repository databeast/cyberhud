package dashboard

import (
	"github.com/databeast/cyberhud/display/modes/dashboard/source"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
)

type Policy = source.Policy

func DefaultPolicy() Policy { return source.DefaultPolicy() }

func NormalizePolicy(p Policy) Policy { return policy.Normalize(p) }

func Registry() *style.Registry[source.View] {
	return dashboardRegistry
}

var AllowedAccentsExported = source.Accents.Allowed

func GetWifiSSIDExported() string { return source.GetWifiSSID() }

func GetPanelNameExported(hints textlayout.TextHints) string { return source.GetPanelName(hints) }
