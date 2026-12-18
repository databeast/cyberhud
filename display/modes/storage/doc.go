// Package storage implements the "storage" display mode: a glanceable readout of
// filesystem usage across the host's mounted volumes.
//
// # User Experience
//
// Storage answers one question at a glance: "how full is this machine?" The
// bars view names each monitored filesystem (its volume label, or its absolute
// mountpoint when it has none) with its usage percentage and a usage bar, at
// the largest font the panel fits. A filesystem below 85% full is drawn plain;
// from 85% it turns amber, ramping to red at 95%, so color appears only where
// something needs attention. Mounts are ordered root first, then most-used
// first, so when not every mount fits, the least-urgent ones are dropped.
//
// The focus view shows one filesystem the user picks (focus_mount): its read
// and write rates, each with a graph of the last minute, then its usage
// percentage and bar and its free and total space.
//
// # Class
//
// Informational / periodic-poll. A background goroutine samples filesystem usage
// on an interval (default 5s, configurable via refresh_ms). Storage changes
// slowly, so the default cadence is relaxed relative to CPU or thermal modes.
//
// # Package layout: who owns what
//
//   - source/ owns data. storage.go holds the Sampler interface, the sampling loop,
//     the latest snapshot and the mount ordering, sampler.go adapts
//     runtime/host's Mounts and disk counters into per-mount usage and
//     read/write rates, data.go defines the snapshot types, and policy.go defines the Policy and its options metadata.
//   - render.go and instance.go own the mode lifecycle: take the latest
//     snapshot, resolve the style, build, and fingerprint the snapshot plus
//     policy for the render cache key.
//   - registry.go lists every registered style; styles.go validates their names.
//   - styles/ owns placement only. A style receives the snapshot and decides
//     where rows and bars go.
//   - cmd.go, policy.go and actions.go wire the policy into the console
//     command (cmdutil.CmdHandler), persistence (a registered snapshotter) and
//     the Left/Right style-cycling actions.
//
// # Data Source
//
// The host read lives in runtime/host (Mounts). On Linux it enumerates
// /proc/mounts and queries each filesystem with statfs(2), reporting
// used/total/free to match df's accounting (reserved blocks count as used).
// Pseudo and virtual filesystems (tmpfs, overlay, cgroup, ...) are hidden by
// default and shown with show_all=true. On non-Linux platforms host reports no
// filesystems and the mode renders a placeholder.
//
// Each mount also carries its block device's read and write throughput over
// the last sampling interval, from /proc/diskstats (runtime/host ReadDisks and
// DiskRates). It needs no privilege. Mounts join their counters by the
// device's major:minor number, so /dev/root and /dev/mapper aliases resolve.
// The counters are read every second (source.RateIntervalMS), independent of
// refresh_ms, and each device keeps a minute of rate history while the mode is
// active. The first second after activation has no rates yet.
//
// The mode, not the styles, judges each mount: source.ViewOf ranks them (root
// first, then most used), gives each its source.Pressure against the
// WarnFill/CritFill thresholds, and picks the focus mount. Styles only map
// pressure to color and place the rows.
//
// # Styles: one def and one function per panel
//
// Every supported panel (capability class x resolution) is declared in its own
// styles/styles_WxH.go file, as three defs: the plain style, "-bars" and
// "-focus". Each def has its own Params and its own build function, and each
// build function calls its variant's layout, buildBarsStyle (bars.go) or
// buildFocusStyle (focus.go). The plain style calls the layout that suits the
// panel: focus on 128x32, bars everywhere else. A panel can be changed alone by
// editing its build function: tune its Params, add calls after the layout, or
// replace the layout entirely.
//
//   - "bars": every filesystem's name, percentage and usage bar, on one line
//     each where the panel is wide enough and two lines each where it is not.
//   - "focus": the focus_mount filesystem's read and write rates with their
//     history, its usage and its free and total space. Graphs sit beside their
//     values where the panel is wide enough and on their own lines where it is
//     not; smaller panels drop the space lines, then the name, then the rates.
//
// styles/core.go defines Params and the def type; styles/color.go holds the
// usage thresholds and colors. A bare resolution requirement means larger panels in the
// same capability class still resolve via the fitness scorer. Style names are
// <capability>-<WxH>[-bars|-focus] and are user-visible, so they never change.
//
// # Policy
//
// style picks a style by name (empty means fitness-based selection). font picks
// the font. refresh_ms sets the sampling interval, unit chooses auto, si or iec
// capacity units (display/surface/textfmt), show_all includes pseudo
// filesystems, and focus_mount picks the mountpoint the focus view shows
// (empty for the first mount).
package storage
