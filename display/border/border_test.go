package border

import (
	"image/color"
	"testing"

	"github.com/databeast/cyberhud/display/decorations"
	"github.com/databeast/cyberhud/display/widgets"
)

// The layered resolution, auto, persistence, and validation machinery is
// tested once, in package decorations. These tests cover what is the border's
// own: its key table and how settings become a frame.

var panel = decorations.Panel{Width: 240, Height: 240, Fast: true}

func TestTickFloorOnlyWhileTheBorderAnimates(t *testing.T) {
	const mode = "border-test-tickfloor"
	t.Cleanup(func() { Decoration.Clear(mode) })
	if got := TickFloor(mode, true); got != 0 {
		t.Errorf("border off: floor %v, want none", got)
	}
	Decoration.Set(mode, string(KeyEnabled), "true")
	if got := TickFloor(mode, true); got != 0 {
		t.Errorf("still border: floor %v, want none", got)
	}
	Decoration.Set(mode, string(KeyAnimation), "pulse")
	if got := TickFloor(mode, true); got != frameTick {
		t.Errorf("pulsing border: floor %v, want %v", got, frameTick)
	}
	if got := TickFloor(mode, false); got != 0 {
		t.Errorf("pulsing border on a slow panel: floor %v, want none", got)
	}
}

func TestEveryBorderKeyResolvesAndRoundTrips(t *testing.T) {
	const mode, other = "border-test-roundtrip", "border-test-restored"
	t.Cleanup(func() { Decoration.Clear(mode); Decoration.Clear(other) })

	values := map[decorations.Key]string{
		KeyEnabled:   "true",
		KeyLayer:     "foreground",
		KeyTheme:     "hex",
		KeyColor:     "amber",
		KeyGradient:  "amber,red",
		KeyGlow:      "6",
		KeyInner:     "true",
		KeyAccents:   "true",
		KeyNotches:   "12",
		KeyAnimation: "scan",
	}
	if len(values) != len(Decoration.Keys()) {
		t.Fatalf("test covers %d keys, table has %d", len(values), len(Decoration.Keys()))
	}
	for k, v := range values {
		if reason := Decoration.Validate(string(k), v); reason != "" {
			t.Fatalf("%s=%s rejected: %s", k, v, reason)
		}
		Decoration.Set(mode, string(k), v)
	}

	s := Resolve(mode, nil, panel)
	want := Settings{
		Enabled: true, Layer: Foreground, Theme: "hex", Color: "amber",
		Gradient: []decorations.ColorName{"amber", "red"}, Glow: 6, Inner: true,
		Accents: true, Notches: 12, Animation: AnimScan,
	}
	if s.Fingerprint() != want.Fingerprint() {
		t.Errorf("resolved\n%s\nwant\n%s", s.Fingerprint(), want.Fingerprint())
	}

	wire := map[string]interface{}{}
	for k, v := range Decoration.Snapshot(mode) {
		wire[k] = v
	}
	if _, err := Decoration.Restore(other, wire); err != nil {
		t.Fatalf("restore: %v", err)
	}
	if Resolve(other, nil, panel).Fingerprint() != s.Fingerprint() {
		t.Error("restored settings differ")
	}
}

func TestStyleHelpersTurnTheFrameOn(t *testing.T) {
	s := Resolve("border-test-helpers", On("rounded").For(Name), panel)
	if !s.Enabled || s.Theme != "rounded" {
		t.Errorf("On: %+v", s)
	}
	s = Resolve("border-test-helpers", OnInAccent("sharp").For(Name), panel)
	if !s.Enabled || s.Color != decorations.Accent {
		t.Errorf("OnInAccent: %+v", s)
	}
}

func TestInsetReflectsTheRing(t *testing.T) {
	if (Settings{}).Inset() != 0 {
		t.Error("no border, no inset")
	}
	if (Settings{Enabled: true}).Inset() != 8 {
		t.Error("one ring is 8px")
	}
	if (Settings{Enabled: true, Inner: true}).Inset() != 20 {
		t.Error("inner ring adds its offset and its own ring")
	}
}

func TestDecoratorPlacesTheBorderAtTheReservedDepths(t *testing.T) {
	var d Decorator
	s := globalDefault()
	s.Enabled = true

	bg := d.Sprite(s, panel, color.RGBA{}, 0)
	if bg == nil || bg.Layer() != widgets.LayerBorderBack {
		t.Fatalf("background border: %+v", bg)
	}
	style := []widgets.Sprite{{Label: "a", Z: -5}, {Label: "b", Z: 3}}
	if got := Place(style, bg); len(got) != 3 || got[0].Label != "border" {
		t.Errorf("background border should come first: %v", labels(got))
	}

	s.Layer = Foreground
	fg := d.Sprite(s, panel, color.RGBA{}, 0)
	if fg == nil || fg.Layer() != widgets.LayerBorderFront {
		t.Fatalf("foreground border: %+v", fg)
	}
	if got := Place(style, fg); got[len(got)-1].Label != "border" {
		t.Errorf("foreground border should come last: %v", labels(got))
	}

	s.Enabled = false
	if d.Sprite(s, panel, color.RGBA{}, 0) != nil {
		t.Error("a disabled border draws nothing")
	}
	if got := Place(style, nil); len(got) != len(style) {
		t.Error("no border leaves the sprites unchanged")
	}
}

func TestDecoratorAnimatesOnlyOnFastPanels(t *testing.T) {
	s := globalDefault()
	s.Enabled = true
	s.Animation = AnimReveal

	if !frameConfig(s, panel, color.RGBA{}).SegmentReveal {
		t.Error("fast panels animate")
	}
	if frameConfig(s, decorations.Panel{Width: 240, Height: 240}, color.RGBA{}).SegmentReveal {
		t.Error("slow panels show the frame still")
	}
}

func TestMonoPanelsDrawPlainWhite(t *testing.T) {
	s := globalDefault()
	s.Enabled = true
	s.Color = decorations.Accent
	s.Gradient = []decorations.ColorName{"amber", "red"}
	s.Glow = 4
	cfg := frameConfig(s, decorations.Panel{Width: 128, Height: 64, Mono: true, Fast: true}, color.RGBA{R: 255, A: 255})
	if cfg.ColorTint != white || len(cfg.GradientStops) != 0 || cfg.GlowRadius != 0 {
		t.Errorf("mono frame should be plain white: %+v", cfg)
	}
}

func labels(s []widgets.Sprite) []string {
	out := make([]string, len(s))
	for i := range s {
		out[i] = s[i].Label
	}
	return out
}
