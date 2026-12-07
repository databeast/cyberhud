package cpu

import (
	"github.com/databeast/cyberhud/display/modes/cpu/source"
	"github.com/databeast/cyberhud/display/modes/cpu/styles"
	"github.com/databeast/cyberhud/display/style"
)

// cpuRegistry is the per-mode StyleRegistry for the cpu display mode: one style per
// panel, grouped by capability, then resolution (fitness tie-break order).
var cpuRegistry = style.NewRegistry[source.Snapshot, source.Policy](
	//  MonoSlow
	// 32x128 (tiny)
	styles.MonoSlow32x128Style,
	styles.MonoSlow32x128CoresBarsStyle,
	styles.MonoSlow32x128CombinedGaugeStyle,
	// 64x128 (portrait)
	styles.MonoSlow64x128Style,
	styles.MonoSlow64x128CoresBarsStyle,
	styles.MonoSlow64x128CombinedGaugeStyle,
	// 80x160 (portrait)
	styles.MonoSlow80x160Style,
	styles.MonoSlow80x160CoresBarsStyle,
	styles.MonoSlow80x160CombinedGaugeStyle,
	// 128x32 (tiny)
	styles.MonoSlow128x32Style,
	styles.MonoSlow128x32CoresBarsStyle,
	styles.MonoSlow128x32CombinedGaugeStyle,
	// 128x128 (square)
	styles.MonoSlow128x128Style,
	styles.MonoSlow128x128CoresBarsStyle,
	styles.MonoSlow128x128CombinedGaugeStyle,
	// 128x160 (portrait)
	styles.MonoSlow128x160Style,
	styles.MonoSlow128x160CoresBarsStyle,
	styles.MonoSlow128x160CombinedGaugeStyle,
	// 135x240 (portrait)
	styles.MonoSlow135x240Style,
	styles.MonoSlow135x240CoresBarsStyle,
	styles.MonoSlow135x240CombinedGaugeStyle,
	// 160x80 (landscape)
	styles.MonoSlow160x80Style,
	styles.MonoSlow160x80CoresBarsStyle,
	styles.MonoSlow160x80CombinedGaugeStyle,
	// 160x128 (landscape)
	styles.MonoSlow160x128Style,
	styles.MonoSlow160x128CoresBarsStyle,
	styles.MonoSlow160x128CombinedGaugeStyle,
	// 240x135 (landscape)
	styles.MonoSlow240x135Style,
	styles.MonoSlow240x135CoresBarsStyle,
	styles.MonoSlow240x135CombinedGaugeStyle,
	// 240x240 (square)
	styles.MonoSlow240x240Style,
	styles.MonoSlow240x240CoresBarsStyle,
	styles.MonoSlow240x240CombinedGaugeStyle,
	// 240x320 (portrait)
	styles.MonoSlow240x320Style,
	styles.MonoSlow240x320CoresBarsStyle,
	styles.MonoSlow240x320CombinedGaugeStyle,
	// 320x240 (landscape)
	styles.MonoSlow320x240Style,
	styles.MonoSlow320x240CoresBarsStyle,
	styles.MonoSlow320x240CombinedGaugeStyle,
	// 320x480 (portrait)
	styles.MonoSlow320x480Style,
	styles.MonoSlow320x480CoresBarsStyle,
	styles.MonoSlow320x480CombinedGaugeStyle,
	// 480x320 (landscape)
	styles.MonoSlow480x320Style,
	styles.MonoSlow480x320CoresBarsStyle,
	styles.MonoSlow480x320CombinedGaugeStyle,
	// 800x480 (landscape)
	styles.MonoSlow800x480Style,
	styles.MonoSlow800x480CoresBarsStyle,
	styles.MonoSlow800x480CombinedGaugeStyle,
	//  MonoFast
	// 32x128 (tiny)
	styles.MonoFast32x128Style,
	styles.MonoFast32x128CoresBarsStyle,
	styles.MonoFast32x128CombinedGaugeStyle,
	// 64x128 (portrait)
	styles.MonoFast64x128Style,
	styles.MonoFast64x128CoresBarsStyle,
	styles.MonoFast64x128CombinedGaugeStyle,
	// 128x32 (tiny)
	styles.MonoFast128x32Style,
	styles.MonoFast128x32CoresBarsStyle,
	styles.MonoFast128x32CombinedGaugeStyle,
	// 128x64 (landscape)
	styles.MonoFast128x64Style,
	styles.MonoFast128x64CoresBarsStyle,
	styles.MonoFast128x64CombinedGaugeStyle,
	// 168x144 (landscape)
	styles.MonoFast168x144Style,
	styles.MonoFast168x144CoresBarsStyle,
	styles.MonoFast168x144CombinedGaugeStyle,
	// 400x240 (landscape)
	styles.MonoFast400x240Style,
	styles.MonoFast400x240CoresBarsStyle,
	styles.MonoFast400x240CombinedGaugeStyle,
	//  GrayscaleSlow
	// 32x128 (tiny)
	styles.GrayscaleSlow32x128Style,
	styles.GrayscaleSlow32x128CoresBarsStyle,
	styles.GrayscaleSlow32x128CombinedGaugeStyle,
	// 64x128 (portrait)
	styles.GrayscaleSlow64x128Style,
	styles.GrayscaleSlow64x128CoresBarsStyle,
	styles.GrayscaleSlow64x128CombinedGaugeStyle,
	// 80x160 (portrait)
	styles.GrayscaleSlow80x160Style,
	styles.GrayscaleSlow80x160CoresBarsStyle,
	styles.GrayscaleSlow80x160CombinedGaugeStyle,
	// 104x212 (portrait)
	styles.GrayscaleSlow104x212Style,
	styles.GrayscaleSlow104x212CoresBarsStyle,
	styles.GrayscaleSlow104x212CombinedGaugeStyle,
	// 122x250 (portrait)
	styles.GrayscaleSlow122x250Style,
	styles.GrayscaleSlow122x250CoresBarsStyle,
	styles.GrayscaleSlow122x250CombinedGaugeStyle,
	// 128x32 (tiny)
	styles.GrayscaleSlow128x32Style,
	styles.GrayscaleSlow128x32CoresBarsStyle,
	styles.GrayscaleSlow128x32CombinedGaugeStyle,
	// 128x64 (landscape)
	styles.GrayscaleSlow128x64Style,
	styles.GrayscaleSlow128x64CoresBarsStyle,
	styles.GrayscaleSlow128x64CombinedGaugeStyle,
	// 128x128 (square)
	styles.GrayscaleSlow128x128Style,
	styles.GrayscaleSlow128x128CoresBarsStyle,
	styles.GrayscaleSlow128x128CombinedGaugeStyle,
	// 128x160 (portrait)
	styles.GrayscaleSlow128x160Style,
	styles.GrayscaleSlow128x160CoresBarsStyle,
	styles.GrayscaleSlow128x160CombinedGaugeStyle,
	// 128x296 (portrait)
	styles.GrayscaleSlow128x296Style,
	styles.GrayscaleSlow128x296CoresBarsStyle,
	styles.GrayscaleSlow128x296CombinedGaugeStyle,
	// 135x240 (portrait)
	styles.GrayscaleSlow135x240Style,
	styles.GrayscaleSlow135x240CoresBarsStyle,
	styles.GrayscaleSlow135x240CombinedGaugeStyle,
	// 160x80 (landscape)
	styles.GrayscaleSlow160x80Style,
	styles.GrayscaleSlow160x80CoresBarsStyle,
	styles.GrayscaleSlow160x80CombinedGaugeStyle,
	// 160x128 (landscape)
	styles.GrayscaleSlow160x128Style,
	styles.GrayscaleSlow160x128CoresBarsStyle,
	styles.GrayscaleSlow160x128CombinedGaugeStyle,
	// 176x264 (portrait)
	styles.GrayscaleSlow176x264Style,
	styles.GrayscaleSlow176x264CoresBarsStyle,
	styles.GrayscaleSlow176x264CombinedGaugeStyle,
	// 200x200 (square)
	styles.GrayscaleSlow200x200Style,
	styles.GrayscaleSlow200x200CoresBarsStyle,
	styles.GrayscaleSlow200x200CombinedGaugeStyle,
	// 212x104 (landscape)
	styles.GrayscaleSlow212x104Style,
	styles.GrayscaleSlow212x104CoresBarsStyle,
	styles.GrayscaleSlow212x104CombinedGaugeStyle,
	// 240x135 (landscape)
	styles.GrayscaleSlow240x135Style,
	styles.GrayscaleSlow240x135CoresBarsStyle,
	styles.GrayscaleSlow240x135CombinedGaugeStyle,
	// 240x240 (square)
	styles.GrayscaleSlow240x240Style,
	styles.GrayscaleSlow240x240CoresBarsStyle,
	styles.GrayscaleSlow240x240CombinedGaugeStyle,
	// 240x320 (portrait)
	styles.GrayscaleSlow240x320Style,
	styles.GrayscaleSlow240x320CoresBarsStyle,
	styles.GrayscaleSlow240x320CombinedGaugeStyle,
	// 250x122 (landscape)
	styles.GrayscaleSlow250x122Style,
	styles.GrayscaleSlow250x122CoresBarsStyle,
	styles.GrayscaleSlow250x122CombinedGaugeStyle,
	// 264x176 (landscape)
	styles.GrayscaleSlow264x176Style,
	styles.GrayscaleSlow264x176CoresBarsStyle,
	styles.GrayscaleSlow264x176CombinedGaugeStyle,
	// 300x400 (portrait)
	styles.GrayscaleSlow300x400Style,
	styles.GrayscaleSlow300x400CoresBarsStyle,
	styles.GrayscaleSlow300x400CombinedGaugeStyle,
	// 320x240 (landscape)
	styles.GrayscaleSlow320x240Style,
	styles.GrayscaleSlow320x240CoresBarsStyle,
	styles.GrayscaleSlow320x240CombinedGaugeStyle,
	// 320x480 (portrait)
	styles.GrayscaleSlow320x480Style,
	styles.GrayscaleSlow320x480CoresBarsStyle,
	styles.GrayscaleSlow320x480CombinedGaugeStyle,
	// 400x300 (landscape)
	styles.GrayscaleSlow400x300Style,
	styles.GrayscaleSlow400x300CoresBarsStyle,
	styles.GrayscaleSlow400x300CombinedGaugeStyle,
	// 480x320 (landscape)
	styles.GrayscaleSlow480x320Style,
	styles.GrayscaleSlow480x320CoresBarsStyle,
	styles.GrayscaleSlow480x320CombinedGaugeStyle,
	// 480x800 (portrait)
	styles.GrayscaleSlow480x800Style,
	styles.GrayscaleSlow480x800CoresBarsStyle,
	styles.GrayscaleSlow480x800CombinedGaugeStyle,
	// 800x480 (landscape)
	styles.GrayscaleSlow800x480Style,
	styles.GrayscaleSlow800x480CoresBarsStyle,
	styles.GrayscaleSlow800x480CombinedGaugeStyle,
	//  GrayscaleFast
	// 80x160 (portrait)
	styles.GrayscaleFast80x160Style,
	styles.GrayscaleFast80x160CoresBarsStyle,
	styles.GrayscaleFast80x160CombinedGaugeStyle,
	// 128x128 (square)
	styles.GrayscaleFast128x128Style,
	styles.GrayscaleFast128x128CoresBarsStyle,
	styles.GrayscaleFast128x128CombinedGaugeStyle,
	// 128x160 (portrait)
	styles.GrayscaleFast128x160Style,
	styles.GrayscaleFast128x160CoresBarsStyle,
	styles.GrayscaleFast128x160CombinedGaugeStyle,
	// 135x240 (portrait)
	styles.GrayscaleFast135x240Style,
	styles.GrayscaleFast135x240CoresBarsStyle,
	styles.GrayscaleFast135x240CombinedGaugeStyle,
	// 160x80 (landscape)
	styles.GrayscaleFast160x80Style,
	styles.GrayscaleFast160x80CoresBarsStyle,
	styles.GrayscaleFast160x80CombinedGaugeStyle,
	// 160x128 (landscape)
	styles.GrayscaleFast160x128Style,
	styles.GrayscaleFast160x128CoresBarsStyle,
	styles.GrayscaleFast160x128CombinedGaugeStyle,
	// 240x135 (landscape)
	styles.GrayscaleFast240x135Style,
	styles.GrayscaleFast240x135CoresBarsStyle,
	styles.GrayscaleFast240x135CombinedGaugeStyle,
	// 240x240 (square)
	styles.GrayscaleFast240x240Style,
	styles.GrayscaleFast240x240CoresBarsStyle,
	styles.GrayscaleFast240x240CombinedGaugeStyle,
	// 240x320 (portrait)
	styles.GrayscaleFast240x320Style,
	styles.GrayscaleFast240x320CoresBarsStyle,
	styles.GrayscaleFast240x320CombinedGaugeStyle,
	// 320x240 (landscape)
	styles.GrayscaleFast320x240Style,
	styles.GrayscaleFast320x240CoresBarsStyle,
	styles.GrayscaleFast320x240CombinedGaugeStyle,
	// 320x480 (portrait)
	styles.GrayscaleFast320x480Style,
	styles.GrayscaleFast320x480CoresBarsStyle,
	styles.GrayscaleFast320x480CombinedGaugeStyle,
	// 480x320 (landscape)
	styles.GrayscaleFast480x320Style,
	styles.GrayscaleFast480x320CoresBarsStyle,
	styles.GrayscaleFast480x320CombinedGaugeStyle,
	// 480x800 (portrait)
	styles.GrayscaleFast480x800Style,
	styles.GrayscaleFast480x800CoresBarsStyle,
	styles.GrayscaleFast480x800CombinedGaugeStyle,
	// 800x480 (landscape)
	styles.GrayscaleFast800x480Style,
	styles.GrayscaleFast800x480CoresBarsStyle,
	styles.GrayscaleFast800x480CombinedGaugeStyle,
	// 15x7 (LED matrix)
	styles.GrayscaleFast15x7Style,
	styles.GrayscaleFast15x7CoresBarsStyle,
	styles.GrayscaleFast15x7CombinedGaugeStyle,
	// 16x8 (LED matrix)
	styles.GrayscaleFast16x8Style,
	styles.GrayscaleFast16x8CoresBarsStyle,
	styles.GrayscaleFast16x8CombinedGaugeStyle,
	// 128x64 (landscape)
	styles.GrayscaleFast128x64Style,
	styles.GrayscaleFast128x64CoresBarsStyle,
	styles.GrayscaleFast128x64CombinedGaugeStyle,
	//  ColorSlow
	// 32x128 (tiny)
	styles.ColorSlow32x128Style,
	styles.ColorSlow32x128CoresBarsStyle,
	styles.ColorSlow32x128CombinedGaugeStyle,
	// 64x128 (portrait)
	styles.ColorSlow64x128Style,
	styles.ColorSlow64x128CoresBarsStyle,
	styles.ColorSlow64x128CombinedGaugeStyle,
	// 80x160 (portrait)
	styles.ColorSlow80x160Style,
	styles.ColorSlow80x160CoresBarsStyle,
	styles.ColorSlow80x160CombinedGaugeStyle,
	// 104x212 (portrait)
	styles.ColorSlow104x212Style,
	styles.ColorSlow104x212CoresBarsStyle,
	styles.ColorSlow104x212CombinedGaugeStyle,
	// 122x250 (portrait)
	styles.ColorSlow122x250Style,
	styles.ColorSlow122x250CoresBarsStyle,
	styles.ColorSlow122x250CombinedGaugeStyle,
	// 128x32 (tiny)
	styles.ColorSlow128x32Style,
	styles.ColorSlow128x32CoresBarsStyle,
	styles.ColorSlow128x32CombinedGaugeStyle,
	// 128x64 (landscape)
	styles.ColorSlow128x64Style,
	styles.ColorSlow128x64CoresBarsStyle,
	styles.ColorSlow128x64CombinedGaugeStyle,
	// 128x128 (square)
	styles.ColorSlow128x128Style,
	styles.ColorSlow128x128CoresBarsStyle,
	styles.ColorSlow128x128CombinedGaugeStyle,
	// 128x160 (portrait)
	styles.ColorSlow128x160Style,
	styles.ColorSlow128x160CoresBarsStyle,
	styles.ColorSlow128x160CombinedGaugeStyle,
	// 128x296 (portrait)
	styles.ColorSlow128x296Style,
	styles.ColorSlow128x296CoresBarsStyle,
	styles.ColorSlow128x296CombinedGaugeStyle,
	// 135x240 (portrait)
	styles.ColorSlow135x240Style,
	styles.ColorSlow135x240CoresBarsStyle,
	styles.ColorSlow135x240CombinedGaugeStyle,
	// 160x80 (landscape)
	styles.ColorSlow160x80Style,
	styles.ColorSlow160x80CoresBarsStyle,
	styles.ColorSlow160x80CombinedGaugeStyle,
	// 160x128 (landscape)
	styles.ColorSlow160x128Style,
	styles.ColorSlow160x128CoresBarsStyle,
	styles.ColorSlow160x128CombinedGaugeStyle,
	// 176x264 (portrait)
	styles.ColorSlow176x264Style,
	styles.ColorSlow176x264CoresBarsStyle,
	styles.ColorSlow176x264CombinedGaugeStyle,
	// 200x200 (square)
	styles.ColorSlow200x200Style,
	styles.ColorSlow200x200CoresBarsStyle,
	styles.ColorSlow200x200CombinedGaugeStyle,
	// 212x104 (landscape)
	styles.ColorSlow212x104Style,
	styles.ColorSlow212x104CoresBarsStyle,
	styles.ColorSlow212x104CombinedGaugeStyle,
	// 240x135 (landscape)
	styles.ColorSlow240x135Style,
	styles.ColorSlow240x135CoresBarsStyle,
	styles.ColorSlow240x135CombinedGaugeStyle,
	// 240x240 (square)
	styles.ColorSlow240x240Style,
	styles.ColorSlow240x240CoresBarsStyle,
	styles.ColorSlow240x240CombinedGaugeStyle,
	// 240x320 (portrait)
	styles.ColorSlow240x320Style,
	styles.ColorSlow240x320CoresBarsStyle,
	styles.ColorSlow240x320CombinedGaugeStyle,
	// 250x122 (landscape)
	styles.ColorSlow250x122Style,
	styles.ColorSlow250x122CoresBarsStyle,
	styles.ColorSlow250x122CombinedGaugeStyle,
	// 264x176 (landscape)
	styles.ColorSlow264x176Style,
	styles.ColorSlow264x176CoresBarsStyle,
	styles.ColorSlow264x176CombinedGaugeStyle,
	// 296x128 (landscape)
	styles.ColorSlow296x128Style,
	styles.ColorSlow296x128CoresBarsStyle,
	styles.ColorSlow296x128CombinedGaugeStyle,
	// 300x400 (portrait)
	styles.ColorSlow300x400Style,
	styles.ColorSlow300x400CoresBarsStyle,
	styles.ColorSlow300x400CombinedGaugeStyle,
	// 320x240 (landscape)
	styles.ColorSlow320x240Style,
	styles.ColorSlow320x240CoresBarsStyle,
	styles.ColorSlow320x240CombinedGaugeStyle,
	// 320x480 (portrait)
	styles.ColorSlow320x480Style,
	styles.ColorSlow320x480CoresBarsStyle,
	styles.ColorSlow320x480CombinedGaugeStyle,
	// 400x300 (landscape)
	styles.ColorSlow400x300Style,
	styles.ColorSlow400x300CoresBarsStyle,
	styles.ColorSlow400x300CombinedGaugeStyle,
	// 480x320 (landscape)
	styles.ColorSlow480x320Style,
	styles.ColorSlow480x320CoresBarsStyle,
	styles.ColorSlow480x320CombinedGaugeStyle,
	// 480x800 (portrait)
	styles.ColorSlow480x800Style,
	styles.ColorSlow480x800CoresBarsStyle,
	styles.ColorSlow480x800CombinedGaugeStyle,
	// 800x480 (landscape)
	styles.ColorSlow800x480Style,
	styles.ColorSlow800x480CoresBarsStyle,
	styles.ColorSlow800x480CombinedGaugeStyle,
	//  ColorFast
	// 80x160 (portrait)
	styles.ColorFast80x160Style,
	styles.ColorFast80x160CoresBarsStyle,
	styles.ColorFast80x160CombinedGaugeStyle,
	// 128x128 (square)
	styles.ColorFast128x128Style,
	styles.ColorFast128x128CoresBarsStyle,
	styles.ColorFast128x128CombinedGaugeStyle,
	// 128x160 (portrait)
	styles.ColorFast128x160Style,
	styles.ColorFast128x160CoresBarsStyle,
	styles.ColorFast128x160CombinedGaugeStyle,
	// 135x240 (portrait)
	styles.ColorFast135x240Style,
	styles.ColorFast135x240CoresBarsStyle,
	styles.ColorFast135x240CombinedGaugeStyle,
	// 160x80 (landscape)
	styles.ColorFast160x80Style,
	styles.ColorFast160x80CoresBarsStyle,
	styles.ColorFast160x80CombinedGaugeStyle,
	// 160x128 (landscape)
	styles.ColorFast160x128Style,
	styles.ColorFast160x128CoresBarsStyle,
	styles.ColorFast160x128CombinedGaugeStyle,
	// 240x135 (landscape)
	styles.ColorFast240x135Style,
	styles.ColorFast240x135CoresBarsStyle,
	styles.ColorFast240x135CombinedGaugeStyle,
	// 240x240 (square)
	styles.ColorFast240x240Style,
	styles.ColorFast240x240CoresBarsStyle,
	styles.ColorFast240x240CombinedGaugeStyle,
	// 240x320 (portrait)
	styles.ColorFast240x320Style,
	styles.ColorFast240x320CoresBarsStyle,
	styles.ColorFast240x320CombinedGaugeStyle,
	// 320x240 (landscape)
	styles.ColorFast320x240Style,
	styles.ColorFast320x240CoresBarsStyle,
	styles.ColorFast320x240CombinedGaugeStyle,
	// 320x480 (portrait)
	styles.ColorFast320x480Style,
	styles.ColorFast320x480CoresBarsStyle,
	styles.ColorFast320x480CombinedGaugeStyle,
	// 480x320 (landscape)
	styles.ColorFast480x320Style,
	styles.ColorFast480x320CoresBarsStyle,
	styles.ColorFast480x320CombinedGaugeStyle,
	// 480x800 (portrait)
	styles.ColorFast480x800Style,
	styles.ColorFast480x800CoresBarsStyle,
	styles.ColorFast480x800CombinedGaugeStyle,
	// 800x480 (landscape)
	styles.ColorFast800x480Style,
	styles.ColorFast800x480CoresBarsStyle,
	styles.ColorFast800x480CombinedGaugeStyle,
	// 13x9 (LED matrix)
	styles.ColorFast13x9Style,
	styles.ColorFast13x9CoresBarsStyle,
	styles.ColorFast13x9CombinedGaugeStyle,
)
