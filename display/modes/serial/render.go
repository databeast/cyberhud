package serial

import (
	"github.com/databeast/cyberhud/display/modes/serial/source"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
)

// snapshotNow reads the monitor's state. Tests replace it with a fixed state.
var snapshotNow = source.SnapshotNow

// BuildView resolves the serial style for the panel and lets it place the
// current snapshot. All logic — the monitor goroutine, ANSI parsing, snapshot
// assembly — lives in the source package; this only dispatches through the
// registry, exactly like clock/wifi/pager.
func BuildView(hints textlayout.TextHints) style.ViewData {
	v := source.View{Snapshot: snapshotNow(), Settings: source.SettingsOf(PolicySnapshot())}

	// Registry-based dispatch: configured → alias → fitness.
	res := style.ResolveStyle(serialRegistry, hints, "serial", "")
	return res.Finish(res.Style.Build(v, res.Context(hints)))
}
