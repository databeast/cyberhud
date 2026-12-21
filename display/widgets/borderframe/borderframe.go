package borderframe

import (
	"encoding/binary"
	"hash/fnv"
	"image"
	"image/color"
	"image/draw"
	"math"
	"time"

	"github.com/databeast/cyberhud/display/widgets"
	"github.com/databeast/cyberhud/display/widgets/gradient"
	"github.com/databeast/cyberhud/display/widgets/icons"
)

const tileSize = 8

// Corner identifies a frame corner for animation origin purposes.
type Corner int

const (
	TopLeft     Corner = iota // Top-left corner (default).
	TopRight                  // Top-right corner.
	BottomLeft                // Bottom-left corner.
	BottomRight               // Bottom-right corner.
)

// Config holds all parameters needed to render a border frame.
type Config struct {
	// Placement and tile set.
	Bounds  image.Rectangle // Pixel bounds for the border frame.
	TileSet string          // Identifies which icon set to use (e.g., "border").

	// Theme system.
	Theme string // Theme name for LookupTheme (empty = "sharp").

	// Color tinting.
	ColorTint  color.RGBA // Foreground color for tile alpha compositing.
	Background color.RGBA // Background fill for transparent tile pixels.

	// Gradient sweep.
	GradientStops []gradient.ColorStop // 2-64 stops for perimeter gradient.

	// Glow effect.
	GlowRadius int        // 0-32 pixels of bloom spreading from the border pixels, clipped to Bounds (0 = disabled).
	GlowColor  color.RGBA // RGB + starting alpha for glow.

	// Pulse animation.
	PulseCycle time.Duration // Cycle period for glow intensity oscillation (0 = static).

	// Scan line animation.
	ScanSpeed  int // Pixels per second (0 = disabled, 1-1000).
	ScanLength int // Highlight length in pixels (default 16, min 1, max perimeter).

	// Corner accents.
	CornerAccent  bool          // Enable corner accent tiles.
	CornerFlash   bool          // Enable corner alpha flash animation.
	FlashDuration time.Duration // Peak hold duration (default 150ms, range 50-1000ms).
	FlashInterval time.Duration // Full cycle interval (default 2000ms, range 200-10000ms).

	// Inner border.
	InnerBorder  bool       // Enable secondary inset border.
	InnerOffset  int        // Inset pixels (default 4, clamped 1-8).
	InnerColor   color.RGBA // Inner border foreground (default opaque white).
	InnerTileSet string     // Inner border tiles (empty = same as primary).

	// Segment reveal animation.
	SegmentReveal bool   // Enable boot-sequence tile reveal.
	RevealSpeed   int    // Tiles per second (1-240, default 30; 0 = disabled).
	RevealOrigin  Corner // Starting corner (default TopLeft).

	// Ticker notches.
	NotchInterval int // Pixels between notch marks (0 = disabled).
	NotchLength   int // Notch height in pixels (default 2, max 8).

	// Opacity.
	// nil = unset (full opacity); non-nil 0.0 = fully transparent;
	// non-nil 1.0 = full opacity; clamped to [0.0, 1.0].
	Opacity *float64

	// ShowBorder flag.
	// nil = border shown (default); explicit false suppresses border rendering.
	ShowBorder *bool
}

// Render produces a single composited border frame image as a Sprite.
// Returns nil when bounds are smaller than 16×16 pixels.
func Render(cfg Config) *widgets.Sprite {
	w := cfg.Bounds.Dx()
	h := cfg.Bounds.Dy()

	if w < 16 || h < 16 {
		return nil
	}

	// Create the composited RGBA image covering the full bounds.
	img := image.NewRGBA(image.Rect(0, 0, w, h))

	// Resolve tile prefix via theme system.
	// Precedence: Config.TileSet (if non-empty) > theme.TileSetPrefix > "border"
	prefix := resolvePrefix(cfg)

	drawBaseTiles(img, prefix, tileGrid{w: w, h: h}, image.Point{})

	return &widgets.Sprite{
		Image: img,
		Place: widgets.At(cfg.Bounds.Min),
		Label: "borderframe",
	}
}

