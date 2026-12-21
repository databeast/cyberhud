package pager

import (
	"time"

	"github.com/databeast/cyberhud/display/modes/modekit"
	"github.com/databeast/cyberhud/display/modes/pager/source"
	"github.com/databeast/cyberhud/display/modes/pager/styles"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
)

// buildView produces the pager's frame for one render pass.
//
// This is where all pager logic lives. It reads policy, classifies the panel,
// advances the scroll or page animation against the frame clock, snapshots the
// buffer, and resolves the visible window — then bakes that settled result into
// a source.PagerSnapshot and dispatches through the registry exactly like clock
// and thermal. The resolved style only places the frame; it sees no clock, no
// animation state, no buffer.
//
// The style s is resolved by the instance before this call, because its
// sub-style decides which animation state the instance installs. elapsed is the
// time since the previous pass, capped for scrolling. Both are threaded in from
// the instance, so this function stays a pure translation of (policy, hints,
// style, elapsed) into a frame.
func buildView(hints textlayout.TextHints, pol source.Policy, res style.Resolved[source.PagerSnapshot], elapsed time.Duration, anim instanceAnim) style.ViewData {
	ctx := res.Context(hints)

	// No source configured → neutral status, no style dispatch.
	if pol.Source == "" {
		return modekit.Message(ctx, "[pager] no source")
	}
	layout := source.ComputeLayout(ctx)
	sc := source.ClassifySurface(hints)
	// The typer and smooth sub-styles lay text out inside the padded content
	// area, so their window is measured against it rather than the full panel.
	if !sc.IsSlow() && (anim.typer != nil || anim.smooth != nil) && layout.GlyphAdvance > 0 && layout.RowHeight > 0 {
		bridge := ctx.Layout(source.PagerPaddingPct)
		layout.VisibleColumns = bridge.AvailableContentWidth() / layout.GlyphAdvance
		layout.VisibleRows = bridge.AvailableContentHeight() / layout.RowHeight
	}

	// Resolve this pass's frame: advance the active animation and select the
	// visible lines. The snapshot that comes back is fully settled.
	snap := resolveFrame(sc, layout, pol, elapsed, anim)
	snap.Presentation = styles.PresentationOf(res.Style)

	// The style places the frame; which plane it commits to follows from
	// snap.IsSlow.
	return res.Finish(res.Style.Build(snap, ctx))
}

// resolveStyle picks the pager style for a panel through the registry:
// configured → alias → fitness.
func resolveStyle(hints textlayout.TextHints, pol source.Policy) style.Resolved[source.PagerSnapshot] {
	return style.ResolveStyle(pagerRegistry, hints, "pager", pol.Substyle)
}

// resolveFrame advances the active scroll or page animation by elapsed and
// returns the settled frame for this pass. The scroll path adapts velocity to
// the backlog then advances the pixel offset; the page path ticks the fade state
// machine. Both select and truncate the visible lines against the layout so the
// style receives a ready-to-place window.
func resolveFrame(sc source.SurfaceClass, layout source.Layout, pol source.Policy, elapsed time.Duration, anim instanceAnim) source.PagerSnapshot {
	base := source.PagerSnapshot{
		IsSlow:         sc.IsSlow(),
		RowHeight:      layout.RowHeight,
		VisibleColumns: layout.VisibleColumns,
	}

	if layout.VisibleRows <= 0 || layout.VisibleColumns <= 0 {
		return base
	}

	_, buf, scroll, page := source.ActiveStateSnapshot()
	if buf == nil {
		return base
	}
	if sc.IsSlow() {
		lines, firstLine := buf.SnapshotWithPosition()
		if page == nil {
			return base
		}
		if elapsed > 0 {
			page.Tick(elapsed, lines, firstLine, layout.VisibleRows, pol.FadeOut, pol.FadeIn, pol.MaxWait)
		}
		base.Lines = source.PageFrame(page, layout)
		base.Phase = page.Phase()
		base.Fade = page.Fade()
		return base
	}

	if typer := anim.typer; typer != nil {
		lines, breaks, partial, firstLine := buf.SnapshotForTyper()
		typer.Advance(elapsed, pol.TypeSpeed, lines, breaks, partial, firstLine, layout.VisibleRows, layout.VisibleColumns)
		base.Lines = typer.Frame(layout.VisibleRows)
		return base
	}

	if smooth := anim.smooth; smooth != nil {
		lines := buf.Snapshot()
		smooth.SetTarget(len(lines), layout.VisibleRows, pol.ScrollSpeed)
		smooth.Advance(elapsed.Seconds())
		base.Lines, base.OffsetY = source.SmoothFrame(smooth, lines, layout)
		return base
	}

	if scroll == nil {
		return base
	}
	lines := buf.Snapshot()
	scroll.AdaptVelocity(len(lines), layout.VisibleRows)
	if elapsed > 0 {
		scroll.Advance(elapsed.Seconds(), layout.RowHeight)
	}
	visible, offsetY := source.ScrollFrame(scroll, lines, layout)
	base.Lines = visible
	base.OffsetY = offsetY
	return base
}

// instanceAnim is the animation state the mode instance owns (as opposed to
// the scroll/page state held in source), passed to the render path. At most
// one field is set, matching the resolved sub-style.
type instanceAnim struct {
	typer  *source.TyperState
	smooth *source.SmoothScrollState
}
