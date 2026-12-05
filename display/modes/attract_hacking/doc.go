// Package attract_hacking is the hacking attract mode: a random run of short
// scenes about breaking into things, drawn straight onto the panel.
//
// # User Experience
//
// Scenes play one after another in a shuffled order, never the same one twice
// running. Each arrives and leaves through a piece of old-screen theatre (a
// CRT tube warming up, a signal tearing in, a neon tube flickering on, a
// dissolve) and plays for the policy's dwell. The policy's flavor narrows the
// mix to retro (cassette-futurism), hollywood (the over-the-top movie hack) or
// edge (near-future cyberpunk). Slow panels show one still scene at a time.
//
// # Where things live
//
//   - scenes/: the scenes. Each is a pure function of how far through its run
//     it is, drawn onto a two-layer Canvas (an opaque backdrop and a
//     transparent glowing layer). Adding a scene is one file and one entry in
//     the registry in canvas.go.
//   - source/: the policy and options, and the resolved Frame a style draws
//     from.
//   - animate.go: all timing. It picks the scene order, runs each scene's
//     entrance, hold and exit, and resolves the frame at an instant. Nothing
//     downstream reads a clock.
//   - render.go, instance.go: the lifecycle and the frame cache key.
//   - styles/: per-panel placement. stageBuild draws the frame's scene at the
//     panel's size, composes the glow and colour fringes, and runs the frame's
//     tear, fade and CRT collapse over it. Each panel's styles_WxH.go holds its
//     own declarations and build functions.
//   - policy.go, cmd.go: persistence and the command handler.
package attract_hacking
