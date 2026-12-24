package styles

import "github.com/databeast/cyberhud/display/style"

// Nixie clock style declarations: the "nixie" sub-style at every panel size and
// capability, all built by nixieBuild (nixie.go). Mono panels and every slow
// panel draw flat tubes that hold still; fast grayscale and color panels draw
// glowing tubes that fade between figures, and declare the Cadence they need.
//
// Each entry is a hand-tweakable declaration: adjust its Params (Tier for the
// rows below the tubes, the Date and Weekday toggles) to tune one panel.

// MonoSlow nixie styles.
var MonoSlow32x128NixieStyle = styleDef{id: style.ID{Cap: style.MonoSlow, W: 32, H: 128, Sub: "nixie"}, p: Params{Nixie: true}}
var MonoSlow64x128NixieStyle = styleDef{id: style.ID{Cap: style.MonoSlow, W: 64, H: 128, Sub: "nixie"}, p: Params{Nixie: true}}
var MonoSlow80x160NixieStyle = styleDef{id: style.ID{Cap: style.MonoSlow, W: 80, H: 160, Sub: "nixie"}, p: Params{Nixie: true}}
var MonoSlow104x212NixieStyle = styleDef{id: style.ID{Cap: style.MonoSlow, W: 104, H: 212, Sub: "nixie"}, p: Params{Nixie: true}}
var MonoSlow122x250NixieStyle = styleDef{id: style.ID{Cap: style.MonoSlow, W: 122, H: 250, Sub: "nixie"}, p: Params{Nixie: true}}
var MonoSlow128x32NixieStyle = styleDef{id: style.ID{Cap: style.MonoSlow, W: 128, H: 32, Sub: "nixie"}, p: Params{Nixie: true}}
var MonoSlow128x64NixieStyle = styleDef{id: style.ID{Cap: style.MonoSlow, W: 128, H: 64, Sub: "nixie"}, p: Params{Nixie: true}}
var MonoSlow128x128NixieStyle = styleDef{id: style.ID{Cap: style.MonoSlow, W: 128, H: 128, Sub: "nixie"}, p: Params{Nixie: true}}
var MonoSlow128x160NixieStyle = styleDef{id: style.ID{Cap: style.MonoSlow, W: 128, H: 160, Sub: "nixie"}, p: Params{Nixie: true}}
var MonoSlow128x296NixieStyle = styleDef{id: style.ID{Cap: style.MonoSlow, W: 128, H: 296, Sub: "nixie"}, p: Params{Nixie: true}}
var MonoSlow135x240NixieStyle = styleDef{id: style.ID{Cap: style.MonoSlow, W: 135, H: 240, Sub: "nixie"}, p: Params{Nixie: true}}
var MonoSlow160x80NixieStyle = styleDef{id: style.ID{Cap: style.MonoSlow, W: 160, H: 80, Sub: "nixie"}, p: Params{Nixie: true}}
var MonoSlow160x128NixieStyle = styleDef{id: style.ID{Cap: style.MonoSlow, W: 160, H: 128, Sub: "nixie"}, p: Params{Nixie: true}}
var MonoSlow176x264NixieStyle = styleDef{id: style.ID{Cap: style.MonoSlow, W: 176, H: 264, Sub: "nixie"}, p: Params{Nixie: true}}
var MonoSlow200x200NixieStyle = styleDef{id: style.ID{Cap: style.MonoSlow, W: 200, H: 200, Sub: "nixie"}, p: Params{Nixie: true}}
var MonoSlow212x104NixieStyle = styleDef{id: style.ID{Cap: style.MonoSlow, W: 212, H: 104, Sub: "nixie"}, p: Params{Nixie: true}}
var MonoSlow240x135NixieStyle = styleDef{id: style.ID{Cap: style.MonoSlow, W: 240, H: 135, Sub: "nixie"}, p: Params{Nixie: true}}
var MonoSlow240x240NixieStyle = styleDef{id: style.ID{Cap: style.MonoSlow, W: 240, H: 240, Sub: "nixie"}, p: Params{Nixie: true}}
var MonoSlow240x320NixieStyle = styleDef{id: style.ID{Cap: style.MonoSlow, W: 240, H: 320, Sub: "nixie"}, p: Params{Nixie: true}}
var MonoSlow250x122NixieStyle = styleDef{id: style.ID{Cap: style.MonoSlow, W: 250, H: 122, Sub: "nixie"}, p: Params{Nixie: true}}
var MonoSlow264x176NixieStyle = styleDef{id: style.ID{Cap: style.MonoSlow, W: 264, H: 176, Sub: "nixie"}, p: Params{Nixie: true}}
var MonoSlow296x128NixieStyle = styleDef{id: style.ID{Cap: style.MonoSlow, W: 296, H: 128, Sub: "nixie"}, p: Params{Nixie: true}}
var MonoSlow300x400NixieStyle = styleDef{id: style.ID{Cap: style.MonoSlow, W: 300, H: 400, Sub: "nixie"}, p: Params{Nixie: true}}
var MonoSlow320x240NixieStyle = styleDef{id: style.ID{Cap: style.MonoSlow, W: 320, H: 240, Sub: "nixie"}, p: Params{Nixie: true}}
var MonoSlow320x480NixieStyle = styleDef{id: style.ID{Cap: style.MonoSlow, W: 320, H: 480, Sub: "nixie"}, p: Params{Nixie: true}}
var MonoSlow400x300NixieStyle = styleDef{id: style.ID{Cap: style.MonoSlow, W: 400, H: 300, Sub: "nixie"}, p: Params{Nixie: true}}
var MonoSlow480x320NixieStyle = styleDef{id: style.ID{Cap: style.MonoSlow, W: 480, H: 320, Sub: "nixie"}, p: Params{Nixie: true}}
var MonoSlow480x800NixieStyle = styleDef{id: style.ID{Cap: style.MonoSlow, W: 480, H: 800, Sub: "nixie"}, p: Params{Nixie: true}}
var MonoSlow800x480NixieStyle = styleDef{id: style.ID{Cap: style.MonoSlow, W: 800, H: 480, Sub: "nixie"}, p: Params{Nixie: true}}

