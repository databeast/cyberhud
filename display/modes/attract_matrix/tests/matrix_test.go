package tests

import (
	"bytes"
	"fmt"
	"image"
	"strings"
	"testing"
	"time"

	"github.com/databeast/cyberhud/display/catalog"
	"github.com/databeast/cyberhud/display/modes/attract_matrix"
	"github.com/databeast/cyberhud/display/modes/attract_matrix/source"
	kit "github.com/databeast/cyberhud/display/modes/attractkit"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
	"github.com/databeast/cyberhud/hardware/panelcap"
)

var t0 = time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)

func TestCatalogRegistration(t *testing.T) {
	def, ok := catalog.Describe("attract_matrix")
	if !ok {
		t.Fatal("catalog.Describe(\"attract_matrix\") returned false")
	}
	if def.ID != "attract_matrix" {
		t.Errorf("ID = %q, want \"attract_matrix\"", def.ID)
	}
	if def.Title != "Matrix" {
		t.Errorf("Title = %q, want \"Matrix\"", def.Title)
	}
	if def.Summary == "" {
		t.Error("Summary is empty")
	}
	if len(def.Summary) > 120 {
		t.Errorf("Summary too long (%d chars, max 120)", len(def.Summary))
	}
	if def.Order != 200 {
		t.Errorf("Order = %d, want 200", def.Order)
	}
}

func TestCatalogCommand(t *testing.T) {
	cmd, ok := catalog.Command("attract_matrix")
	if !ok {
		t.Fatal("catalog.Command(\"attract_matrix\") returned false")
	}
	if cmd.Verb != "attract_matrix" {
		t.Errorf("Verb = %q, want \"attract_matrix\"", cmd.Verb)
	}
	if cmd.Summary == "" {
		t.Error("Summary is empty")
	}
	if cmd.Usage == "" {
		t.Error("Usage is empty")
	}
	if cmd.Handle == nil {
		t.Error("Handle is nil")
	}
}

func TestCommandQuery(t *testing.T) {
	attract_matrix.SetPolicy(attract_matrix.DefaultPolicy())
	cmd, _ := catalog.Command("attract_matrix")
	result := cmd.Run(nil, catalog.CommandContext{})
	if !strings.HasPrefix(result, "OK attract_matrix") {
		t.Errorf("query = %q, want prefix \"OK attract_matrix\"", result)
	}
	for _, key := range []string{"min_speed", "max_speed", "trail_length", "density", "show_background"} {
		if !strings.Contains(result, key+"=") {
			t.Errorf("response missing key %q: %s", key, result)
		}
	}
}

func TestDefaultPolicy(t *testing.T) {
	want := attract_matrix.Policy{MinSpeed: 1.5, MaxSpeed: 6.0, TrailLength: 16, Density: 1.0}
	if p := attract_matrix.DefaultPolicy(); p != want {
		t.Errorf("DefaultPolicy() = %+v, want %+v", p, want)
	}
}

// rain is the mode's one sprite on a mono-fast w x h panel at now.
func rain(t *testing.T, a *kit.Animator, w, h int, now time.Time) *image.RGBA {
	t.Helper()
	hints := textlayout.TextHints{PixelWidth: w, PixelHeight: h, Capability: panelcap.MonoFast}
	vd := attract_matrix.Mode.BuildView(hints, now, a)
	if len(vd.Sprites) == 0 || vd.Sprites[0].Image == nil {
		t.Fatalf("%dx%d: no sprite", w, h)
	}
	if want := fmt.Sprintf("mono-fast-%dx%d", w, h); vd.StyleReport.Name != want {
		t.Fatalf("StyleReport.Name = %q, want %q", vd.StyleReport.Name, want)
	}
	return vd.Sprites[0].Image
}

// A panel of a few pixels shows a sparse rain: some pixels lit, most dark.
func TestUltraLowResSparsePixelRain(t *testing.T) {
	attract_matrix.SetPolicy(attract_matrix.DefaultPolicy())
	img := rain(t, &kit.Animator{}, 16, 8, t0.Add(time.Second))
	if b := img.Bounds(); b.Dx() != 16 || b.Dy() != 8 {
		t.Fatalf("sprite bounds = %v, want 16x8", b)
	}
	lit := 0
	for y := 0; y < 8; y++ {
		for x := 0; x < 16; x++ {
			if c := img.RGBAAt(x, y); c.R != 0 || c.G != 0 || c.B != 0 {
				lit++
			}
		}
	}
	if lit == 0 {
		t.Fatal("ultra-low-res rain is all black")
	}
	if lit >= 64 {
		t.Fatalf("ultra-low-res rain is too dense: lit=%d, want <64", lit)
	}
}

// The rain on a portrait panel of a few pixels moves from frame to frame.
func TestUltraLowResPortraitPanelAnimates(t *testing.T) {
	attract_matrix.SetPolicy(attract_matrix.DefaultPolicy())
	var a kit.Animator
	first := rain(t, &a, 8, 16, t0.Add(time.Second))
	second := rain(t, &a, 8, 16, t0.Add(time.Second+kit.FrameTick*4))
	if bytes.Equal(first.Pix, second.Pix) {
		t.Fatal("expected consecutive ultra-low-res portrait frames to animate")
	}
}

func TestResolveMatrixFont_SmallPanelUsesCompactMatrixFace(t *testing.T) {
	hints := textlayout.DefaultTextHints(image.Rect(0, 0, 128, 64))
	ctx := style.NewStyleContext(hints, style.NoDecor())

	_, _, face := source.ResolveMatrixFont(ctx)
	if face == nil {
		t.Fatal("ResolveMatrixFont(128x64) returned nil face")
	}
	if got := face.ID(); got != "matrix-10x10" {
		t.Fatalf("ResolveMatrixFont(128x64) = %q, want %q", got, "matrix-10x10")
	}
}

func TestResolveMatrixFont_LargerPanelKeepsMatrixCodeFace(t *testing.T) {
	hints := textlayout.DefaultTextHints(image.Rect(0, 0, 240, 240))
	ctx := style.NewStyleContext(hints, style.NoDecor())

	_, _, face := source.ResolveMatrixFont(ctx)
	if face == nil {
		t.Fatal("ResolveMatrixFont(240x240) returned nil face")
	}
	if got := face.ID(); got != "matrix-code" {
		t.Fatalf("ResolveMatrixFont(240x240) = %q, want %q", got, "matrix-code")
	}
}