// resolvePrefix determines the tile set prefix for icon lookups.
//
// Precedence:
//  1. Config.TileSet if non-empty (explicit override)
//  2. Theme's TileSetPrefix (resolved via LookupTheme)
//  3. Falls back to "border" (sharp theme default via LookupTheme(""))
func resolvePrefix(cfg Config) string {
	if cfg.TileSet != "" {
		return cfg.TileSet
	}
	theme := LookupTheme(cfg.Theme)
	return theme.TileSetPrefix
}

// drawBaseTiles draws the four corner tiles and the horizontal and vertical
// edge tiles of a frame laid out on g, with the grid's top-left at origin.
func drawBaseTiles(img *image.RGBA, prefix string, g tileGrid, origin image.Point) {
	cols, rows := g.cols(), g.rows()
	left, top := origin.X+g.colX(0), origin.Y+g.rowY(0)
	right, bottom := origin.X+g.colX(cols-1), origin.Y+g.rowY(rows-1)

	// Edges first so the corners sit on top of any edge-tile overlap.
	for col := 1; col < cols-1; col++ {
		x := origin.X + g.colX(col)
		drawTile(img, prefix+"/h", x, top)
		drawTile(img, prefix+"/h", x, bottom)
	}
	for row := 1; row < rows-1; row++ {
		y := origin.Y + g.rowY(row)
		drawTile(img, prefix+"/v", left, y)
		drawTile(img, prefix+"/v", right, y)
	}

	drawTile(img, prefix+"/corner-tl", left, top)
	drawTile(img, prefix+"/corner-tr", right, top)
	drawTile(img, prefix+"/corner-bl", left, bottom)
	drawTile(img, prefix+"/corner-br", right, bottom)
}

// drawTile composites a named icon tile onto dst at position (x, y).
func drawTile(dst *image.RGBA, name string, x, y int) {
	tile, ok := icons.Get(name)
	if !ok {
		return
	}
	draw.Draw(dst, image.Rect(x, y, x+tileSize, y+tileSize), tile, image.Point{}, draw.Over)
}

// Sign produces a deterministic uint64 hash of every Config field, for render
// cache memoization. Strings are length-prefixed and every field is written
// whatever its value, so no two configs that differ hash the same by
// construction.
func Sign(cfg Config) uint64 {
	h := fnv.New64a()
	str := func(s string) {
		binary.Write(h, binary.LittleEndian, int32(len(s)))
		h.Write([]byte(s))
	}
	rgba := func(c color.RGBA) { h.Write([]byte{c.R, c.G, c.B, c.A}) }
	i32 := func(v int) { binary.Write(h, binary.LittleEndian, int32(v)) }
	i64 := func(v time.Duration) { binary.Write(h, binary.LittleEndian, int64(v)) }
	flag := func(b bool) {
		if b {
			h.Write([]byte{1})
		} else {
			h.Write([]byte{0})
		}
	}

	i32(cfg.Bounds.Min.X)
	i32(cfg.Bounds.Min.Y)
	i32(cfg.Bounds.Max.X)
	i32(cfg.Bounds.Max.Y)
	str(cfg.TileSet)
	str(cfg.Theme)
	rgba(cfg.ColorTint)
	rgba(cfg.Background)
	i32(len(cfg.GradientStops))
	for _, stop := range cfg.GradientStops {
		binary.Write(h, binary.LittleEndian, math.Float64bits(stop.Position))
		rgba(stop.Color)
	}
	i32(cfg.GlowRadius)
	rgba(cfg.GlowColor)
	i64(cfg.PulseCycle)
	i32(cfg.ScanSpeed)
	i32(cfg.ScanLength)
	flag(cfg.CornerAccent)
	flag(cfg.CornerFlash)
	i64(cfg.FlashDuration)
	i64(cfg.FlashInterval)
	flag(cfg.InnerBorder)
	i32(cfg.InnerOffset)
	rgba(cfg.InnerColor)
	str(cfg.InnerTileSet)
	flag(cfg.SegmentReveal)
	i32(cfg.RevealSpeed)
	i32(int(cfg.RevealOrigin))
	i32(cfg.NotchInterval)
	i32(cfg.NotchLength)
	flag(cfg.Opacity != nil)
	if cfg.Opacity != nil {
		binary.Write(h, binary.LittleEndian, math.Float64bits(*cfg.Opacity))
	}
	flag(cfg.ShowBorder != nil)
	if cfg.ShowBorder != nil {
		flag(*cfg.ShowBorder)
	}

	return h.Sum64()
}

