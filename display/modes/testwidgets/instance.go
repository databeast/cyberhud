package testwidgets

import (
	"image"
	"time"

	"github.com/databeast/cyberhud/display/decorations"
	"github.com/databeast/cyberhud/display/modeapi"
	displaymodes "github.com/databeast/cyberhud/display/modes"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/widgets"
)

// maxTickElapsed caps one frame's animation advance, so a stalled frame does
// not make an animation jump.
const maxTickElapsed = 100 * time.Millisecond

// pinned, when non-empty, names the one entry every instance shows, full
// panel and without the name label. Snapshot tests set it to render each
// entry on its own; the live gallery leaves it empty and cycles.
var pinned string

func init() {
	displaymodes.RegisterFactory("testwidgets", newInstance)
}

// instance implements modeapi.ModeInstance for the testwidgets mode. It
// keeps the shown entry's widget alive across frames so animated widgets
// advance on the region clock.
type instance struct {
	displaymodes.Animation

	shownKey string // entry name + area the current demo was built for
	demo     demo
}

func newInstance(env modeapi.Env) modeapi.ModeInstance {
	return &instance{Animation: displaymodes.NewAnimation(env)}
}

func (i *instance) ID() string { return "testwidgets" }

func (i *instance) Activate() {} // testwidgets has no background work

func (i *instance) Deactivate() {} // testwidgets has no background work

func (i *instance) ActionHandler() modeapi.Handler { return Handler{} }

// selection returns the entry to show now and whether to label it.
func (i *instance) selection() (entry, bool) {
	if pinned != "" {
		if e, ok := findEntry(pinned); ok {
			return e, false
		}
	}
	return galleryEntry(i.Clock().Now()), true
}

func (i *instance) BuildView() style.ViewData {
	hints, ok := i.Hints()
	if !ok {
		vd := style.PlainText("error")
		vd.Text.Visible = 1
		vd.StyleReport = style.StyleReport{Name: "testwidgets", Reason: "builtin"}
		return vd
	}

	elapsed := i.Step(maxTickElapsed)
	e, withLabel := i.selection()
	face := resolveRefFace(hints)
	area := image.Rect(0, labelBand(face, withLabel), hints.PixelWidth, hints.PixelHeight)

	if key := e.name() + area.String(); key != i.shownKey || i.demo == nil {
		i.shownKey = key
		i.demo = e.build(demoEnv{size: area.Size(), face: face, mono: decorations.PanelFor(hints).Mono})
		elapsed = 0
	}

	label := ""
	if withLabel {
		label = e.widget + "/" + e.variant
	}
	img := composeFrame(hints, face, label, area, i.demo(elapsed))

	return style.ViewData{
		Sprites:     []widgets.Sprite{{Image: img, Label: "testwidgets"}},
		StyleReport: style.StyleReport{Name: "testwidgets", Reason: "builtin"},
	}
}
