package attract_cube

import (
	"bytes"
	"image"
	"strings"
	"testing"
	"time"

	"github.com/databeast/cyberhud/display/catalog"
	"github.com/databeast/cyberhud/display/modes/attract_geometric"
	kit "github.com/databeast/cyberhud/display/modes/attractkit"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
	"github.com/databeast/cyberhud/hardware/panelcap"
)

var t0 = time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)

func resetPolicy(t *testing.T) {
	t.Helper()
	t.Cleanup(func() { _ = SetPolicy(DefaultPolicy()) })
	_ = SetPolicy(DefaultPolicy())
}

// show is one region's view of the cube: the mode built for its panel at a
// moment, with its own animator, as an instance builds it.
type show struct {
	hints textlayout.TextHints
	a     kit.Animator
}

func (s *show) at(now time.Time) style.ViewData { return Mode.BuildView(s.hints, now, &s.a) }

// pix is the view's one sprite's pixels.
func pix(t *testing.T, v style.ViewData) []byte {
	t.Helper()
	if len(v.Sprites) != 1 || v.Sprites[0].Image == nil {
		t.Fatalf("view has %d sprites, want one", len(v.Sprites))
	}
	return v.Sprites[0].Image.Pix
}

// Every style is the one its own panel resolves, and draws one sprite the
// panel's size; every capability has styles.
func TestSurfaceStyles(t *testing.T) {
	counts := map[style.Capability]int{}
	for _, s := range cubeRegistry.Enumerate() {
		req := s.Requirements()
		counts[req.Capability]++
		hints := textlayout.TextHints{PixelWidth: req.MinWidth, PixelHeight: req.MinHeight, Capability: req.Capability}
		res := style.ResolveStyle(cubeRegistry, hints, "attract_cube", "")
		if res.Style.ID() != s.ID() {
			t.Errorf("%s resolves to %s", s.ID().Name(), res.Style.ID().Name())
		}
		sh := show{hints: hints}
		v := sh.at(t0.Add(4 * time.Second))
		if len(v.Sprites) != 1 || v.Sprites[0].Image.Bounds() != image.Rect(0, 0, req.MinWidth, req.MinHeight) {
			t.Fatalf("%s: wrong sprite geometry", s.ID().Name())
		}
	}
	for _, c := range []style.Capability{style.MonoSlow, style.MonoFast, style.GrayscaleSlow, style.GrayscaleFast, style.ColorSlow, style.ColorFast} {
		if counts[c] == 0 {
			t.Errorf("no styles for %s", c)
		}
	}
}

// A panel size with no style of its own still gets a picture its size.
func TestNonStandardDimensionsUsePanelCapabilities(t *testing.T) {
	for _, c := range []panelcap.Capability{panelcap.MonoSlow, panelcap.MonoFast, panelcap.GrayscaleSlow, panelcap.GrayscaleFast, panelcap.ColorSlow, panelcap.ColorFast} {
		sh := show{hints: textlayout.TextHints{PixelWidth: 75, PixelHeight: 55, Capability: c}}
		v := sh.at(t0)
		if len(v.Sprites) != 1 || v.Sprites[0].Image.Bounds() != image.Rect(0, 0, 75, 55) {
			t.Fatalf("capability %s: unexpected view %+v", c, v)
		}
	}
}

// The cube surface covers every panel the geometric attract mode does.
func TestSurfaceMatrixCoversExistingAttractModes(t *testing.T) {
	for _, s := range attract_geometric.Mode.Registry().Enumerate() {
		if cubeRegistry.Lookup(s.ID().Name()) == nil {
			t.Errorf("missing cube surface style %s", s.ID().Name())
		}
	}
}

// On a mono or grayscale panel the picture ignores base_color; on a fast one
// it moves, on a slow one it holds still.
func TestMonoAndGrayscaleCapabilities(t *testing.T) {
	for _, pair := range [][2]panelcap.Capability{
		{panelcap.MonoFast, panelcap.MonoSlow},
		{panelcap.GrayscaleFast, panelcap.GrayscaleSlow},
	} {
		resetPolicy(t)
		fast := show{hints: textlayout.TextHints{PixelWidth: 128, PixelHeight: 64, Capability: pair[0]}}
		first := pix(t, fast.at(t0))
		_ = SetPolicy(Policy{BaseColor: "#000000"})
		if !bytes.Equal(first, pix(t, fast.at(t0))) {
			t.Fatalf("%s rendering must not depend on base_color", pair[0])
		}
		if bytes.Equal(first, pix(t, fast.at(t0.Add(4*time.Second)))) {
			t.Fatalf("%s frame must advance", pair[0])
		}
		slow := show{hints: textlayout.TextHints{PixelWidth: 128, PixelHeight: 64, Capability: pair[1]}}
		still := pix(t, slow.at(t0))
		if !bytes.Equal(still, pix(t, slow.at(t0.Add(4*time.Second)))) {
			t.Fatalf("%s frame must remain static", pair[1])
		}
		_ = SetPolicy(Policy{BaseColor: "red"})
		if !bytes.Equal(still, pix(t, slow.at(t0))) {
			t.Fatalf("%s frame must ignore color changes", pair[1])
		}
	}
}

