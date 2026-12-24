package ui

import (
	"fmt"
	"image"
	"image/color"
	"os"
	"strings"
	"testing"

	"github.com/databeast/cyberhud/display/border"
	"github.com/databeast/cyberhud/display/region"
	"github.com/databeast/cyberhud/display/wallpaper"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/style/layout"
	"github.com/databeast/cyberhud/display/surface"
	"github.com/databeast/cyberhud/display/surface/textlayout"
	"github.com/databeast/cyberhud/display/widgets"
	"github.com/databeast/cyberhud/hardware/panelcap"
)

// --- Helpers ---

// newTestRegion creates a Region with a standalone surface for testing.
func newTestRegion(name string, w, h int) *region.Region {
	bounds := image.Rect(0, 0, w, h)
	surf := surface.New(bounds)
	r := region.NewRegion(name, bounds, surf)
	return r
}

// testBridge constructs a LayoutBridge suitable for renderer tests with the
// given bounds and no padding/border (matching the default renderer configuration).
func testBridge(bounds image.Rectangle) layout.LayoutCalculator {
	hints := textlayout.TextHints{
		PixelWidth:  bounds.Dx(),
		PixelHeight: bounds.Dy(),
	}
	return layout.NewLayoutBridge(hints, layout.BridgeConfig{})
}

// --- Tests: Sprite Rendering ---

func TestRegionRenderer_SpriteAtPosition(t *testing.T) {
	// Test sprite rendering at a declared position (no Bounds).
	surfBounds := image.Rect(0, 0, 64, 64)
	surf := surface.New(surfBounds)

	rr := NewRegionRenderer()

	spriteColor := color.RGBA{R: 0xFF, G: 0x00, B: 0x00, A: 0xFF}
	spriteImg := image.NewRGBA(image.Rect(0, 0, 4, 4))
	for y := 0; y < 4; y++ {
		for x := 0; x < 4; x++ {
			spriteImg.SetRGBA(x, y, spriteColor)
		}
	}

	sprites := []widgets.Sprite{
		{
			Image: spriteImg,
			Place: widgets.At(image.Pt(10, 20)),
		},
	}

	rr.renderSprites(surf, sprites)

	fb := surf.FrameBuffer()
	// All pixels in the 4x4 area at (10,20) should be the sprite color.
	for y := 20; y < 24; y++ {
		for x := 10; x < 14; x++ {
			got := fb.RGBAAt(x, y)
			if got != spriteColor {
				t.Fatalf("sprite pixel at (%d,%d) = %v, want %v", x, y, got, spriteColor)
			}
		}
	}
}

func TestRegionRenderer_SpriteWithBounds(t *testing.T) {
	// Test sprite rendering with Bounds (scaled drawing).
	surfBounds := image.Rect(0, 0, 64, 64)
	surf := surface.New(surfBounds)

	rr := NewRegionRenderer()

	// Create a 2x2 sprite image.
	spriteColor := color.RGBA{R: 0x00, G: 0xFF, B: 0x00, A: 0xFF}
	spriteImg := image.NewRGBA(image.Rect(0, 0, 2, 2))
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			spriteImg.SetRGBA(x, y, spriteColor)
		}
	}

	// Scale it to a 8x8 area using Bounds.
	dstRect := image.Rect(5, 5, 13, 13)
	sprites := []widgets.Sprite{
		{
			Image: spriteImg,
			Place: widgets.Scaled(dstRect),
		},
	}

	rr.renderSprites(surf, sprites)

	fb := surf.FrameBuffer()
	// All pixels in the 8x8 destination area should be the sprite color (scaled).
	for y := dstRect.Min.Y; y < dstRect.Max.Y; y++ {
		for x := dstRect.Min.X; x < dstRect.Max.X; x++ {
			got := fb.RGBAAt(x, y)
			if got != spriteColor {
				t.Fatalf("scaled sprite pixel at (%d,%d) = %v, want %v", x, y, got, spriteColor)
			}
		}
	}
}

func TestRegionRenderer_SpriteNilImageSkipped(t *testing.T) {
	// Test that nil image sprites are skipped without panic.
	surfBounds := image.Rect(0, 0, 32, 32)
	surf := surface.New(surfBounds)
	surf.Clear(color.RGBA{0, 0, 0, 255})

	rr := NewRegionRenderer()

	sprites := []widgets.Sprite{
		{Image: nil, Place: widgets.At(image.Pt(5, 5))},
	}

	// Should not panic.
	rr.renderSprites(surf, sprites)

	// Surface should remain all black since nil image is skipped.
	fb := surf.FrameBuffer()
	got := fb.RGBAAt(5, 5)
	if got != (color.RGBA{0, 0, 0, 255}) {
		t.Fatalf("pixel at (5,5) after nil sprite = %v, want black", got)
	}
}

