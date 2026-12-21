package driver_test

import (
	"testing"

	"github.com/databeast/cyberhud/hardware/driver"

	// Register every real hardware driver so the registry is complete. This is
	// lever 1 of the capability-utilization work: a single gate that proves every
	// driver honestly declares what its DrawImage actually drives. A new driver
	// that forgets to declare its Capability — the exact mistake that left
	// is31fl3731 silently understated as mono — fails here at build time instead
	// of shipping a panel that renders below its hardware.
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

// TestEveryDriverDeclaresCapability asserts that every driver declares a valid
// capability. The zero value is Unset precisely so that omission is a failure
// rather than a silent default to mono, the trap that once hid the is31fl3731
// under-declaration. Capability is the one declaration: its depth and refresh
// class are derived from it.
func TestEveryDriverDeclaresCapability(t *testing.T) {
	for _, id := range driver.Names() {
		def, ok := driver.Get(id)
		if !ok {
			t.Fatalf("driver %q registered but Get failed", id)
		}
		if !def.Capability.Valid() {
			t.Errorf("driver %q declares no valid capability (%v)", id, def.Capability)
		}
	}
}
