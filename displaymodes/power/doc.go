// Package power implements the power display mode: whether the host is getting
// clean power, and what the battery it may run from is doing.
//
// # What the mode does
//
// The mode answers "is the supply healthy?" at a glance, and has four more
// views for finding out why not. It reads the Raspberry Pi firmware's
// throttle flags (undervoltage, frequency cap, throttle, temperature limit,
// each now and since boot), the kernel log for undervoltage, USB over-current
// and USB enumeration failures, the kernel's power supplies (UPS and battery
// HATs), and an external battery gauge when one is wired in.
//
// # Package layout: who owns what
//
//   - runtime/host owns the OS reads: Throttle (supply.go), PowerSupplies,
//     and the /dev/kmsg reader with its power-event classifier (kmsg.go).
//   - source/ owns data. power.go is the sampler lifecycle: a background loop
//     reading the host every SampleInterval, behind a replaceable Sampler so
//     a test can script the host. track.go folds readings into a Snapshot:
//     the event list, the battery voltage history and its trend. lipo.go is
//     the built-in single-cell LiPo discharge curve, used when a source
//     reports only a voltage. assess.go ranks what is wrong. view.go resolves
//     a Snapshot, a sub-style and the policy into the View a style places.
//   - styles/ owns placement only. A style receives a fully resolved View
//     (headline, rows, graph, accent) and decides where things go and how big
//     they are. engine.go is the one adaptive engine every style calls.
//   - render.go resolves the style, builds the View for that style's
//     sub-style, and builds the style. instance.go owns the sampler's
//     Activate and Deactivate and registers the catalog entry.
//
// # Styles: one engine, one def per panel
//
// Every panel size has a def for each of the six capabilities, declared in
// styles/styles_<W>x<H>.go, and four sub-styles of each declared beside it
// with subOf: battery, rails, events and usb. The plain style is the overview.
// registry.go lists them all.
//
// # External battery gauges
//
// source.Gauge is the contract for a gauge chip: a name and a Read returning
// a voltage, and a charge and current when the chip measures them.
// source/gauge.go implements it for the ADS1015 and ADS1115 and the INA219
// (over periph's drivers), and directly for the MAX17048 and the MCP3008. The
// gauge keys of the policy (gauge, gauge_bus, gauge_addr, gauge_channel,
// gauge_divider, gauge_shunt) say which chip is wired and how; the sampler
// opens it on its next sample after the policy changes, and retries a gauge
// that failed to open every minute. With no gauge, the battery comes from the
// kernel's power supplies.
//
// # Flourish
//
// source/view.go decides what the glyph, pips and row icons are; animate.go
// owns time, recording when the headline changed and when the newest power
// event arrived, and writes the result into View.Frame (the bracket entrance,
// the blink phase, the sweeps, the headline mid-scramble). engine.go only
// places them: it tries the roomiest layout first (glyph over the headline,
// pips, graph) and sheds in that reverse order until the text fits. The
// wallpaper is the universal decoration: policy.go registers the mode's
// default for it, and the wallpaper_* keys change it. A fast panel renders at
// 33 ms through a tick floor; a slow panel keeps the default tick.
//
// # Policy
//
// substyle picks the view (empty is the overview), color_accent the color of
// a healthy state, and low_battery the charge percentage at or below which
// the battery is low. The policy is declared once, as source.Keys, and
// policykit derives the command, options metadata and persistence from it.
//
// # User Experience
//
// Promise (verbatim from catalog registration in instance.go):
//
//	Title:   "Power"
//	Summary: "Supply health: undervoltage and throttling, battery voltage trend, and USB power faults."
//
// Class: informational, with decorative flourish. The headline, rows and graph
// are information and must be readable; the brackets, sweeps and wallpaper are
// decoration, and the glyph and pips repeat what the text says.
//
// Invariants (must hold; a usability defect if violated):
//   - A host with an undervoltage in progress shows it as the headline of the
//     overview, in the critical color on a color panel, with the words
//     UNDERVOLT NOW (or UV! on a narrow panel).
//   - Every state is carried by words, never by color alone.
//   - No text is clipped or ellipsized. A row that does not fit is shortened
//     to its short form or dropped from the end; the headline is always shown.
//   - A host with no power data shows NO POWER DATA, never an empty panel.
//   - Decoration never covers or competes with text: the glyph and pips have
//     their own room, and the wallpaper is faint and beneath the text.
//
// Intentional (do NOT report as defects):
//   - The overview omits rows for sources the host does not have: a Pi
//     without a battery shows no battery row.
//   - Mono and grayscale panels draw everything white.
//   - Panels under 72 pixels tall or 64 wide draw no battery graph.
//   - The events and usb views say NO KERNEL LOG when the daemon may not
//     read /dev/kmsg.
//
//   - The critical glyph is hidden half of each blink cycle.
//   - The headline is briefly scrambled when it changes.
//
// Not verifiable from a single still frame:
//   - The voltage trend, which needs minutes of history.
//   - The bracket entrance and breathing, the blinking, the sweeps and the
//     drifting wallpaper. The GIF snapshots show them.
package power
