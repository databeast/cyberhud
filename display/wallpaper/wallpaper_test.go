package wallpaper

import (
	"image/color"
	"testing"
	"time"

	"github.com/databeast/cyberhud/display/decorations"
	"github.com/databeast/cyberhud/display/widgets"
)

var (
	fast  = decorations.Panel{Width: 240, Height: 240, Fast: true}
	slow  = decorations.Panel{Width: 240, Height: 240}
	mono  = decorations.Panel{Width: 128, Height: 64, Mono: true, Fast: true}
	t0    = time.Date(2024, 1, 15, 12, 0, 0, 0, time.UTC)
	amber = decorations.ResolveColor("amber", color.RGBA{})
)

func with(t Type) Settings {
	s := globalDefault()
	s.Type = t
	return s
}

func TestEveryTypeDrawsAtTheWallpaperDepth(t *testing.T) {
	for _, name := range TypeNames() {
		if Type(name) == None {
			continue
		}
		sp := Sprites(with(Type(name)), fast, amber, t0)
		if len(sp) == 0 {
			t.Errorf("%s drew nothing", name)
			continue
		}
		for _, s := range sp {
			if s.Layer() != widgets.LayerWallpaper {
				t.Errorf("%s layer at Z %d, want the wallpaper layer", name, s.Z)
			}
		}
	}
	if Sprites(with(None), fast, amber, t0) != nil {
		t.Error("none draws nothing")
	}
}

func TestVirtualTypeCombinesItsRenders(t *testing.T) {
	if n := len(Sprites(with("grid-shimmer"), fast, amber, t0)); n != 2 {
		t.Errorf("grid-shimmer drew %d layers, want 2", n)
	}
	RegisterType("test-trio", gridLayer, gridLayer, gradientLayer)
	if n := len(Sprites(with("test-trio"), fast, amber, t0)); n != 3 {
		t.Errorf("a registered virtual type draws each render: %d", n)
	}
}

func TestShimmerNeverOnSlowPanels(t *testing.T) {
	if Sprites(with("shimmer"), slow, amber, t0) != nil {
		t.Error("a frozen noise field reads as dirt: no shimmer on slow panels")
	}
	if n := len(Sprites(with("grid-shimmer"), slow, amber, t0)); n != 1 {
		t.Errorf("grid-shimmer on a slow panel keeps only the grid, got %d layers", n)
	}
}

func frame(s widgets.Sprite) string { return string(s.Image.Pix) }

func TestAnimationFollowsPanelAndSetting(t *testing.T) {
	later := t0.Add(1500 * time.Millisecond)
	moving := func(p decorations.Panel, s Settings) bool {
		return frame(Sprites(s, p, amber, t0)[0]) != frame(Sprites(s, p, amber, later)[0])
	}
	if !moving(fast, with("grid")) {
		t.Error("the grid drifts on a fast panel")
	}
	if moving(slow, with("grid")) {
		t.Error("slow panels get the settled frame")
	}
	still := with("grid")
	still.Animate = false
	if moving(fast, still) {
		t.Error("wallpaper_animate=false holds the settled frame")
	}
	if !moving(fast, with("gradient")) {
		t.Error("the gradient breathes on a fast panel")
	}
}

func TestIntensityScalesTheLayer(t *testing.T) {
	alpha := func(pct int) uint8 {
		s := with("gradient")
		s.Intensity = pct
		img := Sprites(s, slow, amber, time.Time{})[0].Image
		return img.RGBAAt(120, 0).A
	}
	if full, half := alpha(100), alpha(50); full == 0 || half >= full {
		t.Errorf("intensity should scale alpha: 100%%=%d 50%%=%d", full, half)
	}
	if alpha(0) != 0 {
		t.Error("intensity 0 draws nothing visible")
	}
}

