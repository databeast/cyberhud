// Package users implements the users display mode: the login sessions on the
// machine, in the compact form of the `w` command for small panels. A Pi is
// often headless, so remote sessions are the point.
//
// # What the mode does
//
// One row per session, oldest first: user, where from (the host of a remote
// session, the terminal of a console one), idle time and session age. The
// columns that fit the panel are shown, always the user. A list longer than a
// page pages on a timer, holding the page of a login or logout for one page
// time. A login fades in and resolves out of scrambled glyphs in green; a
// logout turns red and fades out before the rows below it close up.
//
// # Package layout: who owns what
//
//   - runtime/host owns the host read. Sessions asks logind over D-Bus (no
//     external program), falling back to the utmp file, and WatchSessions
//     reports logind's SessionNew and SessionRemoved signals.
//   - source/ owns data. data.go defines the Row and View a style places and
//     the cell formatting (FormatSpan). policy.go defines the Policy: the page
//     time and the effect switches. reader.go keeps the list current in the
//     background: a read on every watch notification and on an interval.
//   - animate.go owns time. A per-instance animator records only when
//     sessions arrived and left, and what page the rotation is on; every frame
//     is then a pure function of the region clock's instant, built from the
//     shared effects in display/surface/texteffect.
//   - render.go and instance.go own the mode lifecycle: read, animate, ask the
//     style how many rows a page holds, page, resolve the style and build.
//   - styles/ owns placement only. listBuild (list.go) picks the widest column
//     set and largest font that fit, pads the cells into columns and places
//     the rows. It never reads a clock or interprets a session.
//   - policy.go and instance.go declare the policy with policykit and register
//     the catalog entry, so `display users key=value` works and is saved by
//     `freeze policy`.
//
// Every panel resolution has its own declaration and build function in
// styles/styles_<W>x<H>.go for each of the six capabilities, as the other
// modes do. registry.go registers them.
//
// # Panels of every kind
//
//   - Fast panels animate; slow panels get the settled list: no effects, no
//     lingering ended sessions, and pages no faster than every 30 seconds.
//   - 1-bit panels draw every row white; fades dissolve through dither.
//   - Console sessions are gray where the panel has gray levels.
//
// # Tests and snapshots
//
// animate_test.go checks the animation as pure data. layout_test.go checks
// that every style keeps every row inside its panel and pages a long list.
// snapshots_test.go renders every style over a scripted list and records a GIF
// of a scripted story of logins and logouts. source/ and runtime/host test the
// formatting, the reader and the utmp and logind parsing.
//
// # User Experience
//
// Promise (verbatim from catalog registration in instance.go):
//
//	Title:   "Users"
//	Summary: "Who is logged in, with where from, idle time and session length, in a form for small panels."
//
// Class: informational. The list is the information and must be readable.
//
// Invariants (must hold; a usability defect if violated):
//   - Every row shows the user. Columns are left out, never clipped, when the
//     panel is too narrow for them.
//   - Every row of the list is in one font.
//   - A remote session is told from a console one on every panel, including
//     1-bit ones: by the host it shows, not by color alone.
//   - A list longer than the panel pages, and the page counter says which page.
//   - With no sessions the panel says so.
//
// Intentional (do NOT report as defects):
//   - Console sessions are gray on color and grayscale panels.
//   - Idle and age have a one-minute resolution, so "<1m" covers the first
//     minute.
//   - A new session's text is briefly scrambled while it resolves.
//   - The page counter is left out of a page with fewer than three rows.
//   - A panel 32 pixels wide shows the user only.
//
// Not verifiable from a single still frame:
//   - The login fade, scramble and green flash, the logout fade and red, the
//     page fades and the page holding on a login. The GIF shows them.
package users
