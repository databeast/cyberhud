// Package baseline holds golden tests that record behaviour the architecture
// remediation must preserve. Each golden is captured from the code as it was
// before the remediation started, so a later change that alters it shows up as
// a test failure. Run with CYBERHUD_UPDATE_GOLDEN=1 to accept an intended
// change.
package baseline

import (
	"sort"
	"testing"

	"github.com/databeast/cyberhud/hardware/driver"
	"github.com/databeast/cyberhud/hardware/panels"
	"github.com/databeast/cyberhud/internal/cyberhudd"
	"github.com/databeast/cyberhud/internal/golden"

	_ "github.com/databeast/cyberhud/display/modes/all"
	_ "github.com/databeast/cyberhud/hardware/panels/all"

	// Every driver, including those no panel uses yet.
	_ "github.com/databeast/cyberhud/hardware/driver/epd4in26"
	_ "github.com/databeast/cyberhud/hardware/driver/gc9a01a"
	_ "github.com/databeast/cyberhud/hardware/driver/ht16k33"
	_ "github.com/databeast/cyberhud/hardware/driver/ili9341"
	_ "github.com/databeast/cyberhud/hardware/driver/ili9486"
	_ "github.com/databeast/cyberhud/hardware/driver/is31fl3731"
	_ "github.com/databeast/cyberhud/hardware/driver/is31fl3741"
	_ "github.com/databeast/cyberhud/hardware/driver/max7219"
	_ "github.com/databeast/cyberhud/hardware/driver/sh1106"
	_ "github.com/databeast/cyberhud/hardware/driver/sharpmem"
	_ "github.com/databeast/cyberhud/hardware/driver/ssd1305"
	_ "github.com/databeast/cyberhud/hardware/driver/ssd1306"
	_ "github.com/databeast/cyberhud/hardware/driver/ssd1325"
	_ "github.com/databeast/cyberhud/hardware/driver/ssd1351"
	_ "github.com/databeast/cyberhud/hardware/driver/ssd1680"
	_ "github.com/databeast/cyberhud/hardware/driver/ssd1681"
	_ "github.com/databeast/cyberhud/hardware/driver/ssd1681_tricolor"
	_ "github.com/databeast/cyberhud/hardware/driver/st7735s"
	_ "github.com/databeast/cyberhud/hardware/driver/st7789"
	_ "github.com/databeast/cyberhud/hardware/driver/uc8179"
	_ "github.com/databeast/cyberhud/hardware/driver/wayland"
)

// driverRow is the capability data one driver declares in the registry.
// Monochrome and IsEPaper are derived the way the old fields were declared, so
// the table recorded before Requirement 1 still checks them.
type driverRow struct {
	ID         string
	ColorDepth string
	Capability string
	Monochrome bool
	IsEPaper   bool
}

// TestDriverCapabilityTable records the capability facts every driver
// declares, so the move to one typed Capability (Requirement 1) can be checked
// against them.
func TestDriverCapabilityTable(t *testing.T) {
	var rows []driverRow
	for _, id := range driver.Names() {
		def, ok := driver.Get(id)
		if !ok {
			t.Fatalf("driver %q listed but not found", id)
		}
		rows = append(rows, driverRow{
			ID:         def.ID,
			ColorDepth: def.Capability.Depth().String(),
			Capability: def.Capability.String(),
			Monochrome: def.Capability.Mono(),
			IsEPaper:   def.RetainsWithoutPower,
		})
	}
	golden.AssertJSON(t, "testdata/drivers.json", rows)
}

// panelRow is one registered panel and the regions the daemon plans for it.
type panelRow struct {
	Definition panels.Definition
	Plan       []planRow
}

// planRow is one planned region: what the daemon would run on it at startup.
type planRow struct {
	Index      int
	Name       string
	Controller string
	Modes      []string
	Default    string
}

// TestPanelDump records every registered panel definition and the per-screen
// plan the daemon builds from it, for Requirements 45, 46 and 49.
func TestPanelDump(t *testing.T) {
	all := panels.All()
	names := make([]string, 0, len(all))
	for name := range all {
		names = append(names, name)
	}
	sort.Strings(names)

	rows := make([]panelRow, 0, len(names))
	for _, name := range names {
		def := all[name]
		var plan []planRow
		// Panels never set InputEnabled, and the boot override is the
		// daemon's, not the panel's, so neither is part of the dump.
		for _, r := range cyberhudd.PlanRegions(def, false, nil) {
			plan = append(plan, planRow{
				Index:      r.Index,
				Name:       r.Name,
				Controller: r.Controller,
				Modes:      r.Modes,
				Default:    r.Default,
			})
		}
		rows = append(rows, panelRow{Definition: def, Plan: plan})
	}
	golden.AssertJSON(t, "testdata/panels.json", rows)
}
