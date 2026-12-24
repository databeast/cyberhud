// Package servicemon implements the servicemon display mode: which of the TCP
// and UDP ports the user listed are bound on a network interface, and the
// process holding each. A port that nothing is bound to on an interface is
// down, in red.
//
// # What the mode does
//
// One row per listed port, in numeric order: an LED widget for the state, the
// port and its protocol, and a name (the user's label, else the process holding
// the port). The LED is green or red on a color panel, and a filled dot or a
// ring elsewhere. The columns that fit the panel are shown, always the LED and
// the port. A list longer than a page pages on a timer, holding the
// page of a change of state for one page time. A port that changes state fades
// in, resolves out of scrambled glyphs, flashes its new color and takes a
// scanline pass; the panel is framed by breathing corner brackets.
//
// # Package layout: who owns what
//
//   - runtime/host owns the host read. Listeners reads the kernel's socket
//     tables under /proc/net and, where the daemon may look, maps each socket
//     to its process through /proc/<pid>/fd. That needs CAP_SYS_PTRACE, which
//     the package grants through a systemd drop-in only if the admin accepts
//     the install question; without it the mode names the owning account.
//   - source/ owns data. ports.go parses the user's port list (ParsePorts).
//     data.go decides which ports are up (Evaluate), orders them, and defines
//     the Row and View a style places. policy.go defines the Policy and its
//     effect switches. reader.go keeps the socket list current in the
//     background. web.go finds the port cyberhudweb is set to listen on.
//   - animate.go owns time. A per-instance animator records only when ports
//     changed state and what page the rotation is on; every frame is then a
//     pure function of the region clock's instant, built from the shared
//     effects in display/surface/texteffect.
//   - render.go and instance.go own the mode lifecycle: read, evaluate,
//     animate, ask the style how many rows a page holds, page, resolve the
//     style and build.
//   - styles/ owns placement only. listBuild (list.go) picks the widest column
//     set and largest font that fit, pads the cells into columns, places the
//     rows, the change-of-state sweeps and the corner brackets. It never reads
//     a clock or interprets a socket.
//   - policy.go and instance.go declare the policy with policykit and register
//     the catalog entry, so `display servicemon key=value` works and is saved
//     by `freeze policy`. Every universal option (border frame, wallpaper)
//     applies through the framework as it does to every mode.
//
// Every panel resolution has its own declaration and build function in
// styles/styles_<W>x<H>.go for each of the six capabilities, as the other
// modes do. registry.go registers them.
//
// # Panels of every kind
//
//   - Fast panels animate; slow panels get the settled list: no effects, still
//     brackets, and pages no faster than every 30 seconds.
//   - 1-bit and grayscale panels show a port that is up as a filled LED and one
//     that is down as a ring, since red and green cannot be told apart there.
//     1-bit panels draw every row white, and fades dissolve through dither.
//
// # Tests and snapshots
//
// animate_test.go checks the animation as pure data. layout_test.go checks
// that every style keeps every row inside its panel and pages a long list.
// snapshots_test.go renders every style over a scripted socket list and
// records a GIF of a scripted story of ports coming up and going down. source/
// and runtime/host test the port list, the evaluation and the socket-table
// parsing.
//
// # User Experience
//
// Promise (verbatim from catalog registration in instance.go):
//
//	Title:   "Service Monitor"
//	Summary: "Which TCP and UDP ports you listed are bound on a network interface, and the process holding each."
//
// Class: informational. The list is the information and must be readable.
//
// Invariants (must hold; a usability defect if violated):
//   - Every row shows its LED and port number. Columns are left out, never
//     clipped, when the panel is too narrow for them.
//   - Every row of the list is in one font.
//   - Up is told from down on every panel, including 1-bit ones: by the LED's
//     shape, not by color alone.
//   - The state appears once per row, as the LED, never also as text.
//   - A list longer than the panel pages, and the page counter says which page.
//   - A label replaces the process name.
//
// Intentional (do NOT report as defects):
//   - A port bound to loopback alone is down, in red.
//   - A port that is up with no visible process shows its owning account in
//     parentheses, or "?".
//   - A down port with no label has an empty name column.
//   - A panel 32 pixels wide shows the LED and port number only, and a port of
//     four or more digits may clip there.
//   - The page counter is left out of a page with fewer than three rows.
//
// Not verifiable from a single still frame:
//   - The fade, scramble, color flash and sweep of a change of state, the page
//     fades, and the breathing brackets. The GIF shows them.
package servicemon