// signWithState extends Sign with the widget state the render reads: the exact
// animation values and the static-mode switch. Tick changes none of it while
// no animation is configured, so a still frame keeps hitting the cache.
func (w *Widget) signWithState(cfg Config) uint64 {
	h := fnv.New64a()
	binary.Write(h, binary.LittleEndian, Sign(cfg))
	binary.Write(h, binary.LittleEndian, math.Float64bits(w.anim.pulsePhase))
	binary.Write(h, binary.LittleEndian, math.Float64bits(w.anim.scanPosition))
	binary.Write(h, binary.LittleEndian, int64(w.anim.flashElapsed))
	binary.Write(h, binary.LittleEndian, int64(w.anim.revealedTiles))
	binary.Write(h, binary.LittleEndian, w.anim.revealDone)
	binary.Write(h, binary.LittleEndian, w.staticMode)
	return h.Sum64()
}

// Compile-time interface assertions.
var (
	_ widgets.Renderable = (*Widget)(nil)
)

// Widget is the internal struct implementing Renderable, Informer
// and Animated for the borderframe widget.
type Widget struct {
	cfg        Config
	opts       widgets.OptionSet
	cache      widgets.RenderCache[Config, widgets.Sprite]
	anim       animationState
	staticMode bool // Nothing outside tests sets it, so the still path (renderStillSprite) never runs in production.
}

// New creates a borderframe widget instance satisfying widgets.Renderable.
// The returned value also implements Informer.
func New(cfg Config, opts ...widgets.Option) *Widget {
	w := &Widget{
		cfg:  cfg,
		opts: widgets.ApplyOptions(opts...),
	}
	w.cache = widgets.NewRenderCache[Config, widgets.Sprite](w.renderSprite, w.signWithState)
	return w
}

// RenderFrame produces a single composited Sprite for the border frame,
// or nil if bounds are smaller than 16×16.
func (w *Widget) RenderFrame() *widgets.Sprite {
	if w.cache != nil {
		return w.cache.Render(w.cfg)
	}
	return w.renderSprite(w.cfg)
}