// MonoFast nixie styles. The 400x240 memory LCD is a mono-fast size of its own.
var MonoFast32x128NixieStyle = styleDef{id: style.ID{Cap: style.MonoFast, W: 32, H: 128, Sub: "nixie"}, p: Params{Nixie: true, Fast: true}}
var MonoFast64x128NixieStyle = styleDef{id: style.ID{Cap: style.MonoFast, W: 64, H: 128, Sub: "nixie"}, p: Params{Nixie: true, Fast: true}}
var MonoFast80x160NixieStyle = styleDef{id: style.ID{Cap: style.MonoFast, W: 80, H: 160, Sub: "nixie"}, p: Params{Nixie: true, Fast: true}}
var MonoFast104x212NixieStyle = styleDef{id: style.ID{Cap: style.MonoFast, W: 104, H: 212, Sub: "nixie"}, p: Params{Nixie: true, Fast: true}}
var MonoFast122x250NixieStyle = styleDef{id: style.ID{Cap: style.MonoFast, W: 122, H: 250, Sub: "nixie"}, p: Params{Nixie: true, Fast: true}}
var MonoFast128x32NixieStyle = styleDef{id: style.ID{Cap: style.MonoFast, W: 128, H: 32, Sub: "nixie"}, p: Params{Nixie: true, Fast: true}}
var MonoFast128x64NixieStyle = styleDef{id: style.ID{Cap: style.MonoFast, W: 128, H: 64, Sub: "nixie"}, p: Params{Nixie: true, Fast: true}}
var MonoFast128x128NixieStyle = styleDef{id: style.ID{Cap: style.MonoFast, W: 128, H: 128, Sub: "nixie"}, p: Params{Nixie: true, Fast: true}}
var MonoFast128x160NixieStyle = styleDef{id: style.ID{Cap: style.MonoFast, W: 128, H: 160, Sub: "nixie"}, p: Params{Nixie: true, Fast: true}}
var MonoFast128x296NixieStyle = styleDef{id: style.ID{Cap: style.MonoFast, W: 128, H: 296, Sub: "nixie"}, p: Params{Nixie: true, Fast: true}}
var MonoFast135x240NixieStyle = styleDef{id: style.ID{Cap: style.MonoFast, W: 135, H: 240, Sub: "nixie"}, p: Params{Nixie: true, Fast: true}}
var MonoFast160x80NixieStyle = styleDef{id: style.ID{Cap: style.MonoFast, W: 160, H: 80, Sub: "nixie"}, p: Params{Nixie: true, Fast: true}}
var MonoFast160x128NixieStyle = styleDef{id: style.ID{Cap: style.MonoFast, W: 160, H: 128, Sub: "nixie"}, p: Params{Nixie: true, Fast: true}}
var MonoFast176x264NixieStyle = styleDef{id: style.ID{Cap: style.MonoFast, W: 176, H: 264, Sub: "nixie"}, p: Params{Nixie: true, Fast: true}}
var MonoFast200x200NixieStyle = styleDef{id: style.ID{Cap: style.MonoFast, W: 200, H: 200, Sub: "nixie"}, p: Params{Nixie: true, Fast: true}}
var MonoFast212x104NixieStyle = styleDef{id: style.ID{Cap: style.MonoFast, W: 212, H: 104, Sub: "nixie"}, p: Params{Nixie: true, Fast: true}}
var MonoFast240x135NixieStyle = styleDef{id: style.ID{Cap: style.MonoFast, W: 240, H: 135, Sub: "nixie"}, p: Params{Nixie: true, Fast: true}}
var MonoFast240x240NixieStyle = styleDef{id: style.ID{Cap: style.MonoFast, W: 240, H: 240, Sub: "nixie"}, p: Params{Nixie: true, Fast: true}}
var MonoFast240x320NixieStyle = styleDef{id: style.ID{Cap: style.MonoFast, W: 240, H: 320, Sub: "nixie"}, p: Params{Nixie: true, Fast: true}}
var MonoFast250x122NixieStyle = styleDef{id: style.ID{Cap: style.MonoFast, W: 250, H: 122, Sub: "nixie"}, p: Params{Nixie: true, Fast: true}}
var MonoFast264x176NixieStyle = styleDef{id: style.ID{Cap: style.MonoFast, W: 264, H: 176, Sub: "nixie"}, p: Params{Nixie: true, Fast: true}}
var MonoFast296x128NixieStyle = styleDef{id: style.ID{Cap: style.MonoFast, W: 296, H: 128, Sub: "nixie"}, p: Params{Nixie: true, Fast: true}}
var MonoFast300x400NixieStyle = styleDef{id: style.ID{Cap: style.MonoFast, W: 300, H: 400, Sub: "nixie"}, p: Params{Nixie: true, Fast: true}}
var MonoFast320x240NixieStyle = styleDef{id: style.ID{Cap: style.MonoFast, W: 320, H: 240, Sub: "nixie"}, p: Params{Nixie: true, Fast: true}}
var MonoFast320x480NixieStyle = styleDef{id: style.ID{Cap: style.MonoFast, W: 320, H: 480, Sub: "nixie"}, p: Params{Nixie: true, Fast: true}}
var MonoFast400x240NixieStyle = styleDef{id: style.ID{Cap: style.MonoFast, W: 400, H: 240, Sub: "nixie"}, p: Params{Nixie: true, Fast: true}}
var MonoFast400x300NixieStyle = styleDef{id: style.ID{Cap: style.MonoFast, W: 400, H: 300, Sub: "nixie"}, p: Params{Nixie: true, Fast: true}}
var MonoFast480x320NixieStyle = styleDef{id: style.ID{Cap: style.MonoFast, W: 480, H: 320, Sub: "nixie"}, p: Params{Nixie: true, Fast: true}}
var MonoFast480x800NixieStyle = styleDef{id: style.ID{Cap: style.MonoFast, W: 480, H: 800, Sub: "nixie"}, p: Params{Nixie: true, Fast: true}}
var MonoFast800x480NixieStyle = styleDef{id: style.ID{Cap: style.MonoFast, W: 800, H: 480, Sub: "nixie"}, p: Params{Nixie: true, Fast: true}}