// On a color panel base_color colors the cube; a slow panel holds still.
func TestColorPanelCapabilities(t *testing.T) {
	resetPolicy(t)
	fast := show{hints: textlayout.TextHints{PixelWidth: 240, PixelHeight: 240, Capability: panelcap.ColorFast}}
	first := pix(t, fast.at(t0))
	current := pix(t, fast.at(t0.Add(time.Second)))
	if bytes.Equal(first, current) {
		t.Fatal("color-fast frame did not advance")
	}
	_ = SetPolicy(Policy{BaseColor: "red"})
	if bytes.Equal(current, pix(t, fast.at(t0.Add(time.Second)))) {
		t.Fatal("policy change did not affect the rendered sprite")
	}
	slow := show{hints: textlayout.TextHints{PixelWidth: 240, PixelHeight: 240, Capability: panelcap.ColorSlow}}
	still := pix(t, slow.at(t0))
	if !bytes.Equal(still, pix(t, slow.at(t0.Add(time.Second)))) {
		t.Fatal("slow color view must stay static")
	}
	_ = SetPolicy(Policy{BaseColor: "amber"})
	if bytes.Equal(still, pix(t, slow.at(t0))) {
		t.Fatal("slow color view did not reflect the policy change")
	}
}

func TestPolicyCommandAndPersistence(t *testing.T) {
	resetPolicy(t)
	cmd, ok := catalog.Command("attract_cube")
	if !ok {
		t.Fatal("attract_cube command not registered")
	}
	run := func(args ...string) string { return cmd.Run(args, catalog.CommandContext{}) }
	// cmdutil appends the framework's universal keys (wallpaper/border) after
	// the mode's own keys; only the mode's own keys are checked here.
	if got := run(); !strings.Contains(got, "base_color=cyan") || !strings.HasPrefix(got, "OK attract_cube") {
		t.Fatalf("query: %s", got)
	}
	for _, tt := range []struct{ input, want string }{
		{"base_color=AMBER", "amber"}, {"base_color=#Ab12CD", "#ab12cd"},
	} {
		if got := run(tt.input); !strings.HasPrefix(got, "OK ") {
			t.Fatalf("command %q: %s", tt.input, got)
		}
		if got := GetPolicy().BaseColor; got != tt.want {
			t.Fatalf("color = %q, want %q", got, tt.want)
		}
	}
	before := GetPolicy()
	if got := run("base_color=#oops"); !strings.HasPrefix(got, "ERR ") {
		t.Fatalf("invalid command: %s", got)
	}
	if GetPolicy() != before {
		t.Fatal("invalid command changed policy")
	}
	s := catalog.Snapshotter("attract_cube")
	if s == nil {
		t.Fatal("snapshotter not registered")
	}
	saved := s.SnapshotPolicy()
	_ = SetPolicy(DefaultPolicy())
	if err := s.RestorePolicy(saved); err != nil || GetPolicy() != before {
		t.Fatalf("restore: %v, policy %+v", err, GetPolicy())
	}
	// A saved value of the wrong kind, or one that does not parse, falls back
	// to the default rather than failing the restore (policykit's contract).
	for _, invalid := range []map[string]any{{"base_color": 5}, {"base_color": "#xyzxyz"}} {
		_ = SetPolicy(before)
		if err := s.RestorePolicy(invalid); err != nil {
			t.Fatalf("restore %v: %v", invalid, err)
		}
		if got := GetPolicy(); got != DefaultPolicy() {
			t.Fatalf("restore %v = %+v, want the default", invalid, got)
		}
	}
	if err := s.RestorePolicy(map[string]any{}); err != nil || GetPolicy() != DefaultPolicy() {
		t.Fatalf("empty restore did not use default: %v", err)
	}
}
