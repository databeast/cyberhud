package tests

import (
	"testing"

	"github.com/databeast/cyberhud/display/catalog"

	// Each mode's init() publishes its catalog definition and commands. These
	// checks live here rather than in display/catalog so the catalog package's
	// own test binary does not have to link every mode.
	_ "github.com/databeast/cyberhud/display/modes/clock"
	_ "github.com/databeast/cyberhud/display/modes/dashboard"
	_ "github.com/databeast/cyberhud/display/modes/gpio"
	_ "github.com/databeast/cyberhud/display/modes/gpio_control"
	_ "github.com/databeast/cyberhud/display/modes/image"
	_ "github.com/databeast/cyberhud/display/modes/menu"
	_ "github.com/databeast/cyberhud/display/modes/serial"
	_ "github.com/databeast/cyberhud/display/modes/stemma"
	_ "github.com/databeast/cyberhud/display/modes/system"
	_ "github.com/databeast/cyberhud/display/modes/systemd"
	_ "github.com/databeast/cyberhud/display/modes/ticker"
	_ "github.com/databeast/cyberhud/display/modes/usb"
)

func TestDescribeRegisteredModeIncludesOptions(t *testing.T) {
	def, ok := catalog.Describe("ticker")
	if !ok {
		t.Fatal("Describe(ticker) expected ok=true")
	}
	if def.Title != "Ticker" {
		t.Fatalf("Describe(ticker)=%+v", def)
	}
	if len(def.Options) == 0 {
		t.Fatalf("Describe(ticker).Options expected published options")
	}
	if def.Options[0].Key == "" {
		t.Fatalf("Describe(ticker).Options[0] missing key: %+v", def.Options[0])
	}
}

func TestCatalogIDsIncludeEveryBuiltInMode(t *testing.T) {
	seen := map[string]bool{}
	for _, id := range catalog.IDs() {
		seen[id] = true
	}
	for _, want := range []string{"systemd", "menu", "dashboard", "stemma", "gpio", "gpio-control", "system", "ticker", "image", "usb", "serial", "clock"} {
		if !seen[want] {
			t.Fatalf("IDs() missing %q: %v", want, catalog.IDs())
		}
	}
}

func TestModeCommandsRegistered(t *testing.T) {
	for _, verb := range []string{"ticker", "image", "usb", "serial"} {
		cmd, ok := catalog.Command(verb)
		if !ok {
			t.Fatalf("Command(%q) missing", verb)
		}
		if cmd.Verb != verb {
			t.Fatalf("Command(%q).Verb=%q", verb, cmd.Verb)
		}
		if cmd.Handle == nil {
			t.Fatalf("Command(%q).Handle is nil", verb)
		}
	}
}
