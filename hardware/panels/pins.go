package panels

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/databeast/cyberhud/hardware/driver"
)

// Canonical GPIO pin-name constants used by panel definitions.
const (
	GPIO0  = "GPIO0"
	GPIO1  = "GPIO1"
	GPIO2  = "GPIO2"
	GPIO3  = "GPIO3"
	GPIO4  = "GPIO4"
	GPIO5  = "GPIO5"
	GPIO6  = "GPIO6"
	GPIO7  = "GPIO7"
	GPIO8  = "GPIO8"
	GPIO9  = "GPIO9"
	GPIO10 = "GPIO10"
	GPIO11 = "GPIO11"
	GPIO12 = "GPIO12"
	GPIO13 = "GPIO13"
	GPIO14 = "GPIO14"
	GPIO15 = "GPIO15"
	GPIO16 = "GPIO16"
	GPIO17 = "GPIO17"
	GPIO18 = "GPIO18"
	GPIO19 = "GPIO19"
	GPIO20 = "GPIO20"
	GPIO21 = "GPIO21"
	GPIO22 = "GPIO22"
	GPIO23 = "GPIO23"
	GPIO24 = "GPIO24"
	GPIO25 = "GPIO25"
	GPIO26 = "GPIO26"
	GPIO27 = "GPIO27"
)

// PinAssignment is one GPIO a panel claims and what for: Label is
// "display_dc", "input_up" (an input is "input_" and its lowercase ID) and the like (a multi-screen panel's screens are
// "display0_", "display1_"...), GPIO the pin's name.
//
// Bus names the shared bus the pin serves ("I2C1"), when the panel shares the
// pin with other devices on that bus rather than taking it alone: a display on
// I2C1 does not conflict with the STEMMA QT connectors on the same bus.
type PinAssignment struct {
	Label string
	GPIO  string
	Bus   string
}

// PinNames is the GPIOs the panel claims, sorted and without repeats: those
// its screens use, and those its inputs use.
func (d Definition) PinNames() (display, input []string) {
	seen := map[string]bool{}
	for _, a := range d.PinAssignments() {
		if seen[a.GPIO] {
			continue
		}
		seen[a.GPIO] = true
		if strings.HasPrefix(a.Label, "input_") {
			input = append(input, a.GPIO)
		} else {
			display = append(display, a.GPIO)
		}
	}
	byNumber := func(s []string) {
		sort.Slice(s, func(i, j int) bool {
			a, aOK := gpioNumber(s[i])
			b, bOK := gpioNumber(s[j])
			if aOK && bOK {
				return a < b
			}
			return s[i] < s[j]
		})
	}
	byNumber(display)
	byNumber(input)
	return display, input
}

type connectorReport struct {
	Name        string
	Kind        string
	Pins        string
	Status      string
	Conflicts   []string
	Description string
}

// BuildPinReport renders a connector/pin conflict report for one panel.
func BuildPinReport(def Definition) string {
	assignments := def.PinAssignments()
	assignmentByNum := byNumber(assignments)

	connectors := cyberhudConnectors()
	for i := range connectors {
		connectors[i].Conflicts = connectorConflicts(connectors[i], assignmentByNum)
		if len(connectors[i].Conflicts) > 0 {
			connectors[i].Status = "conflict"
		}
	}

	var sb strings.Builder
	fmt.Fprintf(&sb, "OK pin report\n")
	fmt.Fprintf(&sb, "  panel=%s controller=%s\n", def.Name, def.ControllerName())
	if def.controllerKnown() && def.Primary().Geometry().Capability.Mono() {
		sb.WriteString("  display_mode=monochrome\n")
	}
	if len(assignments) == 0 {
		sb.WriteString("  display_pins=(none)\n")
	} else {
		sb.WriteString("  display_pins:\n")
		sort.Slice(assignments, func(i, j int) bool {
			iNum, iOK := gpioNumber(assignments[i].GPIO)
			jNum, jOK := gpioNumber(assignments[j].GPIO)
			if iOK && jOK && iNum != jNum {
				return iNum < jNum
			}
			return assignments[i].Label < assignments[j].Label
		})
		for _, a := range assignments {
			fmt.Fprintf(&sb, "    %-12s %s\n", a.Label+":", a.GPIO)
		}
	}
	if len(connectors) > 0 {
		sb.WriteString("  connectors:\n")
		for _, c := range connectors {
			fmt.Fprintf(&sb, "    %-24s kind=%s pins=%s status=%s", c.Name+":", c.Kind, c.Pins, c.Status)
			if c.Description != "" {
				fmt.Fprintf(&sb, " (%s)", c.Description)
			}
			if len(c.Conflicts) > 0 {
				fmt.Fprintf(&sb, " conflict_with=%s", strings.Join(c.Conflicts, ","))
			}
			sb.WriteString("\n")
		}
	}
	return sb.String()
}