func TestGradientUsesItsColorsOrFadesTheWallpaperColor(t *testing.T) {
	s := with("gradient")
	s.Angle = 90 // left to right
	img := Sprites(s, slow, amber, time.Time{})[0].Image
	if l, r := img.RGBAAt(0, 100).A, img.RGBAAt(239, 100).A; l == 0 || r != 0 {
		t.Errorf("no colors set: the wallpaper color fades out (left %d, right %d)", l, r)
	}
	s.Gradient = []decorations.ColorName{"red", "green"}
	img = Sprites(s, slow, amber, time.Time{})[0].Image
	if l, r := img.RGBAAt(0, 100), img.RGBAAt(239, 100); l.R <= l.G || r.G <= r.R {
		t.Errorf("colors set: red to green, got %v .. %v", l, r)
	}
}

func TestMonoPanelsDrawBinaryWhite(t *testing.T) {
	for _, name := range []Type{"grid", "gradient"} {
		img := Sprites(with(name), mono, amber, t0)[0].Image
		for i := 0; i < len(img.Pix); i += 4 {
			if a := img.Pix[i+3]; a != 0 && (a != 255 || img.Pix[i] != 255) {
				t.Fatalf("%s on mono: pixel %v is not binary white", name, img.Pix[i:i+4])
			}
		}
	}
}

func TestKeysAndDefaults(t *testing.T) {
	const mode = "wallpaper-test-keys"
	t.Cleanup(func() { Decoration.Clear(mode) })
	if Resolve(mode, nil, fast).Active() {
		t.Error("no wallpaper unless something asks for one")
	}
	if !Resolve(mode, Use("grid").For(Name), fast).Active() {
		t.Error("a style default chooses a type")
	}
	if Decoration.Validate("wallpaper", "plaid") == "" {
		t.Error("unknown types are rejected")
	}
	for k, v := range map[string]string{
		"wallpaper": "gradient", "wallpaper_color": "red", "wallpaper_intensity": "150",
		"wallpaper_gradient": "amber,red", "wallpaper_gradient_style": "radial",
		"wallpaper_angle": "45", "wallpaper_animate": "false",
	} {
		if reason := Decoration.Validate(k, v); reason != "" {
			t.Fatalf("%s=%s rejected: %s", k, v, reason)
		}
		Decoration.Set(mode, k, v)
	}
	got := Resolve(mode, nil, fast)
	want := Settings{Type: "gradient", Color: "red", Intensity: 150,
		Gradient: []decorations.ColorName{"amber", "red"}, GradientStyle: Radial, Angle: 45}
	if got.Fingerprint() != want.Fingerprint() {
		t.Errorf("resolved\n%s\nwant\n%s", got.Fingerprint(), want.Fingerprint())
	}
}

func TestUseSetsTheTypeAsAStyleDefaultAndMerges(t *testing.T) {
	const mode = "wallpaper-test-use"
	t.Cleanup(func() { Decoration.Clear(mode) })
	d := decorations.Merge(Use("gradient"), decorations.Defaults{"other": decorations.Static(nil)})
	if d.For("other") == nil {
		t.Fatal("Merge dropped the other decoration's default")
	}
	got := Resolve(mode, d.For(Name), fast)
	if got.Type != "gradient" {
		t.Errorf("Use(gradient) resolved type %q", got.Type)
	}
	Decoration.Set(mode, "wallpaper", "grid")
	if got := Resolve(mode, d.For(Name), fast); got.Type != "grid" {
		t.Errorf("an explicit setting beats the style default: %q", got.Type)
	}
}

func TestPlacePutsTheWallpaperFirst(t *testing.T) {
	style := []widgets.Sprite{{Label: "a", Z: -1}}
	got := Place(style, Sprites(with("grid"), fast, amber, t0))
	if len(got) != 2 || got[0].Layer() != widgets.LayerWallpaper {
		t.Errorf("wallpaper should come first: %+v", got)
	}
	if len(Place(style, nil)) != 1 {
		t.Error("no wallpaper leaves the sprites unchanged")
	}
	var s widgets.Sprite
	if widgets.Framework(s, widgets.LayerWallpaper).Z >= widgets.Framework(s, widgets.LayerBorderBack).Z {
		t.Error("the wallpaper must sit beneath a background border")
	}
}
