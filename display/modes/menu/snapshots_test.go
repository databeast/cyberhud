package menu_test

import (
	"testing"

	"github.com/databeast/cyberhud/display/modeapi"
	"github.com/databeast/cyberhud/display/modes/menu"
	"github.com/databeast/cyberhud/display/surface/textlayout"
	"github.com/databeast/cyberhud/internal/snapshot"
)

// TestMenuSubstylePins guards the snapshot tests: pinning a style's sub-style
// on its own panel must draw that style.
func TestMenuSubstylePins(t *testing.T) {
	t.Cleanup(func() { menu.SetPolicy(menu.DefaultPolicy()) })
	snapshot.AssertPins(t, snapshot.FromStyles(menu.MenuRegistryEnumerate()), func(h textlayout.TextHints, sub string) string {
		menu.SetPolicy(menu.Policy{Substyle: sub})
		return menu.BuildView(h, nil).StyleReport.Name
	})
}

// framesPerPress paces the GIF: two presses a second at 33 ms frames.
const framesPerPress = 15

// browseGIF records someone browsing the menu on the named style: the
// selection steps down through every entry, one press each framesPerPress
// frames, and back up to the top.
func browseGIF(name string) snapshot.GIFSpec {
	n := len(menu.Items())
	var presses []modeapi.Action
	for i := 1; i < n; i++ {
		presses = append(presses, modeapi.Down)
	}
	for i := 1; i < n; i++ {
		presses = append(presses, modeapi.Up)
	}
	p := menu.DefaultPolicy()
	p.Substyle = ""
	return snapshot.GIFSpec{Style: name, Options: []snapshot.SnapshotOption{
		snapshot.WithFrameCount(framesPerPress * (len(presses) + 2)),
		snapshot.WithPreRender(func() { menu.SetPolicy(p) }),
		snapshot.WithActions(func(frame int) []modeapi.Action {
			if i := frame/framesPerPress - 1; frame%framesPerPress == 0 && i >= 0 && i < len(presses) {
				return []modeapi.Action{presses[i]}
			}
			return nil
		}),
	}}
}

// snapshotStyles is every menu style at its own size, and a style that
// declares no size (the named "plain") on a 240x320 panel.
func snapshotStyles() []snapshot.StyleInfo {
	var out []snapshot.StyleInfo
	for _, s := range menu.MenuRegistryEnumerate() {
		id, reqs := s.ID(), s.Requirements()
		w, h := reqs.MinWidth, reqs.MinHeight
		if w == 0 {
			w = 240
		}
		if h == 0 {
			h = 320
		}
		out = append(out, snapshot.StyleInfo{Name: id.Name(), Substyle: id.Substyle(), Width: w, Height: h, Capability: reqs.Capability})
	}
	return out
}

// snapshotMode is menu's snapshots: every style with its sub-style pinned,
// and browsing on the square median panel as a GIF.
func snapshotMode() snapshot.Mode {
	return snapshot.Mode{
		ID:     "menu",
		Styles: snapshotStyles(),
		Reset:  func() { menu.SetPolicy(menu.DefaultPolicy()) },
		Prepare: func(s snapshot.StyleInfo) func() {
			p := menu.DefaultPolicy()
			p.Substyle = s.Substyle
			return func() { menu.SetPolicy(p) }
		},
		GIFs: []snapshot.GIFSpec{browseGIF("color-fast-240x240")},
	}
}

func TestSnapshotsPNG(t *testing.T) { snapshot.Run(t, snapshotMode()) }

func TestSnapshotsGIF(t *testing.T) { snapshot.RunGIFs(t, snapshotMode()) }