// PinNotices returns informational messages about cyberhud GPIO output
// connectors that are unavailable because the active display panel is using
// those pins.
func PinNotices(def Definition) []string {
	assignmentByNum := byNumber(def.PinAssignments())
	var out []string
	for _, c := range cyberhudConnectors() {
		if c.Kind != "GPIO" {
			continue
		}
		conflicts := connectorConflicts(c, assignmentByNum)
		if len(conflicts) == 0 {
			continue
		}
		out = append(out, fmt.Sprintf("cyberhud output %s unavailable (GPIO claimed by %s)", c.Name, strings.Join(conflicts, ",")))
	}
	return out
}

// PinAssignments is every GPIO the panel claims: for each screen, the pins of
// its bus (SPI or I2C), its control pins and the pins the kernel drives for
// it; then the input pins.
func (d Definition) PinAssignments() []PinAssignment {
	assignments := []PinAssignment{}
	add := func(a PinAssignment) {
		a.GPIO = strings.TrimSpace(a.GPIO)
		if a.GPIO == "" {
			return
		}
		assignments = append(assignments, a)
	}

	// A single-screen panel's pins are "display_*"; each screen of a
	// multi-screen panel reports its own as "display<N>_*".
	for i, s := range d.Screens {
		tag := "display"
		if d.Multi() {
			tag = fmt.Sprintf("display%d", i)
		}
		for _, bus := range [][]PinAssignment{s.SPIPins(), s.I2CPins()} {
			for _, a := range bus {
				a.Label = tag + "_" + a.Label
				add(a)
			}
		}
		add(PinAssignment{Label: tag + "_dc", GPIO: string(s.Wiring.DC)})
		add(PinAssignment{Label: tag + "_rst", GPIO: string(s.Wiring.RST)})
		add(PinAssignment{Label: tag + "_bl", GPIO: string(s.Wiring.BL)})
		add(PinAssignment{Label: tag + "_busy", GPIO: string(s.Wiring.Busy)})
		for _, a := range s.Wiring.Kernel {
			a.Label = tag + "_" + a.Label
			add(a)
		}
	}

	for _, in := range d.Inputs {
		add(PinAssignment{Label: "input_" + strings.ToLower(string(in.ID)), GPIO: in.Pin})
	}
	return assignments
}

// ClaimedPins is the BCM number of every GPIO the panel takes for itself,
// sorted and without repeats: every pin of PinAssignments except those of a
// bus it shares (see SharedPins). The GPIO modes leave these pins out, since
// the panel owns them.
func (d Definition) ClaimedPins() []int {
	return d.pinNumbers(func(a PinAssignment) bool { return a.Bus == "" })
}

// SharedPins is the BCM number of every GPIO of a bus the panel shares with
// other devices (a display on I2C1), sorted and without repeats. The GPIO
// modes show these pins' bus, marked as shared with the display.
func (d Definition) SharedPins() []int {
	return d.pinNumbers(func(a PinAssignment) bool { return a.Bus != "" })
}