// GrayscaleSlow nixie styles.
var GrayscaleSlow32x128NixieStyle = styleDef{id: style.ID{Cap: style.GrayscaleSlow, W: 32, H: 128, Sub: "nixie"}, p: Params{Nixie: true}}
var GrayscaleSlow64x128NixieStyle = styleDef{id: style.ID{Cap: style.GrayscaleSlow, W: 64, H: 128, Sub: "nixie"}, p: Params{Nixie: true}}
var GrayscaleSlow80x160NixieStyle = styleDef{id: style.ID{Cap: style.GrayscaleSlow, W: 80, H: 160, Sub: "nixie"}, p: Params{Nixie: true}}
var GrayscaleSlow104x212NixieStyle = styleDef{id: style.ID{Cap: style.GrayscaleSlow, W: 104, H: 212, Sub: "nixie"}, p: Params{Nixie: true}}
var GrayscaleSlow122x250NixieStyle = styleDef{id: style.ID{Cap: style.GrayscaleSlow, W: 122, H: 250, Sub: "nixie"}, p: Params{Nixie: true}}
var GrayscaleSlow128x32NixieStyle = styleDef{id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 32, Sub: "nixie"}, p: Params{Nixie: true}}
var GrayscaleSlow128x64NixieStyle = styleDef{id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 64, Sub: "nixie"}, p: Params{Nixie: true}}
var GrayscaleSlow128x128NixieStyle = styleDef{id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 128, Sub: "nixie"}, p: Params{Nixie: true}}
var GrayscaleSlow128x160NixieStyle = styleDef{id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 160, Sub: "nixie"}, p: Params{Nixie: true}}
var GrayscaleSlow128x296NixieStyle = styleDef{id: style.ID{Cap: style.GrayscaleSlow, W: 128, H: 296, Sub: "nixie"}, p: Params{Nixie: true}}
var GrayscaleSlow135x240NixieStyle = styleDef{id: style.ID{Cap: style.GrayscaleSlow, W: 135, H: 240, Sub: "nixie"}, p: Params{Nixie: true}}
var GrayscaleSlow160x80NixieStyle = styleDef{id: style.ID{Cap: style.GrayscaleSlow, W: 160, H: 80, Sub: "nixie"}, p: Params{Nixie: true}}
var GrayscaleSlow160x128NixieStyle = styleDef{id: style.ID{Cap: style.GrayscaleSlow, W: 160, H: 128, Sub: "nixie"}, p: Params{Nixie: true}}
var GrayscaleSlow176x264NixieStyle = styleDef{id: style.ID{Cap: style.GrayscaleSlow, W: 176, H: 264, Sub: "nixie"}, p: Params{Nixie: true}}
var GrayscaleSlow200x200NixieStyle = styleDef{id: style.ID{Cap: style.GrayscaleSlow, W: 200, H: 200, Sub: "nixie"}, p: Params{Nixie: true}}
var GrayscaleSlow212x104NixieStyle = styleDef{id: style.ID{Cap: style.GrayscaleSlow, W: 212, H: 104, Sub: "nixie"}, p: Params{Nixie: true}}
var GrayscaleSlow240x135NixieStyle = styleDef{id: style.ID{Cap: style.GrayscaleSlow, W: 240, H: 135, Sub: "nixie"}, p: Params{Nixie: true}}
var GrayscaleSlow240x240NixieStyle = styleDef{id: style.ID{Cap: style.GrayscaleSlow, W: 240, H: 240, Sub: "nixie"}, p: Params{Nixie: true}}
var GrayscaleSlow240x320NixieStyle = styleDef{id: style.ID{Cap: style.GrayscaleSlow, W: 240, H: 320, Sub: "nixie"}, p: Params{Nixie: true}}
var GrayscaleSlow250x122NixieStyle = styleDef{id: style.ID{Cap: style.GrayscaleSlow, W: 250, H: 122, Sub: "nixie"}, p: Params{Nixie: true}}
var GrayscaleSlow264x176NixieStyle = styleDef{id: style.ID{Cap: style.GrayscaleSlow, W: 264, H: 176, Sub: "nixie"}, p: Params{Nixie: true}}
var GrayscaleSlow296x128NixieStyle = styleDef{id: style.ID{Cap: style.GrayscaleSlow, W: 296, H: 128, Sub: "nixie"}, p: Params{Nixie: true}}
var GrayscaleSlow300x400NixieStyle = styleDef{id: style.ID{Cap: style.GrayscaleSlow, W: 300, H: 400, Sub: "nixie"}, p: Params{Nixie: true}}
var GrayscaleSlow320x240NixieStyle = styleDef{id: style.ID{Cap: style.GrayscaleSlow, W: 320, H: 240, Sub: "nixie"}, p: Params{Nixie: true}}
var GrayscaleSlow320x480NixieStyle = styleDef{id: style.ID{Cap: style.GrayscaleSlow, W: 320, H: 480, Sub: "nixie"}, p: Params{Nixie: true}}
var GrayscaleSlow400x300NixieStyle = styleDef{id: style.ID{Cap: style.GrayscaleSlow, W: 400, H: 300, Sub: "nixie"}, p: Params{Nixie: true}}
var GrayscaleSlow480x320NixieStyle = styleDef{id: style.ID{Cap: style.GrayscaleSlow, W: 480, H: 320, Sub: "nixie"}, p: Params{Nixie: true}}
var GrayscaleSlow480x800NixieStyle = styleDef{id: style.ID{Cap: style.GrayscaleSlow, W: 480, H: 800, Sub: "nixie"}, p: Params{Nixie: true}}
var GrayscaleSlow800x480NixieStyle = styleDef{id: style.ID{Cap: style.GrayscaleSlow, W: 800, H: 480, Sub: "nixie"}, p: Params{Nixie: true}}

