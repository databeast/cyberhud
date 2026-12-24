package vumeter

import (
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/displaymodes/vumeter/source"
	"github.com/databeast/cyberhud/displaymodes/vumeter/styles"
)

// vumeterRegistry is the per-mode style registry for the vumeter display mode,
// grouped by capability, then resolution (fitness tie-break order). Each
// panel has the plain style (segmented LEDs, the default presentation) and its
// "bar" and "needle" sub-styles.
var vumeterRegistry = style.NewRegistry[source.Snapshot](
	//  MonoSlow
	// 32x128
	styles.MonoSlow32x128Style,
	styles.MonoSlow32x128BarStyle,
	styles.MonoSlow32x128NeedleStyle,
	// 64x128
	styles.MonoSlow64x128Style,
	styles.MonoSlow64x128BarStyle,
	styles.MonoSlow64x128NeedleStyle,
	// 80x160
	styles.MonoSlow80x160Style,
	styles.MonoSlow80x160BarStyle,
	styles.MonoSlow80x160NeedleStyle,
	// 104x212
	styles.MonoSlow104x212Style,
	styles.MonoSlow104x212BarStyle,
	styles.MonoSlow104x212NeedleStyle,
	// 122x250
	styles.MonoSlow122x250Style,
	styles.MonoSlow122x250BarStyle,
	styles.MonoSlow122x250NeedleStyle,
	// 128x32
	styles.MonoSlow128x32Style,
	styles.MonoSlow128x32BarStyle,
	styles.MonoSlow128x32NeedleStyle,
	// 128x64
	styles.MonoSlow128x64Style,
	styles.MonoSlow128x64BarStyle,
	styles.MonoSlow128x64NeedleStyle,
	// 128x128
	styles.MonoSlow128x128Style,
	styles.MonoSlow128x128BarStyle,
	styles.MonoSlow128x128NeedleStyle,
	// 128x160
	styles.MonoSlow128x160Style,
	styles.MonoSlow128x160BarStyle,
	styles.MonoSlow128x160NeedleStyle,
	// 128x296
	styles.MonoSlow128x296Style,
	styles.MonoSlow128x296BarStyle,
	styles.MonoSlow128x296NeedleStyle,
	// 135x240
	styles.MonoSlow135x240Style,
	styles.MonoSlow135x240BarStyle,
	styles.MonoSlow135x240NeedleStyle,
	// 160x80
	styles.MonoSlow160x80Style,
	styles.MonoSlow160x80BarStyle,
	styles.MonoSlow160x80NeedleStyle,
	// 160x128
	styles.MonoSlow160x128Style,
	styles.MonoSlow160x128BarStyle,
	styles.MonoSlow160x128NeedleStyle,
	// 176x264
	styles.MonoSlow176x264Style,
	styles.MonoSlow176x264BarStyle,
	styles.MonoSlow176x264NeedleStyle,
	// 200x200
	styles.MonoSlow200x200Style,
	styles.MonoSlow200x200BarStyle,
	styles.MonoSlow200x200NeedleStyle,
	// 212x104
	styles.MonoSlow212x104Style,
	styles.MonoSlow212x104BarStyle,
	styles.MonoSlow212x104NeedleStyle,
	// 240x135
	styles.MonoSlow240x135Style,
	styles.MonoSlow240x135BarStyle,
	styles.MonoSlow240x135NeedleStyle,
	// 240x240
	styles.MonoSlow240x240Style,
	styles.MonoSlow240x240BarStyle,
	styles.MonoSlow240x240NeedleStyle,
	// 240x320
	styles.MonoSlow240x320Style,
	styles.MonoSlow240x320BarStyle,
	styles.MonoSlow240x320NeedleStyle,
	// 250x122
	styles.MonoSlow250x122Style,
	styles.MonoSlow250x122BarStyle,
	styles.MonoSlow250x122NeedleStyle,
	// 264x176
	styles.MonoSlow264x176Style,
	styles.MonoSlow264x176BarStyle,
	styles.MonoSlow264x176NeedleStyle,
	// 296x128
	styles.MonoSlow296x128Style,
	styles.MonoSlow296x128BarStyle,
	styles.MonoSlow296x128NeedleStyle,
	// 300x400
	styles.MonoSlow300x400Style,
	styles.MonoSlow300x400BarStyle,
	styles.MonoSlow300x400NeedleStyle,
	// 320x240
	styles.MonoSlow320x240Style,
	styles.MonoSlow320x240BarStyle,
	styles.MonoSlow320x240NeedleStyle,
	// 320x480
	styles.MonoSlow320x480Style,
	styles.MonoSlow320x480BarStyle,
	styles.MonoSlow320x480NeedleStyle,
	// 400x300
	styles.MonoSlow400x300Style,
	styles.MonoSlow400x300BarStyle,
	styles.MonoSlow400x300NeedleStyle,
	// 480x320
	styles.MonoSlow480x320Style,
	styles.MonoSlow480x320BarStyle,
	styles.MonoSlow480x320NeedleStyle,
	// 480x800
	styles.MonoSlow480x800Style,
	styles.MonoSlow480x800BarStyle,
	styles.MonoSlow480x800NeedleStyle,
	// 800x480
	styles.MonoSlow800x480Style,
	styles.MonoSlow800x480BarStyle,
	styles.MonoSlow800x480NeedleStyle,
	//  MonoFast
	// 32x128
	styles.MonoFast32x128Style,
	styles.MonoFast32x128BarStyle,
	styles.MonoFast32x128NeedleStyle,
	// 64x128
	styles.MonoFast64x128Style,
	styles.MonoFast64x128BarStyle,
	styles.MonoFast64x128NeedleStyle,
	// 80x160
	styles.MonoFast80x160Style,
	styles.MonoFast80x160BarStyle,
	styles.MonoFast80x160NeedleStyle,
	// 104x212
	styles.MonoFast104x212Style,
	styles.MonoFast104x212BarStyle,
	styles.MonoFast104x212NeedleStyle,
	// 122x250
	styles.MonoFast122x250Style,
	styles.MonoFast122x250BarStyle,
	styles.MonoFast122x250NeedleStyle,
	// 128x32
	styles.MonoFast128x32Style,
	styles.MonoFast128x32BarStyle,
	styles.MonoFast128x32NeedleStyle,
	// 128x64
	styles.MonoFast128x64Style,
	styles.MonoFast128x64BarStyle,
	styles.MonoFast128x64NeedleStyle,
	// 128x128
	styles.MonoFast128x128Style,
	styles.MonoFast128x128BarStyle,
	styles.MonoFast128x128NeedleStyle,
	// 128x160
	styles.MonoFast128x160Style,
	styles.MonoFast128x160BarStyle,
	styles.MonoFast128x160NeedleStyle,
	// 128x296
	styles.MonoFast128x296Style,
	styles.MonoFast128x296BarStyle,
	styles.MonoFast128x296NeedleStyle,
	// 135x240
	styles.MonoFast135x240Style,
	styles.MonoFast135x240BarStyle,
	styles.MonoFast135x240NeedleStyle,
	// 160x80
	styles.MonoFast160x80Style,
	styles.MonoFast160x80BarStyle,
	styles.MonoFast160x80NeedleStyle,
	// 160x128
	styles.MonoFast160x128Style,
	styles.MonoFast160x128BarStyle,
	styles.MonoFast160x128NeedleStyle,
	// 176x264
	styles.MonoFast176x264Style,
	styles.MonoFast176x264BarStyle,
	styles.MonoFast176x264NeedleStyle,
	// 200x200
	styles.MonoFast200x200Style,
	styles.MonoFast200x200BarStyle,
	styles.MonoFast200x200NeedleStyle,
	// 212x104
	styles.MonoFast212x104Style,
	styles.MonoFast212x104BarStyle,
	styles.MonoFast212x104NeedleStyle,
	// 240x135
	styles.MonoFast240x135Style,
	styles.MonoFast240x135BarStyle,
	styles.MonoFast240x135NeedleStyle,
	// 240x240
	styles.MonoFast240x240Style,
	styles.MonoFast240x240BarStyle,
	styles.MonoFast240x240NeedleStyle,
	// 240x320
	styles.MonoFast240x320Style,
	styles.MonoFast240x320BarStyle,
	styles.MonoFast240x320NeedleStyle,
	// 250x122
	styles.MonoFast250x122Style,
	styles.MonoFast250x122BarStyle,
	styles.MonoFast250x122NeedleStyle,
	// 264x176
	styles.MonoFast264x176Style,
	styles.MonoFast264x176BarStyle,
	styles.MonoFast264x176NeedleStyle,
	// 296x128
	styles.MonoFast296x128Style,
	styles.MonoFast296x128BarStyle,
	styles.MonoFast296x128NeedleStyle,
	// 300x400
	styles.MonoFast300x400Style,
	styles.MonoFast300x400BarStyle,
	styles.MonoFast300x400NeedleStyle,
	// 320x240
	styles.MonoFast320x240Style,
	styles.MonoFast320x240BarStyle,
	styles.MonoFast320x240NeedleStyle,
	// 320x480
	styles.MonoFast320x480Style,
	styles.MonoFast320x480BarStyle,
	styles.MonoFast320x480NeedleStyle,
	// 400x300
	styles.MonoFast400x300Style,
	styles.MonoFast400x300BarStyle,
	styles.MonoFast400x300NeedleStyle,
	// 480x320
	styles.MonoFast480x320Style,
	styles.MonoFast480x320BarStyle,
	styles.MonoFast480x320NeedleStyle,
	// 480x800
	styles.MonoFast480x800Style,
	styles.MonoFast480x800BarStyle,
	styles.MonoFast480x800NeedleStyle,
	// 800x480
	styles.MonoFast800x480Style,
	styles.MonoFast800x480BarStyle,
	styles.MonoFast800x480NeedleStyle,
	//  GrayscaleSlow
	// 32x128
	styles.GrayscaleSlow32x128Style,
	styles.GrayscaleSlow32x128BarStyle,
	styles.GrayscaleSlow32x128NeedleStyle,
	// 64x128
	styles.GrayscaleSlow64x128Style,
	styles.GrayscaleSlow64x128BarStyle,
	styles.GrayscaleSlow64x128NeedleStyle,
	// 80x160
	styles.GrayscaleSlow80x160Style,
	styles.GrayscaleSlow80x160BarStyle,
	styles.GrayscaleSlow80x160NeedleStyle,
	// 104x212
	styles.GrayscaleSlow104x212Style,
	styles.GrayscaleSlow104x212BarStyle,
	styles.GrayscaleSlow104x212NeedleStyle,
	// 122x250
	styles.GrayscaleSlow122x250Style,
	styles.GrayscaleSlow122x250BarStyle,
	styles.GrayscaleSlow122x250NeedleStyle,
	// 128x32
	styles.GrayscaleSlow128x32Style,
	styles.GrayscaleSlow128x32BarStyle,
	styles.GrayscaleSlow128x32NeedleStyle,
	// 128x64
	styles.GrayscaleSlow128x64Style,
	styles.GrayscaleSlow128x64BarStyle,
	styles.GrayscaleSlow128x64NeedleStyle,
	// 128x128
	styles.GrayscaleSlow128x128Style,
	styles.GrayscaleSlow128x128BarStyle,
	styles.GrayscaleSlow128x128NeedleStyle,
	// 128x160
	styles.GrayscaleSlow128x160Style,
	styles.GrayscaleSlow128x160BarStyle,
	styles.GrayscaleSlow128x160NeedleStyle,
	// 128x296
	styles.GrayscaleSlow128x296Style,
	styles.GrayscaleSlow128x296BarStyle,
	styles.GrayscaleSlow128x296NeedleStyle,
	// 135x240
	styles.GrayscaleSlow135x240Style,
	styles.GrayscaleSlow135x240BarStyle,
	styles.GrayscaleSlow135x240NeedleStyle,
	// 160x80
	styles.GrayscaleSlow160x80Style,
	styles.GrayscaleSlow160x80BarStyle,
	styles.GrayscaleSlow160x80NeedleStyle,
	// 160x128
	styles.GrayscaleSlow160x128Style,
	styles.GrayscaleSlow160x128BarStyle,
	styles.GrayscaleSlow160x128NeedleStyle,
	// 176x264
	styles.GrayscaleSlow176x264Style,
	styles.GrayscaleSlow176x264BarStyle,
	styles.GrayscaleSlow176x264NeedleStyle,
	// 200x200
	styles.GrayscaleSlow200x200Style,
	styles.GrayscaleSlow200x200BarStyle,
	styles.GrayscaleSlow200x200NeedleStyle,
	// 212x104
	styles.GrayscaleSlow212x104Style,
	styles.GrayscaleSlow212x104BarStyle,
	styles.GrayscaleSlow212x104NeedleStyle,
	// 240x135
	styles.GrayscaleSlow240x135Style,
	styles.GrayscaleSlow240x135BarStyle,
	styles.GrayscaleSlow240x135NeedleStyle,
	// 240x240
	styles.GrayscaleSlow240x240Style,
	styles.GrayscaleSlow240x240BarStyle,
	styles.GrayscaleSlow240x240NeedleStyle,
	// 240x320
	styles.GrayscaleSlow240x320Style,
	styles.GrayscaleSlow240x320BarStyle,
	styles.GrayscaleSlow240x320NeedleStyle,
	// 250x122
	styles.GrayscaleSlow250x122Style,
	styles.GrayscaleSlow250x122BarStyle,
	styles.GrayscaleSlow250x122NeedleStyle,
	// 264x176
	styles.GrayscaleSlow264x176Style,
	styles.GrayscaleSlow264x176BarStyle,
	styles.GrayscaleSlow264x176NeedleStyle,
	// 296x128
	styles.GrayscaleSlow296x128Style,
	styles.GrayscaleSlow296x128BarStyle,
	styles.GrayscaleSlow296x128NeedleStyle,
	// 300x400
	styles.GrayscaleSlow300x400Style,
	styles.GrayscaleSlow300x400BarStyle,
	styles.GrayscaleSlow300x400NeedleStyle,
	// 320x240
	styles.GrayscaleSlow320x240Style,
	styles.GrayscaleSlow320x240BarStyle,
	styles.GrayscaleSlow320x240NeedleStyle,
	// 320x480
	styles.GrayscaleSlow320x480Style,
	styles.GrayscaleSlow320x480BarStyle,
	styles.GrayscaleSlow320x480NeedleStyle,
	// 400x300
	styles.GrayscaleSlow400x300Style,
	styles.GrayscaleSlow400x300BarStyle,
	styles.GrayscaleSlow400x300NeedleStyle,
	// 480x320
	styles.GrayscaleSlow480x320Style,
	styles.GrayscaleSlow480x320BarStyle,
	styles.GrayscaleSlow480x320NeedleStyle,
	// 480x800
	styles.GrayscaleSlow480x800Style,
	styles.GrayscaleSlow480x800BarStyle,
	styles.GrayscaleSlow480x800NeedleStyle,
	// 800x480
	styles.GrayscaleSlow800x480Style,
	styles.GrayscaleSlow800x480BarStyle,
	styles.GrayscaleSlow800x480NeedleStyle,
	//  GrayscaleFast
	// 32x128
	styles.GrayscaleFast32x128Style,
	styles.GrayscaleFast32x128BarStyle,
	styles.GrayscaleFast32x128NeedleStyle,
	// 64x128
	styles.GrayscaleFast64x128Style,
	styles.GrayscaleFast64x128BarStyle,
	styles.GrayscaleFast64x128NeedleStyle,
	// 80x160
	styles.GrayscaleFast80x160Style,
	styles.GrayscaleFast80x160BarStyle,
	styles.GrayscaleFast80x160NeedleStyle,
	// 104x212
	styles.GrayscaleFast104x212Style,
	styles.GrayscaleFast104x212BarStyle,
	styles.GrayscaleFast104x212NeedleStyle,
	// 122x250
	styles.GrayscaleFast122x250Style,
	styles.GrayscaleFast122x250BarStyle,
	styles.GrayscaleFast122x250NeedleStyle,
	// 128x32
	styles.GrayscaleFast128x32Style,
	styles.GrayscaleFast128x32BarStyle,
	styles.GrayscaleFast128x32NeedleStyle,
	// 128x64
	styles.GrayscaleFast128x64Style,
	styles.GrayscaleFast128x64BarStyle,
	styles.GrayscaleFast128x64NeedleStyle,
	// 128x128
	styles.GrayscaleFast128x128Style,
	styles.GrayscaleFast128x128BarStyle,
	styles.GrayscaleFast128x128NeedleStyle,
	// 128x160
	styles.GrayscaleFast128x160Style,
	styles.GrayscaleFast128x160BarStyle,
	styles.GrayscaleFast128x160NeedleStyle,
	// 128x296
	styles.GrayscaleFast128x296Style,
	styles.GrayscaleFast128x296BarStyle,
	styles.GrayscaleFast128x296NeedleStyle,
	// 135x240
	styles.GrayscaleFast135x240Style,
	styles.GrayscaleFast135x240BarStyle,
	styles.GrayscaleFast135x240NeedleStyle,
	// 160x80
	styles.GrayscaleFast160x80Style,
	styles.GrayscaleFast160x80BarStyle,
	styles.GrayscaleFast160x80NeedleStyle,
	// 160x128
	styles.GrayscaleFast160x128Style,
	styles.GrayscaleFast160x128BarStyle,
	styles.GrayscaleFast160x128NeedleStyle,
	// 176x264
	styles.GrayscaleFast176x264Style,
	styles.GrayscaleFast176x264BarStyle,
	styles.GrayscaleFast176x264NeedleStyle,
	// 200x200
	styles.GrayscaleFast200x200Style,
	styles.GrayscaleFast200x200BarStyle,
	styles.GrayscaleFast200x200NeedleStyle,
	// 212x104
	styles.GrayscaleFast212x104Style,
	styles.GrayscaleFast212x104BarStyle,
	styles.GrayscaleFast212x104NeedleStyle,
	// 240x135
	styles.GrayscaleFast240x135Style,
	styles.GrayscaleFast240x135BarStyle,
	styles.GrayscaleFast240x135NeedleStyle,
	// 240x240
	styles.GrayscaleFast240x240Style,
	styles.GrayscaleFast240x240BarStyle,
	styles.GrayscaleFast240x240NeedleStyle,
	// 240x320
	styles.GrayscaleFast240x320Style,
	styles.GrayscaleFast240x320BarStyle,
	styles.GrayscaleFast240x320NeedleStyle,
	// 250x122
	styles.GrayscaleFast250x122Style,
	styles.GrayscaleFast250x122BarStyle,
	styles.GrayscaleFast250x122NeedleStyle,
	// 264x176
	styles.GrayscaleFast264x176Style,
	styles.GrayscaleFast264x176BarStyle,
	styles.GrayscaleFast264x176NeedleStyle,
	// 296x128
	styles.GrayscaleFast296x128Style,
	styles.GrayscaleFast296x128BarStyle,
	styles.GrayscaleFast296x128NeedleStyle,
	// 300x400
	styles.GrayscaleFast300x400Style,
	styles.GrayscaleFast300x400BarStyle,
	styles.GrayscaleFast300x400NeedleStyle,
	// 320x240
	styles.GrayscaleFast320x240Style,
	styles.GrayscaleFast320x240BarStyle,
	styles.GrayscaleFast320x240NeedleStyle,
	// 320x480
	styles.GrayscaleFast320x480Style,
	styles.GrayscaleFast320x480BarStyle,
	styles.GrayscaleFast320x480NeedleStyle,
	// 400x300
	styles.GrayscaleFast400x300Style,
	styles.GrayscaleFast400x300BarStyle,
	styles.GrayscaleFast400x300NeedleStyle,
	// 480x320
	styles.GrayscaleFast480x320Style,
	styles.GrayscaleFast480x320BarStyle,
	styles.GrayscaleFast480x320NeedleStyle,
	// 480x800
	styles.GrayscaleFast480x800Style,
	styles.GrayscaleFast480x800BarStyle,
	styles.GrayscaleFast480x800NeedleStyle,
	// 800x480
	styles.GrayscaleFast800x480Style,
	styles.GrayscaleFast800x480BarStyle,
	styles.GrayscaleFast800x480NeedleStyle,
	//  ColorSlow
	// 32x128
	styles.ColorSlow32x128Style,
	styles.ColorSlow32x128BarStyle,
	styles.ColorSlow32x128NeedleStyle,
	// 64x128
	styles.ColorSlow64x128Style,
	styles.ColorSlow64x128BarStyle,
	styles.ColorSlow64x128NeedleStyle,
	// 80x160
	styles.ColorSlow80x160Style,
	styles.ColorSlow80x160BarStyle,
	styles.ColorSlow80x160NeedleStyle,
	// 104x212
	styles.ColorSlow104x212Style,
	styles.ColorSlow104x212BarStyle,
	styles.ColorSlow104x212NeedleStyle,
	// 122x250
	styles.ColorSlow122x250Style,
	styles.ColorSlow122x250BarStyle,
	styles.ColorSlow122x250NeedleStyle,
	// 128x32
	styles.ColorSlow128x32Style,
	styles.ColorSlow128x32BarStyle,
	styles.ColorSlow128x32NeedleStyle,
	// 128x64
	styles.ColorSlow128x64Style,
	styles.ColorSlow128x64BarStyle,
	styles.ColorSlow128x64NeedleStyle,
	// 128x128
	styles.ColorSlow128x128Style,
	styles.ColorSlow128x128BarStyle,
	styles.ColorSlow128x128NeedleStyle,
	// 128x160
	styles.ColorSlow128x160Style,
	styles.ColorSlow128x160BarStyle,
	styles.ColorSlow128x160NeedleStyle,
	// 128x296
	styles.ColorSlow128x296Style,
	styles.ColorSlow128x296BarStyle,
	styles.ColorSlow128x296NeedleStyle,
	// 135x240
	styles.ColorSlow135x240Style,
	styles.ColorSlow135x240BarStyle,
	styles.ColorSlow135x240NeedleStyle,
	// 160x80
	styles.ColorSlow160x80Style,
	styles.ColorSlow160x80BarStyle,
	styles.ColorSlow160x80NeedleStyle,
	// 160x128
	styles.ColorSlow160x128Style,
	styles.ColorSlow160x128BarStyle,
	styles.ColorSlow160x128NeedleStyle,
	// 176x264
	styles.ColorSlow176x264Style,
	styles.ColorSlow176x264BarStyle,
	styles.ColorSlow176x264NeedleStyle,
	// 200x200
	styles.ColorSlow200x200Style,
	styles.ColorSlow200x200BarStyle,
	styles.ColorSlow200x200NeedleStyle,
	// 212x104
	styles.ColorSlow212x104Style,
	styles.ColorSlow212x104BarStyle,
	styles.ColorSlow212x104NeedleStyle,
	// 240x135
	styles.ColorSlow240x135Style,
	styles.ColorSlow240x135BarStyle,
	styles.ColorSlow240x135NeedleStyle,
	// 240x240
	styles.ColorSlow240x240Style,
	styles.ColorSlow240x240BarStyle,
	styles.ColorSlow240x240NeedleStyle,
	// 240x320
	styles.ColorSlow240x320Style,
	styles.ColorSlow240x320BarStyle,
	styles.ColorSlow240x320NeedleStyle,
	// 250x122
	styles.ColorSlow250x122Style,
	styles.ColorSlow250x122BarStyle,
	styles.ColorSlow250x122NeedleStyle,
	// 264x176
	styles.ColorSlow264x176Style,
	styles.ColorSlow264x176BarStyle,
	styles.ColorSlow264x176NeedleStyle,
	// 296x128
	styles.ColorSlow296x128Style,
	styles.ColorSlow296x128BarStyle,
	styles.ColorSlow296x128NeedleStyle,
	// 300x400
	styles.ColorSlow300x400Style,
	styles.ColorSlow300x400BarStyle,
	styles.ColorSlow300x400NeedleStyle,
	// 320x240
	styles.ColorSlow320x240Style,
	styles.ColorSlow320x240BarStyle,
	styles.ColorSlow320x240NeedleStyle,
	// 320x480
	styles.ColorSlow320x480Style,
	styles.ColorSlow320x480BarStyle,
	styles.ColorSlow320x480NeedleStyle,
	// 400x300
	styles.ColorSlow400x300Style,
	styles.ColorSlow400x300BarStyle,
	styles.ColorSlow400x300NeedleStyle,
	// 480x320
	styles.ColorSlow480x320Style,
	styles.ColorSlow480x320BarStyle,
	styles.ColorSlow480x320NeedleStyle,
	// 480x800
	styles.ColorSlow480x800Style,
	styles.ColorSlow480x800BarStyle,
	styles.ColorSlow480x800NeedleStyle,
	// 800x480
	styles.ColorSlow800x480Style,
	styles.ColorSlow800x480BarStyle,
	styles.ColorSlow800x480NeedleStyle,
	//  ColorFast
	// 32x128
	styles.ColorFast32x128Style,
	styles.ColorFast32x128BarStyle,
	styles.ColorFast32x128NeedleStyle,
	// 64x128
	styles.ColorFast64x128Style,
	styles.ColorFast64x128BarStyle,
	styles.ColorFast64x128NeedleStyle,
	// 80x160
	styles.ColorFast80x160Style,
	styles.ColorFast80x160BarStyle,
	styles.ColorFast80x160NeedleStyle,
	// 104x212
	styles.ColorFast104x212Style,
	styles.ColorFast104x212BarStyle,
	styles.ColorFast104x212NeedleStyle,
	// 122x250
	styles.ColorFast122x250Style,
	styles.ColorFast122x250BarStyle,
	styles.ColorFast122x250NeedleStyle,
	// 128x32
	styles.ColorFast128x32Style,
	styles.ColorFast128x32BarStyle,
	styles.ColorFast128x32NeedleStyle,
	// 128x64
	styles.ColorFast128x64Style,
	styles.ColorFast128x64BarStyle,
	styles.ColorFast128x64NeedleStyle,
	// 128x128
	styles.ColorFast128x128Style,
	styles.ColorFast128x128BarStyle,
	styles.ColorFast128x128NeedleStyle,
	// 128x160
	styles.ColorFast128x160Style,
	styles.ColorFast128x160BarStyle,
	styles.ColorFast128x160NeedleStyle,
	// 128x296
	styles.ColorFast128x296Style,
	styles.ColorFast128x296BarStyle,
	styles.ColorFast128x296NeedleStyle,
	// 135x240
	styles.ColorFast135x240Style,
	styles.ColorFast135x240BarStyle,
	styles.ColorFast135x240NeedleStyle,
	// 160x80
	styles.ColorFast160x80Style,
	styles.ColorFast160x80BarStyle,
	styles.ColorFast160x80NeedleStyle,
	// 160x128
	styles.ColorFast160x128Style,
	styles.ColorFast160x128BarStyle,
	styles.ColorFast160x128NeedleStyle,
	// 176x264
	styles.ColorFast176x264Style,
	styles.ColorFast176x264BarStyle,
	styles.ColorFast176x264NeedleStyle,
	// 200x200
	styles.ColorFast200x200Style,
	styles.ColorFast200x200BarStyle,
	styles.ColorFast200x200NeedleStyle,
	// 212x104
	styles.ColorFast212x104Style,
	styles.ColorFast212x104BarStyle,
	styles.ColorFast212x104NeedleStyle,
	// 240x135
	styles.ColorFast240x135Style,
	styles.ColorFast240x135BarStyle,
	styles.ColorFast240x135NeedleStyle,
	// 240x240
	styles.ColorFast240x240Style,
	styles.ColorFast240x240BarStyle,
	styles.ColorFast240x240NeedleStyle,
	// 240x320
	styles.ColorFast240x320Style,
	styles.ColorFast240x320BarStyle,
	styles.ColorFast240x320NeedleStyle,
	// 250x122
	styles.ColorFast250x122Style,
	styles.ColorFast250x122BarStyle,
	styles.ColorFast250x122NeedleStyle,
	// 264x176
	styles.ColorFast264x176Style,
	styles.ColorFast264x176BarStyle,
	styles.ColorFast264x176NeedleStyle,
	// 296x128
	styles.ColorFast296x128Style,
	styles.ColorFast296x128BarStyle,
	styles.ColorFast296x128NeedleStyle,
	// 300x400
	styles.ColorFast300x400Style,
	styles.ColorFast300x400BarStyle,
	styles.ColorFast300x400NeedleStyle,
	// 320x240
	styles.ColorFast320x240Style,
	styles.ColorFast320x240BarStyle,
	styles.ColorFast320x240NeedleStyle,
	// 320x480
	styles.ColorFast320x480Style,
	styles.ColorFast320x480BarStyle,
	styles.ColorFast320x480NeedleStyle,
	// 400x300
	styles.ColorFast400x300Style,
	styles.ColorFast400x300BarStyle,
	styles.ColorFast400x300NeedleStyle,
	// 480x320
	styles.ColorFast480x320Style,
	styles.ColorFast480x320BarStyle,
	styles.ColorFast480x320NeedleStyle,
	// 480x800
	styles.ColorFast480x800Style,
	styles.ColorFast480x800BarStyle,
	styles.ColorFast480x800NeedleStyle,
	// 800x480
	styles.ColorFast800x480Style,
	styles.ColorFast800x480BarStyle,
	styles.ColorFast800x480NeedleStyle,
)
