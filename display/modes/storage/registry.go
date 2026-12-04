package storage

import (
	"github.com/databeast/cyberhud/display/modes/storage/source"
	"github.com/databeast/cyberhud/display/modes/storage/styles"
	"github.com/databeast/cyberhud/display/style"
)

// storageRegistry is the per-mode StyleRegistry for the storage display mode:
// one plain style per panel plus its bars and focus variants, grouped by
// capability, then resolution. Registration order is the fitness tie-break order
// (first registered wins), so the plain style precedes its variants.
var storageRegistry = style.NewRegistry[source.StorageSnapshot, source.Policy](
	// MonoFast
	// 128x32 (tiny)
	styles.MonoFast128x32Style,
	styles.MonoFast128x32BarsStyle,
	styles.MonoFast128x32FocusStyle,
	// 128x64 (landscape)
	styles.MonoFast128x64Style,
	styles.MonoFast128x64BarsStyle,
	styles.MonoFast128x64FocusStyle,
	// 128x128 (square)
	styles.MonoFast128x128Style,
	styles.MonoFast128x128BarsStyle,
	styles.MonoFast128x128FocusStyle,
	// 128x296 (portrait)
	styles.MonoFast128x296Style,
	styles.MonoFast128x296BarsStyle,
	styles.MonoFast128x296FocusStyle,
	// 122x250 (portrait)
	styles.MonoFast122x250Style,
	styles.MonoFast122x250BarsStyle,
	styles.MonoFast122x250FocusStyle,
	// 135x240 (portrait)
	styles.MonoFast135x240Style,
	styles.MonoFast135x240BarsStyle,
	styles.MonoFast135x240FocusStyle,
	// 160x128 (landscape)
	styles.MonoFast160x128Style,
	styles.MonoFast160x128BarsStyle,
	styles.MonoFast160x128FocusStyle,
	// 200x200 (square)
	styles.MonoFast200x200Style,
	styles.MonoFast200x200BarsStyle,
	styles.MonoFast200x200FocusStyle,
	// 240x240 (square)
	styles.MonoFast240x240Style,
	styles.MonoFast240x240BarsStyle,
	styles.MonoFast240x240FocusStyle,
	// 240x320 (portrait)
	styles.MonoFast240x320Style,
	styles.MonoFast240x320BarsStyle,
	styles.MonoFast240x320FocusStyle,
	// 320x240 (landscape)
	styles.MonoFast320x240Style,
	styles.MonoFast320x240BarsStyle,
	styles.MonoFast320x240FocusStyle,
	// 480x320 (landscape)
	styles.MonoFast480x320Style,
	styles.MonoFast480x320BarsStyle,
	styles.MonoFast480x320FocusStyle,
	// 800x480 (landscape)
	styles.MonoFast800x480Style,
	styles.MonoFast800x480BarsStyle,
	styles.MonoFast800x480FocusStyle,
	// 32x128 (tiny)
	styles.MonoFast32x128Style,
	styles.MonoFast32x128BarsStyle,
	styles.MonoFast32x128FocusStyle,
	// 64x128 (portrait)
	styles.MonoFast64x128Style,
	styles.MonoFast64x128BarsStyle,
	styles.MonoFast64x128FocusStyle,
	// 168x144 (landscape)
	styles.MonoFast168x144Style,
	styles.MonoFast168x144BarsStyle,
	styles.MonoFast168x144FocusStyle,
	// 400x240 (landscape)
	styles.MonoFast400x240Style,
	styles.MonoFast400x240BarsStyle,
	styles.MonoFast400x240FocusStyle,
	// MonoSlow
	// 128x32 (tiny)
	styles.MonoSlow128x32Style,
	styles.MonoSlow128x32BarsStyle,
	styles.MonoSlow128x32FocusStyle,
	// 128x64 (landscape)
	styles.MonoSlow128x64Style,
	styles.MonoSlow128x64BarsStyle,
	styles.MonoSlow128x64FocusStyle,
	// 128x128 (square)
	styles.MonoSlow128x128Style,
	styles.MonoSlow128x128BarsStyle,
	styles.MonoSlow128x128FocusStyle,
	// 128x296 (portrait)
	styles.MonoSlow128x296Style,
	styles.MonoSlow128x296BarsStyle,
	styles.MonoSlow128x296FocusStyle,
	// 122x250 (portrait)
	styles.MonoSlow122x250Style,
	styles.MonoSlow122x250BarsStyle,
	styles.MonoSlow122x250FocusStyle,
	// 135x240 (portrait)
	styles.MonoSlow135x240Style,
	styles.MonoSlow135x240BarsStyle,
	styles.MonoSlow135x240FocusStyle,
	// 160x128 (landscape)
	styles.MonoSlow160x128Style,
	styles.MonoSlow160x128BarsStyle,
	styles.MonoSlow160x128FocusStyle,
	// 200x200 (square)
	styles.MonoSlow200x200Style,
	styles.MonoSlow200x200BarsStyle,
	styles.MonoSlow200x200FocusStyle,
	// 240x240 (square)
	styles.MonoSlow240x240Style,
	styles.MonoSlow240x240BarsStyle,
	styles.MonoSlow240x240FocusStyle,
	// 240x320 (portrait)
	styles.MonoSlow240x320Style,
	styles.MonoSlow240x320BarsStyle,
	styles.MonoSlow240x320FocusStyle,
	// 320x240 (landscape)
	styles.MonoSlow320x240Style,
	styles.MonoSlow320x240BarsStyle,
	styles.MonoSlow320x240FocusStyle,
	// 480x320 (landscape)
	styles.MonoSlow480x320Style,
	styles.MonoSlow480x320BarsStyle,
	styles.MonoSlow480x320FocusStyle,
	// 800x480 (landscape)
	styles.MonoSlow800x480Style,
	styles.MonoSlow800x480BarsStyle,
	styles.MonoSlow800x480FocusStyle,
	// 32x128 (tiny)
	styles.MonoSlow32x128Style,
	styles.MonoSlow32x128BarsStyle,
	styles.MonoSlow32x128FocusStyle,
	// 64x128 (portrait)
	styles.MonoSlow64x128Style,
	styles.MonoSlow64x128BarsStyle,
	styles.MonoSlow64x128FocusStyle,
	// 80x160 (portrait)
	styles.MonoSlow80x160Style,
	styles.MonoSlow80x160BarsStyle,
	styles.MonoSlow80x160FocusStyle,
	// 128x160 (portrait)
	styles.MonoSlow128x160Style,
	styles.MonoSlow128x160BarsStyle,
	styles.MonoSlow128x160FocusStyle,
	// 160x80 (landscape)
	styles.MonoSlow160x80Style,
	styles.MonoSlow160x80BarsStyle,
	styles.MonoSlow160x80FocusStyle,
	// 240x135 (landscape)
	styles.MonoSlow240x135Style,
	styles.MonoSlow240x135BarsStyle,
	styles.MonoSlow240x135FocusStyle,
	// 320x480 (portrait)
	styles.MonoSlow320x480Style,
	styles.MonoSlow320x480BarsStyle,
	styles.MonoSlow320x480FocusStyle,
	// GrayscaleFast
	// 128x32 (tiny)
	styles.GrayscaleFast128x32Style,
	styles.GrayscaleFast128x32BarsStyle,
	styles.GrayscaleFast128x32FocusStyle,
	// 128x64 (landscape)
	styles.GrayscaleFast128x64Style,
	styles.GrayscaleFast128x64BarsStyle,
	styles.GrayscaleFast128x64FocusStyle,
	// 128x128 (square)
	styles.GrayscaleFast128x128Style,
	styles.GrayscaleFast128x128BarsStyle,
	styles.GrayscaleFast128x128FocusStyle,
	// 128x296 (portrait)
	styles.GrayscaleFast128x296Style,
	styles.GrayscaleFast128x296BarsStyle,
	styles.GrayscaleFast128x296FocusStyle,
	// 122x250 (portrait)
	styles.GrayscaleFast122x250Style,
	styles.GrayscaleFast122x250BarsStyle,
	styles.GrayscaleFast122x250FocusStyle,
	// 135x240 (portrait)
	styles.GrayscaleFast135x240Style,
	styles.GrayscaleFast135x240BarsStyle,
	styles.GrayscaleFast135x240FocusStyle,
	// 160x128 (landscape)
	styles.GrayscaleFast160x128Style,
	styles.GrayscaleFast160x128BarsStyle,
	styles.GrayscaleFast160x128FocusStyle,
	// 200x200 (square)
	styles.GrayscaleFast200x200Style,
	styles.GrayscaleFast200x200BarsStyle,
	styles.GrayscaleFast200x200FocusStyle,
	// 240x240 (square)
	styles.GrayscaleFast240x240Style,
	styles.GrayscaleFast240x240BarsStyle,
	styles.GrayscaleFast240x240FocusStyle,
	// 240x320 (portrait)
	styles.GrayscaleFast240x320Style,
	styles.GrayscaleFast240x320BarsStyle,
	styles.GrayscaleFast240x320FocusStyle,
	// 320x240 (landscape)
	styles.GrayscaleFast320x240Style,
	styles.GrayscaleFast320x240BarsStyle,
	styles.GrayscaleFast320x240FocusStyle,
	// 480x320 (landscape)
	styles.GrayscaleFast480x320Style,
	styles.GrayscaleFast480x320BarsStyle,
	styles.GrayscaleFast480x320FocusStyle,
	// 800x480 (landscape)
	styles.GrayscaleFast800x480Style,
	styles.GrayscaleFast800x480BarsStyle,
	styles.GrayscaleFast800x480FocusStyle,
	// 80x160 (portrait)
	styles.GrayscaleFast80x160Style,
	styles.GrayscaleFast80x160BarsStyle,
	styles.GrayscaleFast80x160FocusStyle,
	// 128x160 (portrait)
	styles.GrayscaleFast128x160Style,
	styles.GrayscaleFast128x160BarsStyle,
	styles.GrayscaleFast128x160FocusStyle,
	// 160x80 (landscape)
	styles.GrayscaleFast160x80Style,
	styles.GrayscaleFast160x80BarsStyle,
	styles.GrayscaleFast160x80FocusStyle,
	// 240x135 (landscape)
	styles.GrayscaleFast240x135Style,
	styles.GrayscaleFast240x135BarsStyle,
	styles.GrayscaleFast240x135FocusStyle,
	// 320x480 (portrait)
	styles.GrayscaleFast320x480Style,
	styles.GrayscaleFast320x480BarsStyle,
	styles.GrayscaleFast320x480FocusStyle,
	// 480x800 (portrait)
	styles.GrayscaleFast480x800Style,
	styles.GrayscaleFast480x800BarsStyle,
	styles.GrayscaleFast480x800FocusStyle,
	// 15x7 (LED matrix)
	styles.GrayscaleFast15x7Style,
	styles.GrayscaleFast15x7BarsStyle,
	styles.GrayscaleFast15x7FocusStyle,
	// 16x8 (LED matrix)
	styles.GrayscaleFast16x8Style,
	styles.GrayscaleFast16x8BarsStyle,
	styles.GrayscaleFast16x8FocusStyle,
	// GrayscaleSlow
	// 128x32 (tiny)
	styles.GrayscaleSlow128x32Style,
	styles.GrayscaleSlow128x32BarsStyle,
	styles.GrayscaleSlow128x32FocusStyle,
	// 128x64 (landscape)
	styles.GrayscaleSlow128x64Style,
	styles.GrayscaleSlow128x64BarsStyle,
	styles.GrayscaleSlow128x64FocusStyle,
	// 128x128 (square)
	styles.GrayscaleSlow128x128Style,
	styles.GrayscaleSlow128x128BarsStyle,
	styles.GrayscaleSlow128x128FocusStyle,
	// 128x296 (portrait)
	styles.GrayscaleSlow128x296Style,
	styles.GrayscaleSlow128x296BarsStyle,
	styles.GrayscaleSlow128x296FocusStyle,
	// 122x250 (portrait)
	styles.GrayscaleSlow122x250Style,
	styles.GrayscaleSlow122x250BarsStyle,
	styles.GrayscaleSlow122x250FocusStyle,
	// 135x240 (portrait)
	styles.GrayscaleSlow135x240Style,
	styles.GrayscaleSlow135x240BarsStyle,
	styles.GrayscaleSlow135x240FocusStyle,
	// 160x128 (landscape)
	styles.GrayscaleSlow160x128Style,
	styles.GrayscaleSlow160x128BarsStyle,
	styles.GrayscaleSlow160x128FocusStyle,
	// 200x200 (square)
	styles.GrayscaleSlow200x200Style,
	styles.GrayscaleSlow200x200BarsStyle,
	styles.GrayscaleSlow200x200FocusStyle,
	// 240x240 (square)
	styles.GrayscaleSlow240x240Style,
	styles.GrayscaleSlow240x240BarsStyle,
	styles.GrayscaleSlow240x240FocusStyle,
	// 240x320 (portrait)
	styles.GrayscaleSlow240x320Style,
	styles.GrayscaleSlow240x320BarsStyle,
	styles.GrayscaleSlow240x320FocusStyle,
	// 320x240 (landscape)
	styles.GrayscaleSlow320x240Style,
	styles.GrayscaleSlow320x240BarsStyle,
	styles.GrayscaleSlow320x240FocusStyle,
	// 480x320 (landscape)
	styles.GrayscaleSlow480x320Style,
	styles.GrayscaleSlow480x320BarsStyle,
	styles.GrayscaleSlow480x320FocusStyle,
	// 800x480 (landscape)
	styles.GrayscaleSlow800x480Style,
	styles.GrayscaleSlow800x480BarsStyle,
	styles.GrayscaleSlow800x480FocusStyle,
	// 32x128 (tiny)
	styles.GrayscaleSlow32x128Style,
	styles.GrayscaleSlow32x128BarsStyle,
	styles.GrayscaleSlow32x128FocusStyle,
	// 64x128 (portrait)
	styles.GrayscaleSlow64x128Style,
	styles.GrayscaleSlow64x128BarsStyle,
	styles.GrayscaleSlow64x128FocusStyle,
	// 80x160 (portrait)
	styles.GrayscaleSlow80x160Style,
	styles.GrayscaleSlow80x160BarsStyle,
	styles.GrayscaleSlow80x160FocusStyle,
	// 104x212 (portrait)
	styles.GrayscaleSlow104x212Style,
	styles.GrayscaleSlow104x212BarsStyle,
	styles.GrayscaleSlow104x212FocusStyle,
	// 128x160 (portrait)
	styles.GrayscaleSlow128x160Style,
	styles.GrayscaleSlow128x160BarsStyle,
	styles.GrayscaleSlow128x160FocusStyle,
	// 160x80 (landscape)
	styles.GrayscaleSlow160x80Style,
	styles.GrayscaleSlow160x80BarsStyle,
	styles.GrayscaleSlow160x80FocusStyle,
	// 176x264 (portrait)
	styles.GrayscaleSlow176x264Style,
	styles.GrayscaleSlow176x264BarsStyle,
	styles.GrayscaleSlow176x264FocusStyle,
	// 212x104 (landscape)
	styles.GrayscaleSlow212x104Style,
	styles.GrayscaleSlow212x104BarsStyle,
	styles.GrayscaleSlow212x104FocusStyle,
	// 240x135 (landscape)
	styles.GrayscaleSlow240x135Style,
	styles.GrayscaleSlow240x135BarsStyle,
	styles.GrayscaleSlow240x135FocusStyle,
	// 250x122 (landscape)
	styles.GrayscaleSlow250x122Style,
	styles.GrayscaleSlow250x122BarsStyle,
	styles.GrayscaleSlow250x122FocusStyle,
	// 264x176 (landscape)
	styles.GrayscaleSlow264x176Style,
	styles.GrayscaleSlow264x176BarsStyle,
	styles.GrayscaleSlow264x176FocusStyle,
	// 300x400 (portrait)
	styles.GrayscaleSlow300x400Style,
	styles.GrayscaleSlow300x400BarsStyle,
	styles.GrayscaleSlow300x400FocusStyle,
	// 320x480 (portrait)
	styles.GrayscaleSlow320x480Style,
	styles.GrayscaleSlow320x480BarsStyle,
	styles.GrayscaleSlow320x480FocusStyle,
	// 400x300 (landscape)
	styles.GrayscaleSlow400x300Style,
	styles.GrayscaleSlow400x300BarsStyle,
	styles.GrayscaleSlow400x300FocusStyle,
	// 480x800 (portrait)
	styles.GrayscaleSlow480x800Style,
	styles.GrayscaleSlow480x800BarsStyle,
	styles.GrayscaleSlow480x800FocusStyle,
	// ColorFast
	// 128x32 (tiny)
	styles.ColorFast128x32Style,
	styles.ColorFast128x32BarsStyle,
	styles.ColorFast128x32FocusStyle,
	// 128x64 (landscape)
	styles.ColorFast128x64Style,
	styles.ColorFast128x64BarsStyle,
	styles.ColorFast128x64FocusStyle,
	// 128x128 (square)
	styles.ColorFast128x128Style,
	styles.ColorFast128x128BarsStyle,
	styles.ColorFast128x128FocusStyle,
	// 128x296 (portrait)
	styles.ColorFast128x296Style,
	styles.ColorFast128x296BarsStyle,
	styles.ColorFast128x296FocusStyle,
	// 122x250 (portrait)
	styles.ColorFast122x250Style,
	styles.ColorFast122x250BarsStyle,
	styles.ColorFast122x250FocusStyle,
	// 135x240 (portrait)
	styles.ColorFast135x240Style,
	styles.ColorFast135x240BarsStyle,
	styles.ColorFast135x240FocusStyle,
	// 160x128 (landscape)
	styles.ColorFast160x128Style,
	styles.ColorFast160x128BarsStyle,
	styles.ColorFast160x128FocusStyle,
	// 200x200 (square)
	styles.ColorFast200x200Style,
	styles.ColorFast200x200BarsStyle,
	styles.ColorFast200x200FocusStyle,
	// 240x240 (square)
	styles.ColorFast240x240Style,
	styles.ColorFast240x240BarsStyle,
	styles.ColorFast240x240FocusStyle,
	// 240x320 (portrait)
	styles.ColorFast240x320Style,
	styles.ColorFast240x320BarsStyle,
	styles.ColorFast240x320FocusStyle,
	// 320x240 (landscape)
	styles.ColorFast320x240Style,
	styles.ColorFast320x240BarsStyle,
	styles.ColorFast320x240FocusStyle,
	// 480x320 (landscape)
	styles.ColorFast480x320Style,
	styles.ColorFast480x320BarsStyle,
	styles.ColorFast480x320FocusStyle,
	// 800x480 (landscape)
	styles.ColorFast800x480Style,
	styles.ColorFast800x480BarsStyle,
	styles.ColorFast800x480FocusStyle,
	// 80x160 (portrait)
	styles.ColorFast80x160Style,
	styles.ColorFast80x160BarsStyle,
	styles.ColorFast80x160FocusStyle,
	// 128x160 (portrait)
	styles.ColorFast128x160Style,
	styles.ColorFast128x160BarsStyle,
	styles.ColorFast128x160FocusStyle,
	// 160x80 (landscape)
	styles.ColorFast160x80Style,
	styles.ColorFast160x80BarsStyle,
	styles.ColorFast160x80FocusStyle,
	// 240x135 (landscape)
	styles.ColorFast240x135Style,
	styles.ColorFast240x135BarsStyle,
	styles.ColorFast240x135FocusStyle,
	// 320x480 (portrait)
	styles.ColorFast320x480Style,
	styles.ColorFast320x480BarsStyle,
	styles.ColorFast320x480FocusStyle,
	// 480x800 (portrait)
	styles.ColorFast480x800Style,
	styles.ColorFast480x800BarsStyle,
	styles.ColorFast480x800FocusStyle,
	// 13x9 (LED matrix)
	styles.ColorFast13x9Style,
	styles.ColorFast13x9BarsStyle,
	styles.ColorFast13x9FocusStyle,
	// ColorSlow
	// 128x32 (tiny)
	styles.ColorSlow128x32Style,
	styles.ColorSlow128x32BarsStyle,
	styles.ColorSlow128x32FocusStyle,
	// 128x64 (landscape)
	styles.ColorSlow128x64Style,
	styles.ColorSlow128x64BarsStyle,
	styles.ColorSlow128x64FocusStyle,
	// 128x128 (square)
	styles.ColorSlow128x128Style,
	styles.ColorSlow128x128BarsStyle,
	styles.ColorSlow128x128FocusStyle,
	// 128x296 (portrait)
	styles.ColorSlow128x296Style,
	styles.ColorSlow128x296BarsStyle,
	styles.ColorSlow128x296FocusStyle,
	// 122x250 (portrait)
	styles.ColorSlow122x250Style,
	styles.ColorSlow122x250BarsStyle,
	styles.ColorSlow122x250FocusStyle,
	// 135x240 (portrait)
	styles.ColorSlow135x240Style,
	styles.ColorSlow135x240BarsStyle,
	styles.ColorSlow135x240FocusStyle,
	// 160x128 (landscape)
	styles.ColorSlow160x128Style,
	styles.ColorSlow160x128BarsStyle,
	styles.ColorSlow160x128FocusStyle,
	// 200x200 (square)
	styles.ColorSlow200x200Style,
	styles.ColorSlow200x200BarsStyle,
	styles.ColorSlow200x200FocusStyle,
	// 240x240 (square)
	styles.ColorSlow240x240Style,
	styles.ColorSlow240x240BarsStyle,
	styles.ColorSlow240x240FocusStyle,
	// 240x320 (portrait)
	styles.ColorSlow240x320Style,
	styles.ColorSlow240x320BarsStyle,
	styles.ColorSlow240x320FocusStyle,
	// 320x240 (landscape)
	styles.ColorSlow320x240Style,
	styles.ColorSlow320x240BarsStyle,
	styles.ColorSlow320x240FocusStyle,
	// 480x320 (landscape)
	styles.ColorSlow480x320Style,
	styles.ColorSlow480x320BarsStyle,
	styles.ColorSlow480x320FocusStyle,
	// 800x480 (landscape)
	styles.ColorSlow800x480Style,
	styles.ColorSlow800x480BarsStyle,
	styles.ColorSlow800x480FocusStyle,
	// 32x128 (tiny)
	styles.ColorSlow32x128Style,
	styles.ColorSlow32x128BarsStyle,
	styles.ColorSlow32x128FocusStyle,
	// 64x128 (portrait)
	styles.ColorSlow64x128Style,
	styles.ColorSlow64x128BarsStyle,
	styles.ColorSlow64x128FocusStyle,
	// 80x160 (portrait)
	styles.ColorSlow80x160Style,
	styles.ColorSlow80x160BarsStyle,
	styles.ColorSlow80x160FocusStyle,
	// 104x212 (portrait)
	styles.ColorSlow104x212Style,
	styles.ColorSlow104x212BarsStyle,
	styles.ColorSlow104x212FocusStyle,
	// 128x160 (portrait)
	styles.ColorSlow128x160Style,
	styles.ColorSlow128x160BarsStyle,
	styles.ColorSlow128x160FocusStyle,
	// 160x80 (landscape)
	styles.ColorSlow160x80Style,
	styles.ColorSlow160x80BarsStyle,
	styles.ColorSlow160x80FocusStyle,
	// 176x264 (portrait)
	styles.ColorSlow176x264Style,
	styles.ColorSlow176x264BarsStyle,
	styles.ColorSlow176x264FocusStyle,
	// 212x104 (landscape)
	styles.ColorSlow212x104Style,
	styles.ColorSlow212x104BarsStyle,
	styles.ColorSlow212x104FocusStyle,
	// 240x135 (landscape)
	styles.ColorSlow240x135Style,
	styles.ColorSlow240x135BarsStyle,
	styles.ColorSlow240x135FocusStyle,
	// 250x122 (landscape)
	styles.ColorSlow250x122Style,
	styles.ColorSlow250x122BarsStyle,
	styles.ColorSlow250x122FocusStyle,
	// 264x176 (landscape)
	styles.ColorSlow264x176Style,
	styles.ColorSlow264x176BarsStyle,
	styles.ColorSlow264x176FocusStyle,
	// 296x128 (landscape)
	styles.ColorSlow296x128Style,
	styles.ColorSlow296x128BarsStyle,
	styles.ColorSlow296x128FocusStyle,
	// 300x400 (portrait)
	styles.ColorSlow300x400Style,
	styles.ColorSlow300x400BarsStyle,
	styles.ColorSlow300x400FocusStyle,
	// 320x480 (portrait)
	styles.ColorSlow320x480Style,
	styles.ColorSlow320x480BarsStyle,
	styles.ColorSlow320x480FocusStyle,
	// 400x300 (landscape)
	styles.ColorSlow400x300Style,
	styles.ColorSlow400x300BarsStyle,
	styles.ColorSlow400x300FocusStyle,
	// 480x800 (portrait)
	styles.ColorSlow480x800Style,
	styles.ColorSlow480x800BarsStyle,
	styles.ColorSlow480x800FocusStyle,
)