// --- Tests: Monochrome Inversion ---

// monoCap is a 1-bit panel's capability; colorCap is a colour panel's.
const (
	monoCap  = panelcap.MonoFast
	colorCap = panelcap.ColorFast
)

func TestRegionRenderer_MonochromeInversion_BrightBackground(t *testing.T) {
	// When monochrome is enabled and background luminance is high, text should be black.

	// colHighlight is (0x00, 0x7A, 0xCC, 0xFF).
	// Luminance = (299*0x007A00 + 587*0x7ACC00 + 114*0xCC0000) / 1000
	// Let's compute: RGBA values are 16-bit scaled (RGBA() returns 0..0xFFFF).
	// For colHighlight: R=0x00, G=0x7A, B=0xCC → RGBA: 0x0000, 0x7A7A, 0xCCCC
	// luma = (299*0x0000 + 587*0x7A7A + 114*0xCCCC) / 1000
	//      = (0 + 587*31354 + 114*52428) / 1000
	//      = (18,404,798 + 5,976,792) / 1000
	//      = 24,381,590 / 1000 = 24381
	// 0x3000 = 12288, so 24381 > 12288 → text should be black.
	brightBg := color.RGBA{R: 0x00, G: 0x7A, B: 0xCC, A: 0xFF}
	got := textOnBg(brightBg, monoCap)

	if got != colBlack {
		t.Fatalf("textOnBg(bright bg) = %v, want colBlack %v", got, colBlack)
	}
}

func TestRegionRenderer_MonochromeInversion_DarkBackground(t *testing.T) {
	// When monochrome is enabled and background luminance is low, text should be white.

	// colBackground is (0x00, 0x00, 0x1A, 0xFF).
	// RGBA: 0x0000, 0x0000, 0x1A1A
	// luma = (299*0 + 587*0 + 114*0x1A1A) / 1000
	//      = 114*6682 / 1000
	//      = 761,748 / 1000 = 761
	// 761 < 0x3000 (12288) → text should be white.
	darkBg := color.RGBA{R: 0x00, G: 0x00, B: 0x1A, A: 0xFF}
	got := textOnBg(darkBg, monoCap)

	if got != colText {
		t.Fatalf("textOnBg(dark bg) = %v, want colText %v", got, colText)
	}
}

func TestRegionRenderer_MonochromeDisabled_AlwaysWhite(t *testing.T) {
	// When monochrome is disabled, textOnBg always returns colText (white).

	// Even with a bright background, without monochrome it returns white.
	brightBg := color.RGBA{R: 0xFF, G: 0xFF, B: 0xFF, A: 0xFF}
	got := textOnBg(brightBg, colorCap)

	if got != colText {
		t.Fatalf("textOnBg(monochrome=false) = %v, want colText %v", got, colText)
	}
}

func TestRegionRenderer_MonochromeInversion_ThresholdBoundary(t *testing.T) {
	// Test at the exact threshold boundary.

	// Pure black background should yield white text.
	got := textOnBg(color.RGBA{0, 0, 0, 0xFF}, monoCap)
	if got != colText {
		t.Fatalf("textOnBg(black) = %v, want white (colText)", got)
	}

	// Pure white background should yield black text.
	got = textOnBg(color.RGBA{0xFF, 0xFF, 0xFF, 0xFF}, monoCap)
	if got != colBlack {
		t.Fatalf("textOnBg(white) = %v, want colBlack", got)
	}
}

// --- Tests: Fallback View for Unknown Mode ---

func TestRegionRenderer_FallbackView_UnknownMode(t *testing.T) {
	// When no ModeInstance is active, RegionRenderer skips the region
	// (returns nil without error or rendering).
	r := newTestRegion("fallback", 128, 128)
	// Instance() is nil by default — no SetMode needed.

	rr := NewRegionRenderer()

	err := rr.Render(r, nil)
	if err != nil {
		t.Fatalf("Render() returned error for nil instance: %v", err)
	}
}

func TestRegionRenderer_FallbackView_DoesNotPanic(t *testing.T) {
	// Ensure no panic when rendering regions without active instances.
	// A fresh region has nil Instance() — Render should skip gracefully.
	r := newTestRegion("test", 64, 64)

	rr := NewRegionRenderer()

	// Must not panic. Instance is nil → Render returns nil (skip).
	err := rr.Render(r, nil)
	if err != nil {
		t.Fatalf("Render() returned error: %v", err)
	}
}

