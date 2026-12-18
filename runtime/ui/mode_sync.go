package ui

import (
	"log"

	"github.com/databeast/cyberhud/display/modeapi"
	"github.com/databeast/cyberhud/display/region"
)

// takeOver forces the shutdown screen onto r while the host reboots, powers
// off or halts (Req 28.3). It is a forced switch: the region's allowed modes
// do not apply. Without a LoopControl (no render loop) it does nothing. A
// region where it fails is tried and logged once.
func (rr *RegionRenderer) takeOver(r *region.Region, lc region.LoopControl) {
	if lc == nil || rr.host == nil || rr.shutdownMode == "" || !rr.host.ShuttingDown(r.Clock().Now()) {
		return
	}
	if modeapi.ModeID(r.CurrentMode()) == rr.shutdownMode || rr.takeoverFailed[r] {
		return
	}
	if err := lc.ForceOnLoop(r, rr.shutdownMode, modeapi.CauseShutdown); err != nil {
		if rr.takeoverFailed == nil {
			rr.takeoverFailed = map[*region.Region]bool{}
		}
		rr.takeoverFailed[r] = true
		log.Printf("region %q: shutdown takeover failed: %v", r.Name(), err)
	}
}
