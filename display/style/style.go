// Package style defines the shared contract for display mode visual variants.
// This package has zero dependencies on any mode-specific packages.
package style

import (
	sharedcolor "github.com/databeast/cyberhud/display/style/color"
	"github.com/databeast/cyberhud/display/style/layout"
	"github.com/databeast/cyberhud/display/widgets"
)

// TTYX and TTYY are re-exported from the layout package so styles (which all
// import this package) can name TTY-block coordinates without a second import.
// See layout.TTYX/TTYY for the coordinate-space contract.
type TTYX = layout.TTYX
type TTYY = layout.TTYY

// StyleReport carries metadata about which style was resolved during BuildView.
// Zero value means "no style resolution occurred" (mode has no style registry).
type StyleReport struct {
	Name   string // Resolved style name (e.g., "color-fast-240x320")
	Reason string // "substyle", "alias" or "fitness"

	// Capability-utilization fields (lever 2). These make the gap between what the
	// panel can show and what the chosen style actually uses observable at runtime
	// — the number the fitness scorer previously computed and discarded. They are
	// populated by ResolveStyle; a hand-built report (some attract modes) leaves
	// them at the HasCapInfo=false zero value, meaning "gap unknown".
	HasCapInfo bool       // true when the cap fields below are meaningful
	PanelCap   Capability // the panel's advertised capability
	StyleCap   Capability // the chosen style's required capability

	// Pins are the reasons the view's rows use fonts pinned past the tier
	// lookup (display/style/fontpin), so every such font is accounted for.
	Pins []string
}

// CapGap is the number of capability tiers the chosen style sits below the
// panel. 0 means the style uses the panel's full tier; a positive value is wasted
// capability (e.g. a color panel running a mono style reports 4 or 5). Returns 0
// when no capability info is present.
func (r StyleReport) CapGap() int {
	if !r.HasCapInfo {
		return 0
	}
	gap := int(r.PanelCap) - int(r.StyleCap)
	if gap < 0 {
		return 0
	}
	return gap
}

// ViewData is the rendering output produced by a Style's Build method.
//
// # The layout contract
//
// A style owns layout. The renderer owns drawing. ViewData is the whole of the
// interface between them, so any geometry the renderer needs must be carried here.
//
// This is not a stylistic preference; it is the lesson of a specific class of bug
// that recurred in this codebase. The style solves row layout once, against the
// real per-row font metrics, via [layout.LayoutCalculator.LayoutRows]. Whenever a
// field of that solution was omitted from ViewData, the renderer re-derived it from
// whatever it had to hand — a single global row height, its own LayoutBridge, its
// own padding assumption — and that derivation disagreed with the OffsetY the style
// had already centred the block with. The symptoms were text of the wrong size,
// rows touching each other, and blocks that were neither centred nor clipped
// correctly.
//
// So: when adding a field to RowsResult, add it here and consume it in the
// renderer. When writing a renderer, read geometry from ViewData; do not
// recompute it.
type ViewData struct {
	// Text is the view's laid-out rows (see StyleContext.LayoutRows), which
	// the renderer draws exactly as they are.
	Text TextBlock

	// Cursor is the highlighted row, set by a mode whose action handler moves a
	// selection in response to navigation input. The zero value means "no
	// selection", so a view that never touches the field is a plain block with no
	// highlight. Only genuine navigable lists (menu, gpio, gpio-control) set it,
	// via CursorAt. See IsNavigable for how this field (with TopRow) selects the
	// render path.
	Cursor Cursor

	// TopRow is the index of the first visible row when a navigable list has
	// scrolled. Zero (the top) for every non-scrolling view. With Cursor it
	// defines whether the view is a list — see IsNavigable.
	TopRow int

	Sprites     []widgets.Sprite
	StyleReport StyleReport // Style resolution metadata; zero value = no style dispatch.

	// Decor is the decorations (border frame, wallpaper) resolved with the
	// selected style, set by Resolved.Finish, so the renderer draws exactly
	// the decorations the style was built with. Styles do not set it; they
	// declare their defaults in their Params. Nil, for a view built without a
	// style, has the renderer resolve the mode's own decorations.
	Decor *Decor

	// Accent is the color a decoration draws in when its color key is set to
	// accent (border_color=accent, wallpaper_color=accent). A style sets it to
	// its resolved accent with sharedcolor.AccentOf; no accent draws white.
	// Each decoration has its own color key, so decorations share this color
	// only when both ask for it.
	Accent sharedcolor.Accent
}

// Cursor is a selected row index biased by one so that its zero value means
// "no selection". A bare int cannot express that: 0 is a valid row, so a view
// that omitted the field would highlight row 0 (and, on a monochrome panel, draw
// that row invisibly). Build one with CursorAt; read it with Row.
type Cursor int

// CursorAt returns a Cursor selecting row. A negative row yields no selection.
func CursorAt(row int) Cursor {
	if row < 0 {
		return 0
	}
	return Cursor(row + 1)
}

// Active reports whether a row is selected.
func (c Cursor) Active() bool { return c > 0 }

// Row returns the selected row index, or -1 when nothing is selected.
func (c Cursor) Row() int { return int(c) - 1 }

// IsNavigable reports whether this view is a navigable list rather than a static
// block, which selects the renderer's draw path: a list is windowed from TopRow
// and draws a highlighted Cursor row; a block is a centered, non-scrolling frame.
//
// The distinction is derived, not declared. A view is a list exactly when it
// carries live navigation state — a selected row (Cursor.Active()) or a scroll offset
// (TopRow > 0) — and that state only ever changes when a mode's action handler
// responds to navigation input (see e.g. gpio's HandleAction advancing its
// cursor). A mode that does not handle navigation input never sets these fields,
// so they rest at their zero values and the view is a block. "Is this a
// list?" is therefore the same question as "does this mode participate in input
// navigation?", answered by the fields that input drives rather than by a
// separate flag a mode could set inconsistently with its own input behaviour.
//
// This replaced the former ViewData.Static bool, whose single reader was this
// render-path choice. Static conflated the list/block decision with refresh
// cadence (which is owned elsewhere: the TickRateResolver and driver-side frame
// dedup), and could silently disagree with a mode's input behaviour — a
// non-interactive mode emitting Static: false got list rendering it never wanted,
// which is how a status view ended up blank on monochrome panels.
func (v ViewData) IsNavigable() bool {
	return v.Cursor.Active() || v.TopRow > 0
}

// PlainText is a view of lines with no layout of their own: rows with no
// font, which the renderer fits and stacks. It is for views built without a
// style or a context (a mode's "no panel yet" fallback, a test pattern).
func PlainText(lines ...string) ViewData {
	rows := make([]Row, len(lines))
	for i, l := range lines {
		rows[i].Text = l
	}
	return ViewData{Text: TextBlock{Rows: rows}}
}
