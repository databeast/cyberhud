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
// "display_dc", "input_key1" and the like (a multi-screen panel's screens are
// "display0_", "display1_"...), GPIO the pin's name.
type PinAssignment struct {
	Label string
	GPIO  string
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
	assignmentByNum := map[int][]string{}
	for _, a := range assignments {
		if n, ok := gpioNumber(a.GPIO); ok {
			assignmentByNum[n] = append(assignmentByNum[n], a.Label)
		}
	}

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
	assignments := def.PinAssignments()
	assignmentByNum := map[int][]string{}
	for _, a := range assignments {
		if n, ok := gpioNumber(a.GPIO); ok {
			assignmentByNum[n] = append(assignmentByNum[n], a.Label)
		}
	}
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

// PinAssignments is every GPIO the panel claims: each screen's control pins
// (and, on a multi-screen panel, its SPI bus), then the input pins.
func (d Definition) PinAssignments() []PinAssignment {
	assignments := []PinAssignment{}
	add := func(label, gpioName string) {
		gpioName = strings.TrimSpace(gpioName)
		if gpioName == "" {
			return
		}
		assignments = append(assignments, PinAssignment{Label: label, GPIO: gpioName})
	}

	// A single-screen panel's pins are "display_*"; each screen of a
	// multi-screen panel reports its own, with its SPI bus pins.
	for i, s := range d.Screens {
		tag := "display"
		if d.Multi() {
			tag = fmt.Sprintf("display%d", i)
			for _, sp := range spiPinsForDevice(s.Wiring.SPI.String()) {
				add(tag+"_"+sp.Label, sp.GPIO)
			}
		}
		add(tag+"_dc", string(s.Wiring.DC))
		add(tag+"_rst", string(s.Wiring.RST))
		add(tag+"_bl", string(s.Wiring.BL))
		add(tag+"_busy", string(s.Wiring.Busy))
	}

	add("input_key1", d.Inputs.Key1)
	add("input_key2", d.Inputs.Key2)
	add("input_key3", d.Inputs.Key3)
	add("input_up", d.Inputs.JoyUp)
	add("input_down", d.Inputs.JoyDown)
	add("input_left", d.Inputs.JoyLeft)
	add("input_right", d.Inputs.JoyRight)
	add("input_press", d.Inputs.JoyPressed)
	return assignments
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
