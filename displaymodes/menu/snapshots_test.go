package menu_test

import (
	"testing"

	"github.com/databeast/cyberhud/display/action"
	"github.com/databeast/cyberhud/display/catalog"
	"github.com/databeast/cyberhud/display/surface/textlayout"
	"github.com/databeast/cyberhud/displaymodes/menu"
	"github.com/databeast/cyberhud/displaymodes/menu/source"
	"github.com/databeast/cyberhud/internal/snapshot"

	// The menu lists the registered modes, so its snapshots register every
	// built-in mode, as the daemon does.
	_ "github.com/databeast/cyberhud/displaymodes/all"
)

// TestMenuSubstylePins guards the snapshot tests: pinning a style's sub-style
// on its own panel must draw that style.
func TestMenuSubstylePins(t *testing.T) {
	t.Cleanup(func() { menu.SetPolicy(menu.DefaultPolicy()) })
	snapshot.AssertPins(t, snapshot.FromStyles(menu.MenuRegistryEnumerate()), func(h textlayout.TextHints, sub string) string {
		menu.SetPolicy(menu.Policy{Substyle: sub})
		return menu.BuildView(h).StyleReport.Name
	})
}

// listed are the modes the snapshot region allows: every registered mode, as
// on a region with no mode restriction.
func listed() []string { return catalog.IDs() }

// framesPerPress paces the GIF: two presses a second at 33 ms frames.
const framesPerPress = 15

// browseSteps caps how far the GIF scrolls, so it stays short with every
// mode listed: far enough to scroll the list past the first window.
const browseSteps = 12

// browseGIF records someone browsing the menu on the named style: the
// selection steps down browseSteps entries (or to the last), one press each
// framesPerPress frames, and back up to the top.
func browseGIF(name string) snapshot.GIFSpec {
	n := min(len(source.Entries(listed())), browseSteps+1)
	var presses []action.ID
	for i := 1; i < n; i++ {
		presses = append(presses, "next_row")
	}
	for i := 1; i < n; i++ {
		presses = append(presses, "prev_row")
	}
	p := menu.DefaultPolicy()
	p.Substyle = ""
	return snapshot.GIFSpec{Style: name, Options: []snapshot.SnapshotOption{
		snapshot.WithAvailModes(listed()...),
		snapshot.WithFrameCount(framesPerPress * (len(presses) + 2)),
		snapshot.WithPreRender(func() { menu.SetPolicy(p) }),
		snapshot.WithActions(func(frame int) []action.ID {
			if i := frame/framesPerPress - 1; frame%framesPerPress == 0 && i >= 0 && i < len(presses) {
				return []action.ID{presses[i]}
			}
			return nil
		}),
	}}
}

// snapshotMode is menu's snapshots: every style on its own panel, and
// browsing on the square median panel as a GIF.
func snapshotMode() snapshot.Mode {
	return snapshot.Mode{
		ID:     "menu",
		Styles: snapshot.FromStyles(menu.MenuRegistryEnumerate()),
		Reset:  func() { menu.SetPolicy(menu.DefaultPolicy()) },
		Prepare: func(s snapshot.StyleInfo) func() {
			p := menu.DefaultPolicy()
			p.Substyle = s.Substyle
			return func() { menu.SetPolicy(p) }
		},
		Options: func(snapshot.StyleInfo) []snapshot.SnapshotOption {
			return []snapshot.SnapshotOption{snapshot.WithAvailModes(listed()...)}
		},
		GIFs: []snapshot.GIFSpec{browseGIF("color-fast-240x240")},
	}
}

func TestSnapshotsPNG(t *testing.T) { snapshot.Run(t, snapshotMode()) }
func TestSnapshotsGIF(t *testing.T) { snapshot.RunGIFs(t, snapshotMode()) }
