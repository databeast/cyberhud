package attract_slogans

import (
	"time"

	"github.com/databeast/cyberhud/display/modes/attract_slogans/source"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
)

// modeID is the mode's registry, catalog and command name.
const modeID = "attract_slogans"

// BuildView returns the view with no frame instant: the settled first slogan.
func BuildView(hints textlayout.TextHints) style.ViewData {
	return buildViewAt(hints, time.Time{}, &animator{})
}

// buildViewAt resolves the frame at now and hands it to the style.
func buildViewAt(hints textlayout.TextHints, now time.Time, a *animator) style.ViewData {
	v := resolveView(hints, now, a, GetPolicy())
	res := style.ResolveStyle(slogansRegistry, hints, modeID, "")
	return res.Finish(res.Style.Build(v, res.Context(hints).WithFrameTime(now)))
}

// resolveView is the mode logic: the show's frame at now, with the policy's
// palette and effect switches.
func resolveView(hints textlayout.TextHints, now time.Time, a *animator, p source.Policy) source.View {
	return source.View{
		Frame: a.frame(now, frameOpts{
			Animate: style.IsFastPanel(hints),
			Policy:  p,
			Slogans: slogans(p),
		}),
		Palette: p.Palette,
		Effects: p.Effects,
	}
}
