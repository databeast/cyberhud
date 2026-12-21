package styles

import (
	"image/color"

	"github.com/databeast/cyberhud/display/modes/dashboard/source"
	"github.com/databeast/cyberhud/display/modes/modekit"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/tiercatalog"
)

func compactLandscapeLayout(data source.View, ctx style.StyleContext) (view style.ViewData) {
	layout := ctx.Layout(0)

	white := color.RGBA{255, 255, 255, 255}

	// Hostname and uptime first, then IP, WiFi and version in that order; rows
	// that do not fit are omitted from the bottom.
	allItems := []string{
		data.Hostname,
		data.Uptime,
		data.IPAddress,
		data.WifiSSID,
		data.Version,
	}

	maxRows := layout.MaxVisibleRows(ctx.Metrics(tiercatalog.TierNormal))
	if maxRows <= 0 {
		return style.ViewData{}
	}
	if len(allItems) > maxRows {
		allItems = allItems[:maxRows]
	}

	// All rows: TierNormal + white.
	colors := make([]color.Color, len(allItems))
	tiers := make([]tiercatalog.Tier, len(allItems))
	for i := range allItems {
		colors[i] = white
		tiers[i] = tiercatalog.TierNormal
	}

	// Clip each row to the width.
	maxChars := layout.MaxChars(ctx.Metrics(tiercatalog.TierNormal))
	if maxChars > 0 {
		for i, item := range allItems {
			allItems[i] = ctx.Metrics(tiercatalog.TierNormal).Clip(item, layout.AvailableContentWidth())
		}
	}

	// Horizontal centering.
	offsets := make([]style.TTYX, len(allItems))
	for i, item := range allItems {
		offsets[i] = layout.CenterX(len([]rune(item)), ctx.Metrics(tiercatalog.TierNormal))
	}

	view.Text = style.TextBlock{Rows: modekit.PlacedRows(ctx, allItems, colors, tiers, offsets)}
	return view
}

func compactPorttraitLayout(data source.View, ctx style.StyleContext) (view style.ViewData) {
	layout := ctx.Layout(0)
	white := color.RGBA{255, 255, 255, 255}

	// Hostname and uptime first, then IP, WiFi and version in that order; rows
	// that do not fit are omitted from the bottom.
	allItems := []string{
		data.Hostname,
		data.Uptime,
		data.IPAddress,
		data.WifiSSID,
		data.Version,
	}

	maxRows := layout.MaxVisibleRows(ctx.Metrics(tiercatalog.TierNormal))
	if maxRows <= 0 {
		return style.ViewData{}
	}
	if len(allItems) > maxRows {
		allItems = allItems[:maxRows]
	}

	// All rows: TierNormal + white.
	colors := make([]color.Color, len(allItems))
	tiers := make([]tiercatalog.Tier, len(allItems))
	for i := range allItems {
		colors[i] = white
		tiers[i] = tiercatalog.TierNormal
	}

	// Clip each row to the width.
	maxChars := layout.MaxChars(ctx.Metrics(tiercatalog.TierNormal))
	if maxChars > 0 {
		for i, item := range allItems {
			allItems[i] = ctx.Metrics(tiercatalog.TierNormal).Clip(item, layout.AvailableContentWidth())
		}
	}

	// Horizontal centering.
	offsets := make([]style.TTYX, len(allItems))
	for i, item := range allItems {
		offsets[i] = layout.CenterX(len([]rune(item)), ctx.Metrics(tiercatalog.TierNormal))
	}

	view.Text = style.TextBlock{Rows: modekit.PlacedRows(ctx, allItems, colors, tiers, offsets)}
	return view
}

// The four builders below are what the core.go switch dispatches to per
// capability. They are thin wrappers over buildAdaptive (see adaptive.go): mono
// and grayscale render without explicit colors; color and color-fast colorize
// the health row by severity. The size- and priority-aware layout logic lives
// in buildAdaptive, shared by all six capability classes.

func buildMonoSkeleton(data source.DashboardContent, ctx style.StyleContext) style.ViewData {
	return buildAdaptive(data, ctx, false)
}

func buildGrayscaleDashboard(data source.DashboardContent, ctx style.StyleContext) style.ViewData {
	return buildAdaptive(data, ctx, false)
}

func buildColorSkeleton(data source.DashboardContent, ctx style.StyleContext) style.ViewData {
	return buildAdaptive(data, ctx, true)
}

func buildColorFastSkeleton(data source.DashboardContent, ctx style.StyleContext) style.ViewData {
	return buildAdaptive(data, ctx, true)
}