// GrayscaleFast nixie styles.
var GrayscaleFast32x128NixieStyle = styleDef{id: style.ID{Cap: style.GrayscaleFast, W: 32, H: 128, Sub: "nixie"}, p: Params{Nixie: true, Fast: true, Cadence: NixieCadence}}
var GrayscaleFast64x128NixieStyle = styleDef{id: style.ID{Cap: style.GrayscaleFast, W: 64, H: 128, Sub: "nixie"}, p: Params{Nixie: true, Fast: true, Cadence: NixieCadence}}
var GrayscaleFast80x160NixieStyle = styleDef{id: style.ID{Cap: style.GrayscaleFast, W: 80, H: 160, Sub: "nixie"}, p: Params{Nixie: true, Fast: true, Cadence: NixieCadence}}
var GrayscaleFast104x212NixieStyle = styleDef{id: style.ID{Cap: style.GrayscaleFast, W: 104, H: 212, Sub: "nixie"}, p: Params{Nixie: true, Fast: true, Cadence: NixieCadence}}
var GrayscaleFast122x250NixieStyle = styleDef{id: style.ID{Cap: style.GrayscaleFast, W: 122, H: 250, Sub: "nixie"}, p: Params{Nixie: true, Fast: true, Cadence: NixieCadence}}
var GrayscaleFast128x32NixieStyle = styleDef{id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 32, Sub: "nixie"}, p: Params{Nixie: true, Fast: true, Cadence: NixieCadence}}
var GrayscaleFast128x64NixieStyle = styleDef{id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 64, Sub: "nixie"}, p: Params{Nixie: true, Fast: true, Cadence: NixieCadence}}
var GrayscaleFast128x128NixieStyle = styleDef{id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 128, Sub: "nixie"}, p: Params{Nixie: true, Fast: true, Cadence: NixieCadence}}
var GrayscaleFast128x160NixieStyle = styleDef{id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 160, Sub: "nixie"}, p: Params{Nixie: true, Fast: true, Cadence: NixieCadence}}
var GrayscaleFast128x296NixieStyle = styleDef{id: style.ID{Cap: style.GrayscaleFast, W: 128, H: 296, Sub: "nixie"}, p: Params{Nixie: true, Fast: true, Cadence: NixieCadence}}
var GrayscaleFast135x240NixieStyle = styleDef{id: style.ID{Cap: style.GrayscaleFast, W: 135, H: 240, Sub: "nixie"}, p: Params{Nixie: true, Fast: true, Cadence: NixieCadence}}
var GrayscaleFast160x80NixieStyle = styleDef{id: style.ID{Cap: style.GrayscaleFast, W: 160, H: 80, Sub: "nixie"}, p: Params{Nixie: true, Fast: true, Cadence: NixieCadence}}
var GrayscaleFast160x128NixieStyle = styleDef{id: style.ID{Cap: style.GrayscaleFast, W: 160, H: 128, Sub: "nixie"}, p: Params{Nixie: true, Fast: true, Cadence: NixieCadence}}
var GrayscaleFast176x264NixieStyle = styleDef{id: style.ID{Cap: style.GrayscaleFast, W: 176, H: 264, Sub: "nixie"}, p: Params{Nixie: true, Fast: true, Cadence: NixieCadence}}
var GrayscaleFast200x200NixieStyle = styleDef{id: style.ID{Cap: style.GrayscaleFast, W: 200, H: 200, Sub: "nixie"}, p: Params{Nixie: true, Fast: true, Cadence: NixieCadence}}
var GrayscaleFast212x104NixieStyle = styleDef{id: style.ID{Cap: style.GrayscaleFast, W: 212, H: 104, Sub: "nixie"}, p: Params{Nixie: true, Fast: true, Cadence: NixieCadence}}
var GrayscaleFast240x135NixieStyle = styleDef{id: style.ID{Cap: style.GrayscaleFast, W: 240, H: 135, Sub: "nixie"}, p: Params{Nixie: true, Fast: true, Cadence: NixieCadence}}
var GrayscaleFast240x240NixieStyle = styleDef{id: style.ID{Cap: style.GrayscaleFast, W: 240, H: 240, Sub: "nixie"}, p: Params{Nixie: true, Fast: true, Cadence: NixieCadence}}
var GrayscaleFast240x320NixieStyle = styleDef{id: style.ID{Cap: style.GrayscaleFast, W: 240, H: 320, Sub: "nixie"}, p: Params{Nixie: true, Fast: true, Cadence: NixieCadence}}
var GrayscaleFast250x122NixieStyle = styleDef{id: style.ID{Cap: style.GrayscaleFast, W: 250, H: 122, Sub: "nixie"}, p: Params{Nixie: true, Fast: true, Cadence: NixieCadence}}
var GrayscaleFast264x176NixieStyle = styleDef{id: style.ID{Cap: style.GrayscaleFast, W: 264, H: 176, Sub: "nixie"}, p: Params{Nixie: true, Fast: true, Cadence: NixieCadence}}
var GrayscaleFast296x128NixieStyle = styleDef{id: style.ID{Cap: style.GrayscaleFast, W: 296, H: 128, Sub: "nixie"}, p: Params{Nixie: true, Fast: true, Cadence: NixieCadence}}
var GrayscaleFast300x400NixieStyle = styleDef{id: style.ID{Cap: style.GrayscaleFast, W: 300, H: 400, Sub: "nixie"}, p: Params{Nixie: true, Fast: true, Cadence: NixieCadence}}
var GrayscaleFast320x240NixieStyle = styleDef{id: style.ID{Cap: style.GrayscaleFast, W: 320, H: 240, Sub: "nixie"}, p: Params{Nixie: true, Fast: true, Cadence: NixieCadence}}
var GrayscaleFast320x480NixieStyle = styleDef{id: style.ID{Cap: style.GrayscaleFast, W: 320, H: 480, Sub: "nixie"}, p: Params{Nixie: true, Fast: true, Cadence: NixieCadence}}
var GrayscaleFast400x300NixieStyle = styleDef{id: style.ID{Cap: style.GrayscaleFast, W: 400, H: 300, Sub: "nixie"}, p: Params{Nixie: true, Fast: true, Cadence: NixieCadence}}
var GrayscaleFast480x320NixieStyle = styleDef{id: style.ID{Cap: style.GrayscaleFast, W: 480, H: 320, Sub: "nixie"}, p: Params{Nixie: true, Fast: true, Cadence: NixieCadence}}
var GrayscaleFast480x800NixieStyle = styleDef{id: style.ID{Cap: style.GrayscaleFast, W: 480, H: 800, Sub: "nixie"}, p: Params{Nixie: true, Fast: true, Cadence: NixieCadence}}
var GrayscaleFast800x480NixieStyle = styleDef{id: style.ID{Cap: style.GrayscaleFast, W: 800, H: 480, Sub: "nixie"}, p: Params{Nixie: true, Fast: true, Cadence: NixieCadence}}

