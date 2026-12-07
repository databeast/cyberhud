package load

import (
	"github.com/databeast/cyberhud/display/modes/load/source"
	"github.com/databeast/cyberhud/display/modes/load/styles"
	"github.com/databeast/cyberhud/display/style"
)

// loadRegistry is the per-mode StyleRegistry for the load display mode: one style per
// panel, grouped by capability, then resolution (fitness tie-break order).
var loadRegistry = style.NewRegistry[source.Snapshot, source.Policy](
	//  MonoSlow
	// 32x128 (tiny)
	styles.MonoSlow32x128Style,
	// 64x128 (portrait)
	styles.MonoSlow64x128Style,
	// 80x160 (portrait)
	styles.MonoSlow80x160Style,
	// 128x32 (tiny)
	styles.MonoSlow128x32Style,
	// 128x128 (square)
	styles.MonoSlow128x128Style,
	// 128x160 (portrait)
	styles.MonoSlow128x160Style,
	// 135x240 (portrait)
	styles.MonoSlow135x240Style,
	// 160x80 (landscape)
	styles.MonoSlow160x80Style,
	// 160x128 (landscape)
	styles.MonoSlow160x128Style,
	// 240x135 (landscape)
	styles.MonoSlow240x135Style,
	// 240x240 (square)
	styles.MonoSlow240x240Style,
	// 240x320 (portrait)
	styles.MonoSlow240x320Style,
	// 320x240 (landscape)
	styles.MonoSlow320x240Style,
	// 320x480 (portrait)
	styles.MonoSlow320x480Style,
	// 480x320 (landscape)
	styles.MonoSlow480x320Style,
	// 800x480 (landscape)
	styles.MonoSlow800x480Style,
	//  MonoFast
	// 32x128 (tiny)
	styles.MonoFast32x128Style,
	// 64x128 (portrait)
	styles.MonoFast64x128Style,
	// 128x32 (tiny)
	styles.MonoFast128x32Style,
	// 128x64 (landscape)
	styles.MonoFast128x64Style,
	// 168x144 (landscape)
	styles.MonoFast168x144Style,
	// 400x240 (landscape)
	styles.MonoFast400x240Style,
	//  GrayscaleSlow
	// 32x128 (tiny)
	styles.GrayscaleSlow32x128Style,
	// 64x128 (portrait)
	styles.GrayscaleSlow64x128Style,
	// 80x160 (portrait)
	styles.GrayscaleSlow80x160Style,
	// 104x212 (portrait)
	styles.GrayscaleSlow104x212Style,
	// 122x250 (portrait)
	styles.GrayscaleSlow122x250Style,
	// 128x32 (tiny)
	styles.GrayscaleSlow128x32Style,
	// 128x64 (landscape)
	styles.GrayscaleSlow128x64Style,
	// 128x128 (square)
	styles.GrayscaleSlow128x128Style,
	// 128x160 (portrait)
	styles.GrayscaleSlow128x160Style,
	// 128x296 (portrait)
	styles.GrayscaleSlow128x296Style,
	// 135x240 (portrait)
	styles.GrayscaleSlow135x240Style,
	// 160x80 (landscape)
	styles.GrayscaleSlow160x80Style,
	// 160x128 (landscape)
	styles.GrayscaleSlow160x128Style,
	// 176x264 (portrait)
	styles.GrayscaleSlow176x264Style,
	// 200x200 (square)
	styles.GrayscaleSlow200x200Style,
	// 212x104 (landscape)
	styles.GrayscaleSlow212x104Style,
	// 240x135 (landscape)
	styles.GrayscaleSlow240x135Style,
	// 240x240 (square)
	styles.GrayscaleSlow240x240Style,
	// 240x320 (portrait)
	styles.GrayscaleSlow240x320Style,
	// 250x122 (landscape)
	styles.GrayscaleSlow250x122Style,
	// 264x176 (landscape)
	styles.GrayscaleSlow264x176Style,
	// 300x400 (portrait)
	styles.GrayscaleSlow300x400Style,
	// 320x240 (landscape)
	styles.GrayscaleSlow320x240Style,
	// 320x480 (portrait)
	styles.GrayscaleSlow320x480Style,
	// 400x300 (landscape)
	styles.GrayscaleSlow400x300Style,
	// 480x320 (landscape)
	styles.GrayscaleSlow480x320Style,
	// 480x800 (portrait)
	styles.GrayscaleSlow480x800Style,
	// 800x480 (landscape)
	styles.GrayscaleSlow800x480Style,
	//  GrayscaleFast
	// 80x160 (portrait)
	styles.GrayscaleFast80x160Style,
	// 128x128 (square)
	styles.GrayscaleFast128x128Style,
	// 128x160 (portrait)
	styles.GrayscaleFast128x160Style,
	// 135x240 (portrait)
	styles.GrayscaleFast135x240Style,
	// 160x80 (landscape)
	styles.GrayscaleFast160x80Style,
	// 160x128 (landscape)
	styles.GrayscaleFast160x128Style,
	// 240x135 (landscape)
	styles.GrayscaleFast240x135Style,
	// 240x240 (square)
	styles.GrayscaleFast240x240Style,
	// 240x320 (portrait)
	styles.GrayscaleFast240x320Style,
	// 320x240 (landscape)
	styles.GrayscaleFast320x240Style,
	// 320x480 (portrait)
	styles.GrayscaleFast320x480Style,
	// 480x320 (landscape)
	styles.GrayscaleFast480x320Style,
	// 480x800 (portrait)
	styles.GrayscaleFast480x800Style,
	// 800x480 (landscape)
	styles.GrayscaleFast800x480Style,
	// 15x7 (LED matrix)
	styles.GrayscaleFast15x7Style,
	// 16x8 (LED matrix)
	styles.GrayscaleFast16x8Style,
	// 128x64 (landscape)
	styles.GrayscaleFast128x64Style,
	//  ColorSlow
	// 32x128 (tiny)
	styles.ColorSlow32x128Style,
	// 64x128 (portrait)
	styles.ColorSlow64x128Style,
	// 80x160 (portrait)
	styles.ColorSlow80x160Style,
	// 104x212 (portrait)
	styles.ColorSlow104x212Style,
	// 122x250 (portrait)
	styles.ColorSlow122x250Style,
	// 128x32 (tiny)
	styles.ColorSlow128x32Style,
	// 128x64 (landscape)
	styles.ColorSlow128x64Style,
	// 128x128 (square)
	styles.ColorSlow128x128Style,
	// 128x160 (portrait)
	styles.ColorSlow128x160Style,
	// 128x296 (portrait)
	styles.ColorSlow128x296Style,
	// 135x240 (portrait)
	styles.ColorSlow135x240Style,
	// 160x80 (landscape)
	styles.ColorSlow160x80Style,
	// 160x128 (landscape)
	styles.ColorSlow160x128Style,
	// 176x264 (portrait)
	styles.ColorSlow176x264Style,
	// 200x200 (square)
	styles.ColorSlow200x200Style,
	// 212x104 (landscape)
	styles.ColorSlow212x104Style,
	// 240x135 (landscape)
	styles.ColorSlow240x135Style,
	// 240x240 (square)
	styles.ColorSlow240x240Style,
	// 240x320 (portrait)
	styles.ColorSlow240x320Style,
	// 250x122 (landscape)
	styles.ColorSlow250x122Style,
	// 264x176 (landscape)
	styles.ColorSlow264x176Style,
	// 296x128 (landscape)
	styles.ColorSlow296x128Style,
	// 300x400 (portrait)
	styles.ColorSlow300x400Style,
	// 320x240 (landscape)
	styles.ColorSlow320x240Style,
	// 320x480 (portrait)
	styles.ColorSlow320x480Style,
	// 400x300 (landscape)
	styles.ColorSlow400x300Style,
	// 480x320 (landscape)
	styles.ColorSlow480x320Style,
	// 480x800 (portrait)
	styles.ColorSlow480x800Style,
	// 800x480 (landscape)
	styles.ColorSlow800x480Style,
	//  ColorFast
	// 80x160 (portrait)
	styles.ColorFast80x160Style,
	// 128x128 (square)
	styles.ColorFast128x128Style,
	// 128x160 (portrait)
	styles.ColorFast128x160Style,
	// 135x240 (portrait)
	styles.ColorFast135x240Style,
	// 160x80 (landscape)
	styles.ColorFast160x80Style,
	// 160x128 (landscape)
	styles.ColorFast160x128Style,
	// 240x135 (landscape)
	styles.ColorFast240x135Style,
	// 240x240 (square)
	styles.ColorFast240x240Style,
	// 240x320 (portrait)
	styles.ColorFast240x320Style,
	// 320x240 (landscape)
	styles.ColorFast320x240Style,
	// 320x480 (portrait)
	styles.ColorFast320x480Style,
	// 480x320 (landscape)
	styles.ColorFast480x320Style,
	// 480x800 (portrait)
	styles.ColorFast480x800Style,
	// 800x480 (landscape)
	styles.ColorFast800x480Style,
	// 13x9 (LED matrix)
	styles.ColorFast13x9Style,
)
