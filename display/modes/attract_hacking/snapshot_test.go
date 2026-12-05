package attract_hacking

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/databeast/cyberhud/display/modes/attract_hacking/scenes"
	"github.com/databeast/cyberhud/display/modes/attract_hacking/source"
	"github.com/databeast/cyberhud/display/modes/testsnapshot"
	"github.com/databeast/cyberhud/display/style"
)

// snapshotOutputDir is where snapshot PNGs and GIFs are written.
var snapshotOutputDir = filepath.Join("snapshots")

func categoryFromCapability(cap style.Capability) testsnapshot.DisplayCategory {
	switch cap {
	case style.MonoSlow:
		return testsnapshot.CategoryEink
	case style.MonoFast:
		return testsnapshot.CategoryMono
	case style.GrayscaleSlow, style.GrayscaleFast:
		return testsnapshot.CategoryGrayscale
	default:
		return testsnapshot.CategoryColor
	}
}

// stillDwell is the shortest scene, so a still lands mid-scene in few frames.
const stillDwell = 6

// stillFrames and stillInterval land the stills about four seconds into the
// first scene: past its entrance and near its poster moment.
const (
	stillFrames   = 21
	stillInterval = 200 * time.Millisecond
)

func stillPolicy(styleName string) func() {
	return func() {
		pol := DefaultPolicy()
		pol.Style = styleName
		pol.Dwell = stillDwell
		// No glitch while the still is taken: a burst could land on it.
		pol.Effects.NoGlitch = true
		SetPolicy(pol)
	}
}

// TestHackingPNGSnapshots renders one still per registered style through the
// production pipeline into snapshots/. The styles take the scenes in turn, so
// every scene is seen on a spread of panels.
func TestHackingPNGSnapshots(t *testing.T) {
	styles := hackingRegistry.Enumerate()
	if len(styles) == 0 {
		t.Fatal("hackingRegistry contains zero styles")
	}
	if err := os.RemoveAll(snapshotOutputDir); err != nil {
		t.Fatalf("clean snapshot dir: %v", err)
	}
	if err := os.MkdirAll(snapshotOutputDir, 0o755); err != nil {
		t.Fatalf("create snapshot dir: %v", err)
	}
	t.Cleanup(func() {
		SetScenesForTest(nil)
		SetPolicy(DefaultPolicy())
	})
	all := scenes.All()
	for i, s := range styles {
		s, scene := s, all[i%len(all)].ID
		t.Run(s.Name(), func(t *testing.T) {
			reqs := s.Requirements()
			path := testsnapshot.RenderSnapshot(t,
				testsnapshot.WithMode(modeID),
				testsnapshot.WithDimensions(reqs.MinWidth, reqs.MinHeight),
				testsnapshot.WithDisplayCategory(categoryFromCapability(reqs.Capability)),
				testsnapshot.WithOutputDir(snapshotOutputDir),
				testsnapshot.WithBasename(s.Name()),
				testsnapshot.WithReset(func() {
					SetPolicy(DefaultPolicy())
					SetScenesForTest([]string{scene})
				}),
				testsnapshot.WithPreRender(stillPolicy(s.Name())),
				testsnapshot.WithFrameCount(stillFrames),
				testsnapshot.WithFrameInterval(stillInterval),
			)
			testsnapshot.VerifyAll(t, path, reqs.MinWidth, reqs.MinHeight)
		})
	}
}

// sceneStyles are the panels each scene is shown on in the scene gallery: a
// big color panel, a mid grayscale one and a small mono OLED.
var sceneStyles = []string{"color-fast-480x320", "grayscale-fast-160x128", "mono-fast-128x64"}

// TestHackingSceneStills renders every scene on a few panels, so each can be
// judged on its own. It runs after the PNG test, which clears snapshots/.
func TestHackingSceneStills(t *testing.T) {
	dir := filepath.Join(snapshotOutputDir, "scenes")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("create scene dir: %v", err)
	}
	t.Cleanup(func() {
		SetScenesForTest(nil)
		SetPolicy(DefaultPolicy())
	})
	for _, sc := range scenes.All() {
		for _, name := range sceneStyles {
			sc, name := sc, name
			s := hackingRegistry.Lookup(name)
			if s == nil {
				continue
			}
			t.Run(sc.ID+"/"+name, func(t *testing.T) {
				reqs := s.Requirements()
				testsnapshot.RenderSnapshot(t,
					testsnapshot.WithMode(modeID),
					testsnapshot.WithDimensions(reqs.MinWidth, reqs.MinHeight),
					testsnapshot.WithDisplayCategory(categoryFromCapability(reqs.Capability)),
					testsnapshot.WithOutputDir(dir),
					testsnapshot.WithBasename(sc.ID+"-"+name),
					testsnapshot.WithReset(func() {
						SetPolicy(DefaultPolicy())
						SetScenesForTest([]string{sc.ID})
					}),
					testsnapshot.WithPreRender(stillPolicy(name)),
					testsnapshot.WithFrameCount(stillFrames),
					testsnapshot.WithFrameInterval(stillInterval),
				)
			})
		}
	}
}

// TestHackingSceneGIFs records each scene's full run, entrance to exit, as its
// own GIF on a 240x240 color panel, into snapshots/scenes/.
func TestHackingSceneGIFs(t *testing.T) {
	dir := filepath.Join(snapshotOutputDir, "scenes")
	t.Cleanup(func() {
		SetScenesForTest(nil)
		SetPolicy(DefaultPolicy())
	})
	const (
		interval = 50 * time.Millisecond
		dwell    = 12
		panel    = "color-fast-240x240"
	)
	frames := int((dwell*time.Second + 2*time.Second) / interval)
	for _, sc := range scenes.All() {
		sc := sc
		testsnapshot.RenderGIFSet(t, modeID, dir,
			[]testsnapshot.GIFStyle{{Name: panel, Width: 240, Height: 240}},
			testsnapshot.WithBasename(sc.ID),
			testsnapshot.WithFrameCount(frames),
			testsnapshot.WithFrameInterval(interval),
			testsnapshot.WithReset(func() { SetScenesForTest([]string{sc.ID}) }),
			testsnapshot.WithPreRender(func() {
				p := DefaultPolicy()
				p.Style = panel
				p.Dwell = dwell
				SetPolicy(p)
			}),
		)
	}
}

// TestHackingGIFSnapshots records the show: every scene in turn at the
// shortest dwell. It runs after the PNG test, which clears snapshots/.
func TestHackingGIFSnapshots(t *testing.T) {
	t.Cleanup(func() {
		SetScenesForTest(nil)
		SetPolicy(DefaultPolicy())
	})
	const interval = 100 * time.Millisecond
	frames := int(30 * time.Second / interval)
	for _, s := range testsnapshot.SelectGIFStyles(hackingRegistry.Enumerate(), testsnapshot.StandardGIFStyles...) {
		s := s
		testsnapshot.RenderGIFSet(t, modeID, snapshotOutputDir,
			[]testsnapshot.GIFStyle{s},
			testsnapshot.WithFrameCount(frames),
			testsnapshot.WithFrameInterval(interval),
			testsnapshot.WithReset(func() { SetScenesForTest(nil) }),
			testsnapshot.WithPreRender(func() {
				p := DefaultPolicy()
				p.Style = s.Name
				p.Dwell = source.MinDwell
				SetPolicy(p)
			}),
		)
	}
}
