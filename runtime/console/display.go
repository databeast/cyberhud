package console

import (
	"github.com/databeast/cyberhud/display/modeapi"
	"github.com/databeast/cyberhud/display/region"
	"github.com/databeast/cyberhud/hardware/driver"
)

// Display is the running display the console reads and controls. The
// daemon's *region.RegionManager satisfies it.
type Display interface {
	Status() []region.RegionStatus
	Definitions() []region.RegionDefinition
	Regions() []*region.Region
	// ParseRef resolves a region argument once; Lookup and the *Ref
	// switches then address that region, or fail with ErrNoRegion once it
	// is gone.
	ParseRef(arg string) (region.RegionRef, error)
	Lookup(ref region.RegionRef) (*region.Region, int, bool)
	SwitchRef(ref region.RegionRef, mode modeapi.ModeID, cause modeapi.SwitchCause) (modeapi.ModeID, error)
	NextRef(ref region.RegionRef) (modeapi.ModeID, error)
	PrevRef(ref region.RegionRef) (modeapi.ModeID, error)
	Screens() []region.ScreenInfo
	Layouts() map[string][]region.SliceConfig
	ApplyPreset(screen string, preset region.Preset) error
	SetRegionOrientation(target string, o driver.Orientation) error
	Geometry() region.Geometry
}

// Orienter turns whole screens. The daemon's *region.FlushPath satisfies it.
type Orienter interface {
	Orientations() []region.ScreenOrientation
	SetOrientation(screen string, o driver.Orientation) (applied bool, err error)
}
