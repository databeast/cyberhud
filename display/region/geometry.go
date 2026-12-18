package region

import (
	"fmt"
	"strings"
)

// RegionGeometry is one region's placement within the virtual display, in
// virtual-display pixels: X/Y is the top-left origin, W/H the size.
type RegionGeometry struct {
	Index int
	Name  string
	Alias string
	X     int
	Y     int
	W     int
	H     int
}

// Geometry is the placement of every region within the virtual display.
type Geometry struct {
	VirtualW int
	VirtualH int
	Regions  []RegionGeometry
}

// Geometry returns the virtual display's size and each region's rectangle.
func (rm *RegionManager) Geometry() Geometry {
	vb := rm.VirtualBounds()
	regions := rm.Regions()
	out := Geometry{VirtualW: vb.Dx(), VirtualH: vb.Dy(), Regions: make([]RegionGeometry, 0, len(regions))}
	for i, r := range regions {
		b := r.Bounds()
		out.Regions = append(out.Regions, RegionGeometry{
			Index: i, Name: r.Name(), Alias: r.Alias(),
			X: b.Min.X, Y: b.Min.Y, W: b.Dx(), H: b.Dy(),
		})
	}
	return out
}

// ApplyPreset replaces the regions of the named screen with the panes of a
// layout preset. PresetFull returns the screen to its single starting region
// ([RegionManager.ResetLayout]). See [RegionManager.ReplaceLayout] for what
// happens to the old regions and when the change takes effect.
func (rm *RegionManager) ApplyPreset(screen string, preset Preset) error {
	screens := rm.Screens()
	names := make([]string, 0, len(screens))
	for _, sc := range screens {
		names = append(names, sc.Name)
		if !strings.EqualFold(sc.Name, strings.TrimSpace(screen)) {
			continue
		}
		if preset == PresetFull {
			return rm.ResetLayout(sc.Name)
		}
		slices, err := SlicesFromPreset(preset, sc.Size)
		if err != nil {
			return err
		}
		return rm.ReplaceLayout(sc.Name, slices)
	}
	return fmt.Errorf("no screen named %q; available: %s", screen, strings.Join(names, ", "))
}