// --- Tests: Render with nil surface ---

func TestRegionRenderer_NilSurface_NoError(t *testing.T) {
	// A region with no active instance should return nil without panicking.
	r := newTestRegion("valid", 100, 100)
	// Instance() is nil by default — no SetMode needed.

	rr := NewRegionRenderer()
	err := rr.Render(r, nil)
	if err != nil {
		t.Fatalf("Render() returned unexpected error: %v", err)
	}
}

// --- Tests: Sprite Rendering Clipping ---

func TestRegionRenderer_SpriteOutOfBounds_Clipped(t *testing.T) {
	// A sprite partially outside the surface bounds should be clipped.
	surfBounds := image.Rect(0, 0, 32, 32)
	surf := surface.New(surfBounds)
	surf.Clear(color.RGBA{0, 0, 0, 255})

	rr := NewRegionRenderer()

	// 8x8 sprite placed at position (28, 28) — only 4x4 pixels are within bounds.
	spriteColor := color.RGBA{R: 0xFF, G: 0x80, B: 0x00, A: 0xFF}
	spriteImg := image.NewRGBA(image.Rect(0, 0, 8, 8))
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			spriteImg.SetRGBA(x, y, spriteColor)
		}
	}

	sprites := []widgets.Sprite{
		{Image: spriteImg, Place: widgets.At(image.Pt(28, 28))},
	}

	// Should not panic.
	rr.renderSprites(surf, sprites)

	fb := surf.FrameBuffer()
	// Pixels within bounds (28..31, 28..31) should be the sprite color.
	for y := 28; y < 32; y++ {
		for x := 28; x < 32; x++ {
			got := fb.RGBAAt(x, y)
			if got != spriteColor {
				t.Fatalf("clipped sprite pixel at (%d,%d) = %v, want %v", x, y, got, spriteColor)
			}
		}
	}
}

// --- Tests: Reserved sprite depths ---

// reservedSpritesInstance is a mode whose view carries one sprite at each
// depth the framework reserves for its decorations, plus the decorations.
type reservedSpritesInstance struct {
	actorInstance
	sprites []widgets.Sprite
}

func (m *reservedSpritesInstance) BuildView() style.ViewData {
	decor := style.NoDecor()
	decor.Border = border.Settings{Enabled: true, Layer: border.Background, Theme: "sharp", Color: "white", Animation: border.AnimNone}
	decor.Wallpaper = wallpaper.Settings{Type: "grid", Color: "white", Intensity: 100}
	// The same slice every frame, as a mode that keeps its view may hand
	// back: the renderer must not modify it.
	return style.ViewData{
		Sprites:     m.sprites,
		Decor:       &decor,
		StyleReport: style.StyleReport{Name: "reserved-test"},
	}
}

func TestRegionRenderer_ReservedDepthSpritesDroppedAndLoggedOnce(t *testing.T) {
	magenta := color.RGBA{R: 0xFF, G: 0x00, B: 0xFF, A: 0xFF}
	img := image.NewRGBA(image.Rect(0, 0, 128, 128))
	for i := 0; i < len(img.Pix); i += 4 {
		img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = magenta.R, magenta.G, magenta.B, magenta.A
	}
	labels := map[string]widgets.Layer{
		"rogue-wallpaper":  widgets.LayerWallpaper,
		"rogue-background": widgets.LayerBorderBack,
		"rogue-foreground": widgets.LayerBorderFront,
	}
	var sprites []widgets.Sprite
	for label, layer := range labels {
		sprites = append(sprites, widgets.Framework(widgets.Sprite{Image: img, Place: widgets.At(image.Point{}), Label: label}, layer))
	}

	inst := &reservedSpritesInstance{actorInstance: actorInstance{id: "reserved-test"}, sprites: sprites}
	r := regionShowing("reserved", inst)

	var lines []string
	rr := NewRegionRenderer(WithLogf(func(format string, args ...any) {
		lines = append(lines, fmt.Sprintf(format, args...))
	}))

	for frame := 0; frame < 2; frame++ {
		if err := rr.Render(r, nil); err != nil {
			t.Fatalf("Render() frame %d: %v", frame, err)
		}
	}

	// The mode's own slice is untouched: every sprite still there, at its
	// reserved depth, with its image.
	if len(inst.sprites) != len(labels) {
		t.Fatalf("mode's sprite slice has %d sprites after rendering, want %d", len(inst.sprites), len(labels))
	}
	for _, s := range inst.sprites {
		if _, ok := labels[s.Label]; !ok || !s.Z.Reserved() || s.Image == nil {
			t.Errorf("renderer modified the mode's sprite %+v", s)
		}
	}

	fb := r.Surface().FrameBuffer()
	b := fb.Bounds()
	var ring, interior int
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			px := fb.RGBAAt(x, y)
			if px == magenta {
				t.Fatalf("a reserved-depth sprite was drawn: pixel (%d,%d) = %v", x, y, px)
			}
			if px == colBackground {
				continue
			}
			if x < 8 || y < 8 || x >= b.Max.X-8 || y >= b.Max.Y-8 {
				ring++
			} else {
				interior++
			}
		}
	}
	if ring == 0 {
		t.Error("the mode's border was not drawn")
	}
	if interior == 0 {
		t.Error("the mode's wallpaper was not drawn")
	}

	for label := range labels {
		n := 0
		for _, l := range lines {
			if strings.Contains(l, "dropped") && strings.Contains(l, fmt.Sprintf("label=%q", label)) {
				n++
			}
		}
		if n != 1 {
			t.Errorf("label %q logged %d times over two renders, want 1; lines: %q", label, n, lines)
		}
	}
}