// ColorSlow nixie styles.
var ColorSlow32x128NixieStyle = styleDef{id: style.ID{Cap: style.ColorSlow, W: 32, H: 128, Sub: "nixie"}, p: Params{Nixie: true}}
var ColorSlow64x128NixieStyle = styleDef{id: style.ID{Cap: style.ColorSlow, W: 64, H: 128, Sub: "nixie"}, p: Params{Nixie: true}}
var ColorSlow80x160NixieStyle = styleDef{id: style.ID{Cap: style.ColorSlow, W: 80, H: 160, Sub: "nixie"}, p: Params{Nixie: true}}
var ColorSlow104x212NixieStyle = styleDef{id: style.ID{Cap: style.ColorSlow, W: 104, H: 212, Sub: "nixie"}, p: Params{Nixie: true}}
var ColorSlow122x250NixieStyle = styleDef{id: style.ID{Cap: style.ColorSlow, W: 122, H: 250, Sub: "nixie"}, p: Params{Nixie: true}}
var ColorSlow128x32NixieStyle = styleDef{id: style.ID{Cap: style.ColorSlow, W: 128, H: 32, Sub: "nixie"}, p: Params{Nixie: true}}
var ColorSlow128x64NixieStyle = styleDef{id: style.ID{Cap: style.ColorSlow, W: 128, H: 64, Sub: "nixie"}, p: Params{Nixie: true}}
var ColorSlow128x128NixieStyle = styleDef{id: style.ID{Cap: style.ColorSlow, W: 128, H: 128, Sub: "nixie"}, p: Params{Nixie: true}}
var ColorSlow128x160NixieStyle = styleDef{id: style.ID{Cap: style.ColorSlow, W: 128, H: 160, Sub: "nixie"}, p: Params{Nixie: true}}
var ColorSlow128x296NixieStyle = styleDef{id: style.ID{Cap: style.ColorSlow, W: 128, H: 296, Sub: "nixie"}, p: Params{Nixie: true}}
var ColorSlow135x240NixieStyle = styleDef{id: style.ID{Cap: style.ColorSlow, W: 135, H: 240, Sub: "nixie"}, p: Params{Nixie: true}}
var ColorSlow160x80NixieStyle = styleDef{id: style.ID{Cap: style.ColorSlow, W: 160, H: 80, Sub: "nixie"}, p: Params{Nixie: true}}
var ColorSlow160x128NixieStyle = styleDef{id: style.ID{Cap: style.ColorSlow, W: 160, H: 128, Sub: "nixie"}, p: Params{Nixie: true}}
var ColorSlow176x264NixieStyle = styleDef{id: style.ID{Cap: style.ColorSlow, W: 176, H: 264, Sub: "nixie"}, p: Params{Nixie: true}}
var ColorSlow200x200NixieStyle = styleDef{id: style.ID{Cap: style.ColorSlow, W: 200, H: 200, Sub: "nixie"}, p: Params{Nixie: true}}
var ColorSlow212x104NixieStyle = styleDef{id: style.ID{Cap: style.ColorSlow, W: 212, H: 104, Sub: "nixie"}, p: Params{Nixie: true}}
var ColorSlow240x135NixieStyle = styleDef{id: style.ID{Cap: style.ColorSlow, W: 240, H: 135, Sub: "nixie"}, p: Params{Nixie: true}}
var ColorSlow240x240NixieStyle = styleDef{id: style.ID{Cap: style.ColorSlow, W: 240, H: 240, Sub: "nixie"}, p: Params{Nixie: true}}
var ColorSlow240x320NixieStyle = styleDef{id: style.ID{Cap: style.ColorSlow, W: 240, H: 320, Sub: "nixie"}, p: Params{Nixie: true}}
var ColorSlow250x122NixieStyle = styleDef{id: style.ID{Cap: style.ColorSlow, W: 250, H: 122, Sub: "nixie"}, p: Params{Nixie: true}}
var ColorSlow264x176NixieStyle = styleDef{id: style.ID{Cap: style.ColorSlow, W: 264, H: 176, Sub: "nixie"}, p: Params{Nixie: true}}
var ColorSlow296x128NixieStyle = styleDef{id: style.ID{Cap: style.ColorSlow, W: 296, H: 128, Sub: "nixie"}, p: Params{Nixie: true}}
var ColorSlow300x400NixieStyle = styleDef{id: style.ID{Cap: style.ColorSlow, W: 300, H: 400, Sub: "nixie"}, p: Params{Nixie: true}}
var ColorSlow320x240NixieStyle = styleDef{id: style.ID{Cap: style.ColorSlow, W: 320, H: 240, Sub: "nixie"}, p: Params{Nixie: true}}
var ColorSlow320x480NixieStyle = styleDef{id: style.ID{Cap: style.ColorSlow, W: 320, H: 480, Sub: "nixie"}, p: Params{Nixie: true}}
var ColorSlow400x300NixieStyle = styleDef{id: style.ID{Cap: style.ColorSlow, W: 400, H: 300, Sub: "nixie"}, p: Params{Nixie: true}}
var ColorSlow480x320NixieStyle = styleDef{id: style.ID{Cap: style.ColorSlow, W: 480, H: 320, Sub: "nixie"}, p: Params{Nixie: true}}
var ColorSlow480x800NixieStyle = styleDef{id: style.ID{Cap: style.ColorSlow, W: 480, H: 800, Sub: "nixie"}, p: Params{Nixie: true}}
var ColorSlow800x480NixieStyle = styleDef{id: style.ID{Cap: style.ColorSlow, W: 800, H: 480, Sub: "nixie"}, p: Params{Nixie: true}}

