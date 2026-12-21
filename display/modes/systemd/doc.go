// Package systemd implements the systemd boot display mode, and is the
// canonical idiomatic example of how to write a cyberHUD display mode. New
// modes should copy its structure; each section below names the file that
// shows one part of it.
//
// # What the mode does
//
// When cyberhud runs as a systemd service, this mode shows the boot as a
// ladder of stages (local-fs, sysinit, basic, network, multi-user). Each stage
// is pending, active, done or failed. A footer counts T+ seconds since kernel
// start and, once multi-user is reached, shows the total boot time. About
// five seconds after boot completes the runtime hands the region to the
// dashboard (source.BootHold, checked by runtime/ui/mode_sync.go).
//
// The mode also announces shutdown. When systemd queues a reboot, power-off
// or halt job (source.PendingShutdown, polled by runtime/ui/mode_sync.go),
// every region switches to this mode, whatever it was showing. The ladder is
// replaced by one active stage, "rebooting...", "shutting down..." or
// "halting...", with no boot counter. The daemon then leaves the panel
// uncleared on exit, so the message stays until power drops.
//
// # Package layout: who owns what
//
// The mode is split by responsibility, and each layer may only do its own job:
//
//   - source/ owns data. systemd.go samples the host (one `systemctl show`
//     call for the ladder, FinishTimestampMonotonic for boot time, uptime
//     from runtime/host) through a sampler that a test can replace with a
//     scripted boot (source.SetScript). data.go defines the Snapshot and the
//     resolved animation Frame. policy.go defines the Policy, its options
//     metadata, and the effect switches.
//   - animate.go owns time. A per-instance animator records only when each
//     stage changed state; every frame is then a pure function of the region
//     clock's instant, built from the shared stateless effects in
//     display/surface/texteffect (decrypt, fade, progress). The result is
//     written into Snapshot.Frame: final strings, fades and sweep progress.
//   - render.go and instance.go own the mode lifecycle: poll, animate,
//     resolve the style and build. The instance embeds displaymodes.RegionClock, so it
//     never reads the wall clock, and registers a 33ms tick rate.
//   - styles/ owns placement only. A style receives a fully resolved frame
//     and decides where things go and how big they are. It never reads a
//     clock and never decides what the data means.
//   - policy.go and instance.go declare the policy with policykit, which builds
//     the console command and policy persistence, and register the catalog
//     entry, so `display systemd key=value` works and is saved by
//     `freeze policy`.
//
// # Styles: one engine, one def and one function per panel
//
// styles/ladder.go holds the shared adaptive engine, ladderBuild. It picks the
// richest layout form that fits the panel at the largest font that fits both
// width and height: the full ladder, a tight ladder, a focus form (stage
// pips, current stage, footer), or the pips alone on panels too small for
// text. Text is never cut and never ellipsized.
//
// Each supported resolution has its own file, styles/styles_<W>x<H>.go,
// declaring every panel at that size as its own def with its own Params and
// its own build function. Each build function calls the engine
// first and returns its view; that is the default, not a requirement. A panel
// can be changed alone in three ways: tune its Params (Form, MaxTier,
// NoChrome, Decor), add its own calls after the engine, or
// ignore the engine and lay itself out from scratch. styles/core.go defines
// Params and the def type. registry.go (in the mode package) registers every
// def, and display/style/registry_audit.go checks every registered name
// against the <capability>-<speed>-<W>x<H> pattern at startup.
//
// # Shared building blocks
//
// The visual effects are not systemd code. They live in shared packages so any
// mode can use them, and every one is a pure function of its inputs:
//
//   - display/surface/texteffect: Decrypt, Typewriter, Fade with an
//     ordered-dither Dissolve for 1-bit panels and a Blend otherwise, and
//     Progress helpers. A row carries its fade in Row.Fade.
//   - display/wallpaper: the moving floor beneath the ladder is the
//     framework's wallpaper (grid-shimmer, the mode's default; plain grid on mono
//     panels, none on panels under 48 pixels), built on
//     display/widgets/backdrop.
//   - display/widgets/greeble: Brackets and Pips.
//   - display/widgets/sweep: Scanline, a one-shot pass over an area.
//   - display/widgets/odometer: rolling digit wheels with real carries.
//
// # Panels of every kind
//
// Panel capability decides behavior, never the style name alone:
//
//   - Fast panels animate; slow panels get the settled frame: no
//     scramble, no fades, no ticking counter, a still wallpaper.
//   - 1-bit panels draw everything white, because an accent color may land
//     either side of the on threshold. State is carried by the markers
//     ([ ] [>] [*] [!]) and pip shapes, and fades dissolve through dither.
//   - Gray is used only where the panel has gray levels.
//
// # Policy
//
// There is no sub-style to choose: each region gets the style that best fits
// it. color_accent themes the active stage. decrypt, fade, sweep, odometer, blink
// and brackets switch each effect; all default to on. The moving floor is the
// shared wallpaper_* keys (wallpaper=none turns it off). The policy is
// declared once, as source.Keys (the accent and the source.EffectKeys
// switches), and policykit derives the command, usage line, options metadata,
// snapshot, fingerprint and restore from it (policy.go).
//
// # Tests and snapshots
//
// snapshot_test.go renders every registered style to a PNG from a scripted
// mid-boot, and records GIFs of a whole scripted boot for one style per
// layout form and panel class. animate_test.go checks the animation as pure
// data; source/boot_test.go checks parsing, the failure rule and the handoff
// hold; tests/ checks the command, policy round trip and view contracts.
//
// # User Experience
//
// Promise (verbatim from catalog registration in instance.go):
//
//	Title:   "Systemd Boot"
//	Summary: "Boot progress and target transition diagnostics."
//
// Class: informational, with decorative flourish. The ladder and footer are
// information and must be readable; the backdrop, brackets and sweeps are
// decoration.
//
// Invariants (must hold; a usability defect if violated):
//   - Every boot stage that fits is shown with a marker that tells its state
//     without relying on color.
//   - No text is clipped, cut mid-word, or ellipsized on any panel. When text
//     cannot fit, the panel shows the stage pips instead.
//   - The footer shows a live T+ counter during boot on fast panels, and the
//     boot time once complete.
//   - Decoration never covers or competes with text: the backdrop is faint and
//     beneath the rows, the brackets sit in the corners.
//   - A failed boot stays on screen with the failed stage marked [!]; it never
//     hands off.
//
// Intentional (do NOT report as defects):
//   - Completed stages recede to a faint, barely perceptible state.
//   - Pending stages are gray on color and grayscale panels.
//   - Labels briefly show scrambled ASCII while they resolve.
//   - Small panels use short labels (fs, init, basic, net, multi) or a focus
//     form with pips; tiny LED panels show pips only.
//   - Slow panels show a still frame with no counter during boot.
//
// Not verifiable from a single still frame:
//   - The entrance fade and decrypt, the active-stage blink, the scanline
//     sweeps, the odometer roll, the drifting grid and shimmer, the bracket
//     breathing, and the fade-out before handoff. The GIF snapshots show them.
//
// Per-resolution notes:
//   - Narrow portrait panels (32x128) and short strips (128x32) use the focus
//     form; 64x128 fits a full ladder with short labels.
//   - Panels whose shorter side is under 48 pixels drop the backdrop and
//     brackets.
package systemd