// --- Tests: No Mode-Name Literals in Renderer ---

func TestRendererNoModeNameLiterals(t *testing.T) {
	content, err := os.ReadFile("region_renderer.go")
	if err != nil {
		t.Fatalf("failed to read region_renderer.go: %v", err)
	}

	src := string(content)

	// Strip the import block to avoid false positives from Go package imports
	// (e.g., "image" or "image/color" are stdlib packages, not mode names).
	stripped := stripImportBlock(src)

	// Known display mode names that must not appear as string literals in the renderer.
	// "systemd", "dashboard", and "menu" are excluded because they appear in the
	// syncMode/normalizeMode logic (boot transition and passive normalization), which
	// was previously in ModeEngine and is now part of the renderer's responsibility.
	modeNames := []string{
		"stemma", "gpio", "clock", "system",
		"thermal", "ticker", "serial",
		"image", "usb", "testpattern", "testfonts", "cycle",
	}

	for _, name := range modeNames {
		// Check for quoted string literals like "stemma" or "gpio".
		literal := `"` + name + `"`
		if strings.Contains(stripped, literal) {
			t.Errorf("region_renderer.go contains mode-name literal %s — renderer must be mode-identity-free", literal)
		}
	}
}

// stripImportBlock removes the import(...) block from Go source to avoid
// false positives when checking for mode-name string literals.
func stripImportBlock(src string) string {
	const importStart = "import ("
	start := strings.Index(src, importStart)
	if start == -1 {
		return src
	}
	end := strings.Index(src[start:], ")")
	if end == -1 {
		return src
	}
	return src[:start] + src[start+end+1:]
}

// --- Integration Test: Region renderer uses LayoutBridge for content positioning ---
// After layout-padding-refactor: Region no longer has padding. The renderer uses
// LayoutBridge (via testBridge) with PaddingPct=0 for positioning.

func TestIntegration_NoPaddingOnRegion_240x320(t *testing.T) {
	// Construct a Region with bounds (0,0)-(240,320).
	// After refactor: no paddingPct, content starts at bridge.ContentOrigin() X=0 with width=240.
	bounds := image.Rect(0, 0, 240, 320)
	surf := surface.New(bounds)

	// --- Render items ---
	rr := NewRegionRenderer()

	// renderItems now takes the whole ViewData, so that it can honour the layout
	// the style solved (per-row heights, spacing, offsets, row budget) instead of
	// re-deriving geometry. Cursor is unset: no row highlighted.
	items := []string{"Hello", "World"}
	rr.renderItems(surf, rowView{Items: items}, testBridge(bounds), colorCap, nil)

	// --- Verify the drawn pixels ---
	// With PaddingPct=0 the row backgrounds start at X=0 and span the full 240px
	// width, so some row is painted at both its first and its last column.
	fb := surf.FrameBuffer()
	spanning := false
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		if fb.RGBAAt(0, y).A != 0 && fb.RGBAAt(239, y).A != 0 {
			spanning = true
			break
		}
	}
	if !spanning {
		t.Fatal("no row background spans X=0..239")
	}
}

// --- Tests: resolveTextFitFonts ---

