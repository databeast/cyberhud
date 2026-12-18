package system

import (
	"github.com/databeast/cyberhud/display/modes/system/source"
	"github.com/databeast/cyberhud/display/modes/system/styles"
	"github.com/databeast/cyberhud/display/style"
)

// systemRegistry is the per-mode style registry for the system display mode.
// Per-resolution styles are grouped by capability; the nil-BuildFn skeleton
// is registered first within each resolution group (fitness tie-break order).
var systemRegistry = style.NewRegistry[source.SystemSnapshot](
	//  MonoSlow
	// 32x128 (tiny)
	styles.MonoSlow32x128Style,
	styles.MonoSlow32x128CompactStyle,
	// 64x128 (portrait)
	styles.MonoSlow64x128Style,
	styles.MonoSlow64x128DefaultStyle,
	styles.MonoSlow64x128CompactStyle,
	// 80x160 (portrait)
	styles.MonoSlow80x160Style,
	styles.MonoSlow80x160DefaultStyle,
	styles.MonoSlow80x160CompactStyle,
	// 128x32 (tiny)
	styles.MonoSlow128x32Style,
	styles.MonoSlow128x32CompactStyle,
	// 128x128 (square)
	styles.MonoSlow128x128Style,
	styles.MonoSlow128x128DefaultStyle,
	styles.MonoSlow128x128CompactStyle,
	// 128x160 (portrait)
	styles.MonoSlow128x160Style,
	styles.MonoSlow128x160DefaultStyle,
	styles.MonoSlow128x160CompactStyle,
	// 135x240 (portrait)
	styles.MonoSlow135x240Style,
	styles.MonoSlow135x240DefaultStyle,
	styles.MonoSlow135x240CompactStyle,
	// 160x80 (landscape)
	styles.MonoSlow160x80Style,
	styles.MonoSlow160x80DefaultStyle,
	styles.MonoSlow160x80CompactStyle,
	// 160x128 (landscape)
	styles.MonoSlow160x128Style,
	styles.MonoSlow160x128DefaultStyle,
	styles.MonoSlow160x128CompactStyle,
	// 240x135 (landscape)
	styles.MonoSlow240x135Style,
	styles.MonoSlow240x135DefaultStyle,
	styles.MonoSlow240x135CompactStyle,
	// 240x240 (square)
	styles.MonoSlow240x240Style,
	styles.MonoSlow240x240DefaultStyle,
	styles.MonoSlow240x240CompactStyle,
	// 240x320 (portrait)
	styles.MonoSlow240x320Style,
	styles.MonoSlow240x320DefaultStyle,
	styles.MonoSlow240x320CompactStyle,
	// 320x240 (landscape)
	styles.MonoSlow320x240Style,
	styles.MonoSlow320x240DefaultStyle,
	styles.MonoSlow320x240CompactStyle,
	// 320x480 (portrait)
	styles.MonoSlow320x480Style,
	styles.MonoSlow320x480DefaultStyle,
	styles.MonoSlow320x480CompactStyle,
	// 480x320 (landscape)
	styles.MonoSlow480x320Style,
	styles.MonoSlow480x320DefaultStyle,
	styles.MonoSlow480x320CompactStyle,
	// 800x480 (landscape)
	styles.MonoSlow800x480Style,
	styles.MonoSlow800x480DefaultStyle,
	styles.MonoSlow800x480CompactStyle,
	//  MonoFast
	// 32x128 (tiny)
	styles.MonoFast32x128Style,
	styles.MonoFast32x128CompactStyle,
	// 64x128 (portrait)
	styles.MonoFast64x128Style,
	styles.MonoFast64x128DefaultStyle,
	styles.MonoFast64x128CompactStyle,
	// 128x32 (tiny)
	styles.MonoFast128x32Style,
	styles.MonoFast128x32CompactStyle,
	// 128x64 (landscape)
	styles.MonoFast128x64Style,
	styles.MonoFast128x64DefaultStyle,
	styles.MonoFast128x64CompactStyle,
	// 168x144 (landscape)
	styles.MonoFast168x144Style,
	// 400x240 (landscape)
	styles.MonoFast400x240Style,
	//  GrayscaleSlow
	// 32x128 (tiny)
	styles.GrayscaleSlow32x128Style,
	styles.GrayscaleSlow32x128CompactStyle,
	// 64x128 (portrait)
	styles.GrayscaleSlow64x128Style,
	styles.GrayscaleSlow64x128DefaultStyle,
	styles.GrayscaleSlow64x128CompactStyle,
	// 80x160 (portrait)
	styles.GrayscaleSlow80x160Style,
	styles.GrayscaleSlow80x160DefaultStyle,
	styles.GrayscaleSlow80x160CompactStyle,
	// 104x212 (portrait)
	styles.GrayscaleSlow104x212Style,
	styles.GrayscaleSlow104x212DefaultStyle,
	styles.GrayscaleSlow104x212CompactStyle,
	// 122x250 (portrait)
	styles.GrayscaleSlow122x250Style,
	styles.GrayscaleSlow122x250DefaultStyle,
	styles.GrayscaleSlow122x250CompactStyle,
	// 128x32 (tiny)
	styles.GrayscaleSlow128x32Style,
	styles.GrayscaleSlow128x32CompactStyle,
	// 128x64 (landscape)
	styles.GrayscaleSlow128x64Style,
	styles.GrayscaleSlow128x64DefaultStyle,
	styles.GrayscaleSlow128x64CompactStyle,
	// 128x128 (square)
	styles.GrayscaleSlow128x128Style,
	styles.GrayscaleSlow128x128DefaultStyle,
	styles.GrayscaleSlow128x128CompactStyle,
	// 128x160 (portrait)
	styles.GrayscaleSlow128x160Style,
	styles.GrayscaleSlow128x160DefaultStyle,
	styles.GrayscaleSlow128x160CompactStyle,
	// 128x296 (portrait)
	styles.GrayscaleSlow128x296Style,
	styles.GrayscaleSlow128x296DefaultStyle,
	styles.GrayscaleSlow128x296CompactStyle,
	// 135x240 (portrait)
	styles.GrayscaleSlow135x240Style,
	styles.GrayscaleSlow135x240DefaultStyle,
	styles.GrayscaleSlow135x240CompactStyle,
	// 160x80 (landscape)
	styles.GrayscaleSlow160x80Style,
	styles.GrayscaleSlow160x80DefaultStyle,
	styles.GrayscaleSlow160x80CompactStyle,
	// 160x128 (landscape)
	styles.GrayscaleSlow160x128Style,
	styles.GrayscaleSlow160x128DefaultStyle,
	styles.GrayscaleSlow160x128CompactStyle,
	// 176x264 (portrait)
	styles.GrayscaleSlow176x264Style,
	styles.GrayscaleSlow176x264DefaultStyle,
	styles.GrayscaleSlow176x264CompactStyle,
	// 200x200 (square)
	styles.GrayscaleSlow200x200Style,
	styles.GrayscaleSlow200x200DefaultStyle,
	styles.GrayscaleSlow200x200CompactStyle,
	// 212x104 (landscape)
	styles.GrayscaleSlow212x104Style,
	styles.GrayscaleSlow212x104DefaultStyle,
	styles.GrayscaleSlow212x104CompactStyle,
	// 240x135 (landscape)
	styles.GrayscaleSlow240x135Style,
	styles.GrayscaleSlow240x135DefaultStyle,
	styles.GrayscaleSlow240x135CompactStyle,
	// 240x240 (square)
	styles.GrayscaleSlow240x240Style,
	styles.GrayscaleSlow240x240DefaultStyle,
	styles.GrayscaleSlow240x240CompactStyle,
	// 240x320 (portrait)
	styles.GrayscaleSlow240x320Style,
	styles.GrayscaleSlow240x320DefaultStyle,
	styles.GrayscaleSlow240x320CompactStyle,
	// 250x122 (landscape)
	styles.GrayscaleSlow250x122Style,
	styles.GrayscaleSlow250x122DefaultStyle,
	styles.GrayscaleSlow250x122CompactStyle,
	// 264x176 (landscape)
	styles.GrayscaleSlow264x176Style,
	styles.GrayscaleSlow264x176DefaultStyle,
	styles.GrayscaleSlow264x176CompactStyle,
	// 300x400 (portrait)
	styles.GrayscaleSlow300x400Style,
	styles.GrayscaleSlow300x400DefaultStyle,
	styles.GrayscaleSlow300x400CompactStyle,
	// 320x240 (landscape)
	styles.GrayscaleSlow320x240Style,
	styles.GrayscaleSlow320x240DefaultStyle,
	styles.GrayscaleSlow320x240CompactStyle,
	// 320x480 (portrait)
	styles.GrayscaleSlow320x480Style,
	styles.GrayscaleSlow320x480DefaultStyle,
	styles.GrayscaleSlow320x480CompactStyle,
	// 400x300 (landscape)
	styles.GrayscaleSlow400x300Style,
	styles.GrayscaleSlow400x300DefaultStyle,
	styles.GrayscaleSlow400x300CompactStyle,
	// 480x320 (landscape)
	styles.GrayscaleSlow480x320Style,
	styles.GrayscaleSlow480x320DefaultStyle,
	styles.GrayscaleSlow480x320CompactStyle,
	// 480x800 (portrait)
	styles.GrayscaleSlow480x800Style,
	styles.GrayscaleSlow480x800DefaultStyle,
	styles.GrayscaleSlow480x800CompactStyle,
	// 800x480 (landscape)
	styles.GrayscaleSlow800x480Style,
	styles.GrayscaleSlow800x480DefaultStyle,
	styles.GrayscaleSlow800x480CompactStyle,
	//  GrayscaleFast
	// 80x160 (portrait)
	styles.GrayscaleFast80x160Style,
	styles.GrayscaleFast80x160DefaultStyle,
	styles.GrayscaleFast80x160CompactStyle,
	// 128x128 (square)
	styles.GrayscaleFast128x128Style,
	styles.GrayscaleFast128x128DefaultStyle,
	styles.GrayscaleFast128x128CompactStyle,
	// 128x160 (portrait)
	styles.GrayscaleFast128x160Style,
	styles.GrayscaleFast128x160DefaultStyle,
	styles.GrayscaleFast128x160CompactStyle,
	// 135x240 (portrait)
	styles.GrayscaleFast135x240Style,
	styles.GrayscaleFast135x240DefaultStyle,
	styles.GrayscaleFast135x240CompactStyle,
	// 160x80 (landscape)
	styles.GrayscaleFast160x80Style,
	styles.GrayscaleFast160x80DefaultStyle,
	styles.GrayscaleFast160x80CompactStyle,
	// 160x128 (landscape)
	styles.GrayscaleFast160x128Style,
	styles.GrayscaleFast160x128DefaultStyle,
	styles.GrayscaleFast160x128CompactStyle,
	// 240x135 (landscape)
	styles.GrayscaleFast240x135Style,
	styles.GrayscaleFast240x135DefaultStyle,
	styles.GrayscaleFast240x135CompactStyle,
	// 240x240 (square)
	styles.GrayscaleFast240x240Style,
	styles.GrayscaleFast240x240DefaultStyle,
	styles.GrayscaleFast240x240CompactStyle,
	// 240x320 (portrait)
	styles.GrayscaleFast240x320Style,
	styles.GrayscaleFast240x320DefaultStyle,
	styles.GrayscaleFast240x320CompactStyle,
	// 320x240 (landscape)
	styles.GrayscaleFast320x240Style,
	styles.GrayscaleFast320x240DefaultStyle,
	styles.GrayscaleFast320x240CompactStyle,
	// 320x480 (portrait)
	styles.GrayscaleFast320x480Style,
	styles.GrayscaleFast320x480DefaultStyle,
	styles.GrayscaleFast320x480CompactStyle,
	// 480x320 (landscape)
	styles.GrayscaleFast480x320Style,
	styles.GrayscaleFast480x320DefaultStyle,
	styles.GrayscaleFast480x320CompactStyle,
	// 480x800 (portrait)
	styles.GrayscaleFast480x800Style,
	styles.GrayscaleFast480x800DefaultStyle,
	styles.GrayscaleFast480x800CompactStyle,
	// 800x480 (landscape)
	styles.GrayscaleFast800x480Style,
	styles.GrayscaleFast800x480DefaultStyle,
	styles.GrayscaleFast800x480CompactStyle,
	// 15x7 (LED matrix)
	styles.GrayscaleFast15x7Style,
	// 16x8 (LED matrix)
	styles.GrayscaleFast16x8Style,
	// 128x64 (landscape)
	styles.GrayscaleFast128x64Style,
	//  ColorSlow
	// 32x128 (tiny)
	styles.ColorSlow32x128Style,
	styles.ColorSlow32x128CompactStyle,
	// 64x128 (portrait)
	styles.ColorSlow64x128Style,
	styles.ColorSlow64x128DefaultStyle,
	styles.ColorSlow64x128CompactStyle,
	// 80x160 (portrait)
	styles.ColorSlow80x160Style,
	styles.ColorSlow80x160DefaultStyle,
	styles.ColorSlow80x160CompactStyle,
	// 104x212 (portrait)
	styles.ColorSlow104x212Style,
	styles.ColorSlow104x212DefaultStyle,
	styles.ColorSlow104x212CompactStyle,
	// 122x250 (portrait)
	styles.ColorSlow122x250Style,
	styles.ColorSlow122x250DefaultStyle,
	styles.ColorSlow122x250CompactStyle,
	// 128x32 (tiny)
	styles.ColorSlow128x32Style,
	styles.ColorSlow128x32CompactStyle,
	// 128x64 (landscape)
	styles.ColorSlow128x64Style,
	styles.ColorSlow128x64DefaultStyle,
	styles.ColorSlow128x64CompactStyle,
	// 128x128 (square)
	styles.ColorSlow128x128Style,
	styles.ColorSlow128x128DefaultStyle,
	styles.ColorSlow128x128CompactStyle,
	// 128x160 (portrait)
	styles.ColorSlow128x160Style,
	styles.ColorSlow128x160DefaultStyle,
	styles.ColorSlow128x160CompactStyle,
	// 128x296 (portrait)
	styles.ColorSlow128x296Style,
	styles.ColorSlow128x296DefaultStyle,
	styles.ColorSlow128x296CompactStyle,
	// 135x240 (portrait)
	styles.ColorSlow135x240Style,
	styles.ColorSlow135x240DefaultStyle,
	styles.ColorSlow135x240CompactStyle,
	// 160x80 (landscape)
	styles.ColorSlow160x80Style,
	styles.ColorSlow160x80DefaultStyle,
	styles.ColorSlow160x80CompactStyle,
	// 160x128 (landscape)
	styles.ColorSlow160x128Style,
	styles.ColorSlow160x128DefaultStyle,
	styles.ColorSlow160x128CompactStyle,
	// 176x264 (portrait)
	styles.ColorSlow176x264Style,
	styles.ColorSlow176x264DefaultStyle,
	styles.ColorSlow176x264CompactStyle,
	// 200x200 (square)
	styles.ColorSlow200x200Style,
	styles.ColorSlow200x200DefaultStyle,
	styles.ColorSlow200x200CompactStyle,
	// 212x104 (landscape)
	styles.ColorSlow212x104Style,
	styles.ColorSlow212x104DefaultStyle,
	styles.ColorSlow212x104CompactStyle,
	// 240x135 (landscape)
	styles.ColorSlow240x135Style,
	styles.ColorSlow240x135DefaultStyle,
	styles.ColorSlow240x135CompactStyle,
	// 240x240 (square)
	styles.ColorSlow240x240Style,
	styles.ColorSlow240x240DefaultStyle,
	styles.ColorSlow240x240CompactStyle,
	// 240x320 (portrait)
	styles.ColorSlow240x320Style,
	styles.ColorSlow240x320DefaultStyle,
	styles.ColorSlow240x320CompactStyle,
	// 250x122 (landscape)
	styles.ColorSlow250x122Style,
	styles.ColorSlow250x122DefaultStyle,
	styles.ColorSlow250x122CompactStyle,
	// 264x176 (landscape)
	styles.ColorSlow264x176Style,
	styles.ColorSlow264x176DefaultStyle,
	styles.ColorSlow264x176CompactStyle,
	// 296x128 (landscape)
	styles.ColorSlow296x128Style,
	styles.ColorSlow296x128DefaultStyle,
	styles.ColorSlow296x128CompactStyle,
	// 300x400 (portrait)
	styles.ColorSlow300x400Style,
	styles.ColorSlow300x400DefaultStyle,
	styles.ColorSlow300x400CompactStyle,
	// 320x240 (landscape)
	styles.ColorSlow320x240Style,
	styles.ColorSlow320x240DefaultStyle,
	styles.ColorSlow320x240CompactStyle,
	// 320x480 (portrait)
	styles.ColorSlow320x480Style,
	styles.ColorSlow320x480DefaultStyle,
	styles.ColorSlow320x480CompactStyle,
	// 400x300 (landscape)
	styles.ColorSlow400x300Style,
	styles.ColorSlow400x300DefaultStyle,
	styles.ColorSlow400x300CompactStyle,
	// 480x320 (landscape)
	styles.ColorSlow480x320Style,
	styles.ColorSlow480x320DefaultStyle,
	styles.ColorSlow480x320CompactStyle,
	// 480x800 (portrait)
	styles.ColorSlow480x800Style,
	styles.ColorSlow480x800DefaultStyle,
	styles.ColorSlow480x800CompactStyle,
	// 800x480 (landscape)
	styles.ColorSlow800x480Style,
	styles.ColorSlow800x480DefaultStyle,
	styles.ColorSlow800x480CompactStyle,
	//  ColorFast
	// 80x160 (portrait)
	styles.ColorFast80x160Style,
	styles.ColorFast80x160DefaultStyle,
	styles.ColorFast80x160CompactStyle,
	// 128x128 (square)
	styles.ColorFast128x128Style,
	styles.ColorFast128x128DefaultStyle,
	styles.ColorFast128x128CompactStyle,
	// 128x160 (portrait)
	styles.ColorFast128x160Style,
	styles.ColorFast128x160DefaultStyle,
	styles.ColorFast128x160CompactStyle,
	// 135x240 (portrait)
	styles.ColorFast135x240Style,
	styles.ColorFast135x240DefaultStyle,
	styles.ColorFast135x240CompactStyle,
	// 160x80 (landscape)
	styles.ColorFast160x80Style,
	styles.ColorFast160x80DefaultStyle,
	styles.ColorFast160x80CompactStyle,
	// 160x128 (landscape)
	styles.ColorFast160x128Style,
	styles.ColorFast160x128DefaultStyle,
	styles.ColorFast160x128CompactStyle,
	// 240x135 (landscape)
	styles.ColorFast240x135Style,
	styles.ColorFast240x135DefaultStyle,
	styles.ColorFast240x135CompactStyle,
	// 240x240 (square)
	styles.ColorFast240x240Style,
	styles.ColorFast240x240DefaultStyle,
	styles.ColorFast240x240CompactStyle,
	// 240x320 (portrait)
	styles.ColorFast240x320Style,
	styles.ColorFast240x320DefaultStyle,
	styles.ColorFast240x320CompactStyle,
	// 320x240 (landscape)
	styles.ColorFast320x240Style,
	styles.ColorFast320x240DefaultStyle,
	styles.ColorFast320x240CompactStyle,
	// 320x480 (portrait)
	styles.ColorFast320x480Style,
	styles.ColorFast320x480DefaultStyle,
	styles.ColorFast320x480CompactStyle,
	// 480x320 (landscape)
	styles.ColorFast480x320Style,
	styles.ColorFast480x320DefaultStyle,
	styles.ColorFast480x320CompactStyle,
	// 480x800 (portrait)
	styles.ColorFast480x800Style,
	styles.ColorFast480x800DefaultStyle,
	styles.ColorFast480x800CompactStyle,
	// 800x480 (landscape)
	styles.ColorFast800x480Style,
	styles.ColorFast800x480DefaultStyle,
	styles.ColorFast800x480CompactStyle,
	// 13x9 (LED matrix)
	styles.ColorFast13x9Style,
)