// ColorFast nixie styles.
var ColorFast32x128NixieStyle = styleDef{id: style.ID{Cap: style.ColorFast, W: 32, H: 128, Sub: "nixie"}, p: Params{Nixie: true, Fast: true, Cadence: NixieCadence}}
var ColorFast64x128NixieStyle = styleDef{id: style.ID{Cap: style.ColorFast, W: 64, H: 128, Sub: "nixie"}, p: Params{Nixie: true, Fast: true, Cadence: NixieCadence}}
var ColorFast80x160NixieStyle = styleDef{id: style.ID{Cap: style.ColorFast, W: 80, H: 160, Sub: "nixie"}, p: Params{Nixie: true, Fast: true, Cadence: NixieCadence}}
var ColorFast104x212NixieStyle = styleDef{id: style.ID{Cap: style.ColorFast, W: 104, H: 212, Sub: "nixie"}, p: Params{Nixie: true, Fast: true, Cadence: NixieCadence}}
var ColorFast122x250NixieStyle = styleDef{id: style.ID{Cap: style.ColorFast, W: 122, H: 250, Sub: "nixie"}, p: Params{Nixie: true, Fast: true, Cadence: NixieCadence}}
var ColorFast128x32NixieStyle = styleDef{id: style.ID{Cap: style.ColorFast, W: 128, H: 32, Sub: "nixie"}, p: Params{Nixie: true, Fast: true, Cadence: NixieCadence}}
var ColorFast128x64NixieStyle = styleDef{id: style.ID{Cap: style.ColorFast, W: 128, H: 64, Sub: "nixie"}, p: Params{Nixie: true, Fast: true, Cadence: NixieCadence}}
var ColorFast128x128NixieStyle = styleDef{id: style.ID{Cap: style.ColorFast, W: 128, H: 128, Sub: "nixie"}, p: Params{Nixie: true, Fast: true, Cadence: NixieCadence}}
var ColorFast128x160NixieStyle = styleDef{id: style.ID{Cap: style.ColorFast, W: 128, H: 160, Sub: "nixie"}, p: Params{Nixie: true, Fast: true, Cadence: NixieCadence}}
var ColorFast128x296NixieStyle = styleDef{id: style.ID{Cap: style.ColorFast, W: 128, H: 296, Sub: "nixie"}, p: Params{Nixie: true, Fast: true, Cadence: NixieCadence}}
var ColorFast135x240NixieStyle = styleDef{id: style.ID{Cap: style.ColorFast, W: 135, H: 240, Sub: "nixie"}, p: Params{Nixie: true, Fast: true, Cadence: NixieCadence}}
var ColorFast160x80NixieStyle = styleDef{id: style.ID{Cap: style.ColorFast, W: 160, H: 80, Sub: "nixie"}, p: Params{Nixie: true, Fast: true, Cadence: NixieCadence}}
var ColorFast160x128NixieStyle = styleDef{id: style.ID{Cap: style.ColorFast, W: 160, H: 128, Sub: "nixie"}, p: Params{Nixie: true, Fast: true, Cadence: NixieCadence}}
var ColorFast176x264NixieStyle = styleDef{id: style.ID{Cap: style.ColorFast, W: 176, H: 264, Sub: "nixie"}, p: Params{Nixie: true, Fast: true, Cadence: NixieCadence}}
var ColorFast200x200NixieStyle = styleDef{id: style.ID{Cap: style.ColorFast, W: 200, H: 200, Sub: "nixie"}, p: Params{Nixie: true, Fast: true, Cadence: NixieCadence}}
var ColorFast212x104NixieStyle = styleDef{id: style.ID{Cap: style.ColorFast, W: 212, H: 104, Sub: "nixie"}, p: Params{Nixie: true, Fast: true, Cadence: NixieCadence}}
var ColorFast240x135NixieStyle = styleDef{id: style.ID{Cap: style.ColorFast, W: 240, H: 135, Sub: "nixie"}, p: Params{Nixie: true, Fast: true, Cadence: NixieCadence}}
var ColorFast240x240NixieStyle = styleDef{id: style.ID{Cap: style.ColorFast, W: 240, H: 240, Sub: "nixie"}, p: Params{Nixie: true, Fast: true, Cadence: NixieCadence}}
var ColorFast240x320NixieStyle = styleDef{id: style.ID{Cap: style.ColorFast, W: 240, H: 320, Sub: "nixie"}, p: Params{Nixie: true, Fast: true, Cadence: NixieCadence}}
var ColorFast250x122NixieStyle = styleDef{id: style.ID{Cap: style.ColorFast, W: 250, H: 122, Sub: "nixie"}, p: Params{Nixie: true, Fast: true, Cadence: NixieCadence}}
var ColorFast264x176NixieStyle = styleDef{id: style.ID{Cap: style.ColorFast, W: 264, H: 176, Sub: "nixie"}, p: Params{Nixie: true, Fast: true, Cadence: NixieCadence}}
var ColorFast296x128NixieStyle = styleDef{id: style.ID{Cap: style.ColorFast, W: 296, H: 128, Sub: "nixie"}, p: Params{Nixie: true, Fast: true, Cadence: NixieCadence}}
var ColorFast300x400NixieStyle = styleDef{id: style.ID{Cap: style.ColorFast, W: 300, H: 400, Sub: "nixie"}, p: Params{Nixie: true, Fast: true, Cadence: NixieCadence}}
var ColorFast320x240NixieStyle = styleDef{id: style.ID{Cap: style.ColorFast, W: 320, H: 240, Sub: "nixie"}, p: Params{Nixie: true, Fast: true, Cadence: NixieCadence}}
var ColorFast320x480NixieStyle = styleDef{id: style.ID{Cap: style.ColorFast, W: 320, H: 480, Sub: "nixie"}, p: Params{Nixie: true, Fast: true, Cadence: NixieCadence}}
var ColorFast400x300NixieStyle = styleDef{id: style.ID{Cap: style.ColorFast, W: 400, H: 300, Sub: "nixie"}, p: Params{Nixie: true, Fast: true, Cadence: NixieCadence}}
var ColorFast480x320NixieStyle = styleDef{id: style.ID{Cap: style.ColorFast, W: 480, H: 320, Sub: "nixie"}, p: Params{Nixie: true, Fast: true, Cadence: NixieCadence}}
var ColorFast480x800NixieStyle = styleDef{id: style.ID{Cap: style.ColorFast, W: 480, H: 800, Sub: "nixie"}, p: Params{Nixie: true, Fast: true, Cadence: NixieCadence}}
var ColorFast800x480NixieStyle = styleDef{id: style.ID{Cap: style.ColorFast, W: 800, H: 480, Sub: "nixie"}, p: Params{Nixie: true, Fast: true, Cadence: NixieCadence}}