// TestResolveTextFitFonts_OneFaceForAllRows: rows of different lengths share
// one face, the one the longest row fits in, so no row reads as larger than
// another.
func TestResolveTextFitFonts_OneFaceForAllRows(t *testing.T) {
	cat := textlayout.DefaultTextHints(image.Rect(0, 0, 240, 240)).Catalog
	if cat.PixelWidth() == 0 {
		t.Skip("no catalog available in test environment")
	}
	v := rowView{Items: []string{"CPU", "Systemd Boot", "A much longer entry label"}}
	resolveTextFitFonts(&v, cat, 240)
	if len(v.FontIDs) != len(v.Items) {
		t.Fatalf("got %d font IDs for %d rows", len(v.FontIDs), len(v.Items))
	}
	for i, id := range v.FontIDs {
		if id != v.FontIDs[0] {
			t.Fatalf("row %d face %q differs from row 0 face %q", i, id, v.FontIDs[0])
		}
	}
}

func TestResolveTextFitFonts_NoOpWhenFontIDsSet(t *testing.T) {
	cat := textlayout.DefaultTextHints(image.Rect(0, 0, 128, 64)).Catalog
	v := rowView{
		Items:   []string{"hello"},
		FontIDs: []string{"spleen-5x8"},
	}
	resolveTextFitFonts(&v, cat, 128)
	if len(v.FontIDs) != 1 || v.FontIDs[0] != "spleen-5x8" {
		t.Fatal("resolveTextFitFonts should not overwrite existing FontIDs")
	}
}

func TestResolveTextFitFonts_SelectsFittingFont(t *testing.T) {
	// 128x64 panel: "[pager] no source" is 18 chars.
	// The function must pick a font whose advance * 18 <= 128.
	cat := textlayout.DefaultTextHints(image.Rect(0, 0, 128, 64)).Catalog
	if cat.PixelWidth() == 0 {
		t.Skip("no catalog available in test environment")
	}

	msg := "[pager] no source"
	v := rowView{Items: []string{msg}}
	resolveTextFitFonts(&v, cat, 128)

	if len(v.FontIDs) != 1 || v.FontIDs[0] == "" {
		t.Fatal("resolveTextFitFonts did not populate FontIDs")
	}

	runeCount := len([]rune(msg))
	for _, tier := range cat.Tiers() {
		e, ok := cat.Get(tier)
		if !ok || e.FontID != v.FontIDs[0] {
			continue
		}
		if e.GlyphAdvance*runeCount > 128 {
			t.Fatalf("selected font %q (advance %d) does not fit %d chars in 128px (%d needed)",
				v.FontIDs[0], e.GlyphAdvance, runeCount, e.GlyphAdvance*runeCount)
		}
		return
	}
}

// highlightBands returns the number of separate vertical bands of rows that
// renderItems filled with the cursor colour, read from the drawn pixels.
func highlightBands(surf *surface.Surface) int {
	fb := surf.FrameBuffer()
	b := fb.Bounds()
	bands, inBand := 0, false
	for y := b.Min.Y; y < b.Max.Y; y++ {
		lit := false
		for x := b.Min.X; x < b.Max.X; x++ {
			if fb.RGBAAt(x, y) == colHighlight {
				lit = true
				break
			}
		}
		if lit && !inBand {
			bands++
		}
		inBand = lit
	}
	return bands
}

// An unset Cursor must never highlight a row, even on the list path (reached here
// via a scroll offset). Regression: Cursor was a bare int whose zero value
// selected row 0.
func TestRenderItems_UnsetCursorDrawsNoHighlight(t *testing.T) {
	bounds := image.Rect(0, 0, 240, 320)
	surf := surface.New(bounds)
	rr := NewRegionRenderer()
	rr.renderItems(surf, rowView{Items: []string{"a", "b", "c"}, TopRow: 1}, testBridge(bounds), colorCap, nil)
	if n := highlightBands(surf); n != 0 {
		t.Fatalf("unset Cursor drew %d highlight bands", n)
	}
}

func TestRenderItems_CursorAtHighlightsOneRow(t *testing.T) {
	bounds := image.Rect(0, 0, 240, 320)
	surf := surface.New(bounds)
	rr := NewRegionRenderer()
	rr.renderItems(surf, rowView{Items: []string{"a", "b", "c"}, Cursor: style.CursorAt(1)}, testBridge(bounds), colorCap, nil)
	if n := highlightBands(surf); n != 1 {
		t.Fatalf("CursorAt(1) drew %d highlight bands, want 1", n)
	}
}
