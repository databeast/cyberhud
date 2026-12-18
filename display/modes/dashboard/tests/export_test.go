package tests

import (
	"github.com/databeast/cyberhud/display/modes/dashboard"
	"github.com/databeast/cyberhud/display/modes/dashboard/source"
)

// NormalizePolicyExported exports normalizePolicy for property-based testing.
var NormalizePolicyExported = dashboard.NormalizePolicy

// DashboardRegistryExported exports dashboardRegistry for property-based testing.
var DashboardRegistryExported = dashboard.Registry()

// BuildSnapshotExported exports buildSnapshot for property-based testing.
var BuildSnapshotExported = source.BuildDashboardContent

// GetUptimeExported exports getUptime for property-based testing.
var GetUptimeExported = source.GetUptime

// GetWifiSSIDExported exports getWifiSSID for property-based testing.
var GetWifiSSIDExported = source.GetWifiSSID

// GetPanelNameExported exports getPanelName for property-based testing.
var GetPanelNameExported = source.GetPanelName
