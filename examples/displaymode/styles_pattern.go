package displaymode

// How template styles are declared: one def and one build function per panel.
//
// Every supported resolution has its own file, styles_<W>x<H>.go, holding one
// def and one build function per capability (and variant) at that size. Each
// panel's def names its own build function, and that pair is the unit of
// change: editing one panel touches its def and function in one small file and
// nothing else. A build function can
//
//   - call the shared engine and return its view (almost every panel here),
//   - call the engine and then add its own calls (buildColorFast800x480 in
//     styles_800x480.go),
//   - or ignore the shared code and lay the panel out from scratch
//     (buildColorFast240x240Graphics in styles_240x240.go, which calls
//     loadWallBuild in style_graphics_example.go).
//
// The engine can also be tuned per panel through Params (see
// MonoFast128x32Style in styles_128x32.go, which caps the font size) without
// writing code.
//
// Naming: a def is "<capability>-<W>x<H>[-<variant>]"; its function is the
// same name in camel case with a "build" prefix. Style names are user-visible
// (policy, panel aliases), so never rename one; styles.go checks every
// registered name at startup. registry.go lists every def.