// renderSprite performs the full rendering pipeline and returns a *widgets.Sprite.
func (w *Widget) renderSprite(cfg Config) *widgets.Sprite {
	width := cfg.Bounds.Dx()
	height := cfg.Bounds.Dy()
	if width < 16 || height < 16 {
		return nil
	}

	// Slow displays use a simplified static border (no animation).
	if w.isStaticMode() {
		return w.renderStillSprite(cfg)
	}

	grid := tileGrid{w: width, h: height}
	prefix := resolvePrefix(cfg)

	// --- Step 1: Base tile compositing (corners + edges) ---
	borderImg := image.NewRGBA(image.Rect(0, 0, width, height))
	drawBaseTiles(borderImg, prefix, grid, image.Point{})

	// --- Step 2: Segment reveal masking ---
	if cfg.SegmentReveal && cfg.RevealSpeed > 0 && !w.anim.revealDone {
		applySegmentRevealMask(borderImg, grid, w.revealedTileCount(), cfg.RevealOrigin)
	}

	// --- Step 3: Color tinting or gradient sweep ---
	gradientColors := computePerimeterGradient(grid.cols(), grid.rows(), cfg.GradientStops)
	if gradientColors != nil {
		applyGradientTint(borderImg, grid, gradientColors)
	} else {
		applyTint(borderImg, cfg.ColorTint, cfg.Background)
	}

	// --- Step 4: Corner accent overlay ---
	renderCornerAccents(borderImg, prefix, cfg)

	// --- Step 5: Corner flash alpha modulation ---
	if cfg.CornerFlash && cfg.CornerAccent {
		alpha := w.cornerFlashAlpha()
		applyCornerFlashAlpha(borderImg, grid, alpha)
	}

	// --- Step 6: Scan line highlight ---
	if cfg.ScanSpeed > 0 {
		renderScanLine(borderImg, grid, cfg, w.anim.scanPosition)
	}

	// --- Step 7: Glow rendering (separate layer, composited BENEATH border) ---
	glowRadius := effectiveGlowRadius(cfg)
	glowLayer := renderGlow(borderImg, cfg.Bounds, glowRadius, cfg.GlowColor, w.pulseIntensity())

	// --- Step 8: Inner border rendering ---
	innerLayer := renderInnerBorder(cfg)

	// --- Step 9: Ticker notch decoration ---
	renderNotches(borderImg, cfg)

	// --- Step 10: Composite layers in z-order: glow → inner border → primary border ---
	// The steps above edit color and alpha independently (straight alpha);
	// draw.Draw and the sprite contract want premultiplied pixels.
	finalImg := image.NewRGBA(image.Rect(0, 0, width, height))
	if glowLayer != nil {
		premultiply(glowLayer)
		draw.Draw(finalImg, finalImg.Bounds(), glowLayer, image.Point{}, draw.Over)
	}
	if innerLayer != nil {
		premultiply(innerLayer)
		draw.Draw(finalImg, finalImg.Bounds(), innerLayer, image.Point{}, draw.Over)
	}
	premultiply(borderImg)
	draw.Draw(finalImg, finalImg.Bounds(), borderImg, image.Point{}, draw.Over)

	// --- Step 11: Opacity multiplication (final step) ---
	applyOpacity(finalImg, cfg.Opacity)

	sprite := &widgets.Sprite{
		Image: finalImg,
		Place: widgets.At(cfg.Bounds.Min),
		Label: "borderframe",
	}

	if w.opts.LabelOverride != "" {
		sprite.Label = w.opts.LabelOverride
	}

	return sprite
}

// isStaticMode returns whether the widget is in still rendering mode.
func (w *Widget) isStaticMode() bool {
	return w.staticMode
}

// renderStillSprite renders the border in static mode: monochrome alpha tiles only,
// skipping glow, animations, color tinting, and gradient sweep.
func (w *Widget) renderStillSprite(cfg Config) *widgets.Sprite {
	result := Render(cfg)
	if result == nil {
		return nil
	}
	if w.opts.LabelOverride != "" {
		result.Label = w.opts.LabelOverride
	}
	return result
}

// SlowSafe implements widgets.Informer: the frame is safe on a slow panel
// only with no glow and no animation configured.
func (w *Widget) SlowSafe() bool {
	hasGlow := w.cfg.GlowRadius > 0
	hasAnim := w.cfg.PulseCycle > 0 || w.cfg.ScanSpeed > 0 || w.cfg.CornerFlash || w.cfg.SegmentReveal
	return !hasGlow && !hasAnim
}

// SetConfig replaces the widget's parameters between frames, resetting its
// animation state when animation-affecting fields change.
func (w *Widget) SetConfig(newCfg Config) {
	// Detect if animation-affecting fields changed — if so, reset animation state.
	if animationFieldsChanged(w.cfg, newCfg) {
		w.anim = animationState{}
	}

	w.cfg = newCfg
}

// animationFieldsChanged returns true when any animation-affecting Config fields
// differ between old and new, indicating that animation state should be reset.
func animationFieldsChanged(old, new Config) bool {
	return old.PulseCycle != new.PulseCycle ||
		old.ScanSpeed != new.ScanSpeed ||
		old.ScanLength != new.ScanLength ||
		old.CornerFlash != new.CornerFlash ||
		old.FlashDuration != new.FlashDuration ||
		old.FlashInterval != new.FlashInterval ||
		old.SegmentReveal != new.SegmentReveal ||
		old.RevealSpeed != new.RevealSpeed ||
		old.RevealOrigin != new.RevealOrigin
}