// pinNumbers is the sorted, distinct BCM numbers of the assignments keep
// accepts. A pin the panel both shares and owns (a DPI panel's data line on
// an I2C pin) is owned, so it is never shared.
func (d Definition) pinNumbers(keep func(PinAssignment) bool) []int {
	owned := map[int]bool{}
	for _, a := range d.PinAssignments() {
		if n, ok := gpioNumber(a.GPIO); ok && a.Bus == "" {
			owned[n] = true
		}
	}
	seen := map[int]bool{}
	for _, a := range d.PinAssignments() {
		if n, ok := gpioNumber(a.GPIO); ok && keep(a) && (a.Bus == "" || !owned[n]) {
			seen[n] = true
		}
	}
	out := make([]int, 0, len(seen))
	for n := range seen {
		out = append(out, n)
	}
	sort.Ints(out)
	return out
}

// I2CPins is the GPIOs the screen's I2C bus uses, labelled "sda" and "scl"
// and marked with the bus they serve, since an I2C bus is shared with the
// other devices on it. It is none for a screen the daemon does not drive over
// I2C, and for a bus cyberhud does not know. A screen that names no bus is on
// the platform default, I2C1.
func (s Screen) I2CPins() []PinAssignment {
	drv, ok := driver.Get(string(s.Controller.Normal()))
	if !ok || drv.NewHost != nil || drv.NewI2C == nil {
		return nil
	}
	if s.Wiring.I2C == "" && drv.NewSPI != nil {
		return nil // driven over SPI, as the daemon does with no I2C bus named
	}
	return i2cPinsForBus(s.Wiring.I2C)
}

func i2cPinsForBus(name string) []PinAssignment {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "", "/dev/i2c-1", "i2c1", "1":
		return []PinAssignment{{Label: "sda", GPIO: GPIO2, Bus: "I2C1"}, {Label: "scl", GPIO: GPIO3, Bus: "I2C1"}}
	case "/dev/i2c-0", "i2c0", "0":
		return []PinAssignment{{Label: "sda", GPIO: GPIO0, Bus: "I2C0"}, {Label: "scl", GPIO: GPIO1, Bus: "I2C0"}}
	default:
		return nil
	}
}

// SPIPins is the GPIOs the screen's SPI bus uses (MOSI, SCLK and its chip
// select), labelled "mosi", "sclk" and "cs". It is none for a screen the
// daemon does not drive over SPI (one wired to an I2C bus, or whose
// controller has no SPI driver), and for a bus cyberhud does not know.
func (s Screen) SPIPins() []PinAssignment {
	drv, ok := driver.Get(string(s.Controller.Normal()))
	if !ok || drv.NewSPI == nil || s.Wiring.I2C != "" {
		return nil
	}
	return spiPinsForDevice(s.Wiring.SPI.String())
}

func spiPinsForDevice(name string) []PinAssignment {
	name = strings.ToUpper(strings.TrimSpace(name))
	switch name {
	case "SPI0.0":
		return []PinAssignment{{Label: "mosi", GPIO: GPIO10}, {Label: "sclk", GPIO: GPIO11}, {Label: "cs", GPIO: GPIO8}}
	case "SPI0.1":
		return []PinAssignment{{Label: "mosi", GPIO: GPIO10}, {Label: "sclk", GPIO: GPIO11}, {Label: "cs", GPIO: GPIO7}}
	case "SPI1.0":
		return []PinAssignment{{Label: "mosi", GPIO: GPIO20}, {Label: "sclk", GPIO: GPIO21}, {Label: "cs", GPIO: GPIO18}}
	case "SPI1.1":
		return []PinAssignment{{Label: "mosi", GPIO: GPIO20}, {Label: "sclk", GPIO: GPIO21}, {Label: "cs", GPIO: GPIO17}}
	default:
		return nil
	}
}

// byNumber groups assignments by BCM number.
func byNumber(assignments []PinAssignment) map[int][]PinAssignment {
	out := map[int][]PinAssignment{}
	for _, a := range assignments {
		if n, ok := gpioNumber(a.GPIO); ok {
			out[n] = append(out[n], a)
		}
	}
	return out
}

func gpioNumber(name string) (int, bool) {
	name = strings.ToUpper(strings.TrimSpace(name))
	if !strings.HasPrefix(name, "GPIO") {
		return 0, false
	}
	if n, err := strconv.Atoi(strings.TrimPrefix(name, "GPIO")); err == nil {
		return n, true
	}
	return 0, false
}
