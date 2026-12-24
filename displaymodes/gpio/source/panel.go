package source

import (
	"fmt"
	"strconv"
	"strings"

	gpiomgr "github.com/databeast/cyberhud/hardware/gpio"
)

// PanelPin is one GPIO the display panel uses and what for, as the panel
// reports it (panels.PinAssignment): Label is "display_dc", "display1_cs",
// "input_up" and the like, GPIO the BCM number, Shared whether the pin is on
// a bus the panel shares.
type PanelPin struct {
	Label  string
	GPIO   int
	Shared bool
}

// PanelPins is the display panel's pins. The panel is the daemon's, so it
// wires them in (see the mode's SetPanelPins); none when there is no panel.
var PanelPins []PanelPin

// PanelRows is the panel view: the pins the display panel uses, the screen's
// first, then its inputs', each group under a header row. Each function is
// one row: its name, its GPIO number and what the pin is doing right now,
// from states (the manager's PanelSnapshot, joined by number; a shared bus
// pin, which the manager tracks among the user's pins, is found in pins). A
// function spread over many pins (a DPI video bus) is one row counting them.
func PanelRows(panel []PanelPin, states, pins []gpiomgr.PinState) []TextRow {
	byNum := map[int]gpiomgr.PinState{}
	for _, s := range pins {
		byNum[s.Number] = s
	}
	for _, s := range states {
		byNum[s.Number] = s
	}

	type function struct {
		label  string
		pins   []int
		shared bool
	}
	var screen, inputs []*function
	index := map[string]*function{}
	for _, p := range panel {
		f, ok := index[p.Label]
		if !ok {
			f = &function{label: p.Label}
			index[p.Label] = f
			if strings.HasPrefix(p.Label, "input_") {
				inputs = append(inputs, f)
			} else {
				screen = append(screen, f)
			}
		}
		f.pins = append(f.pins, p.GPIO)
		f.shared = f.shared || p.Shared
	}

	var rows []TextRow
	group := func(key string, header []string, fns []*function) {
		if len(fns) == 0 {
			return
		}
		rows = append(rows, TextRow{Candidates: header, Lit: true, Item: Item{Key: key}})
		for _, f := range fns {
			rows = append(rows, panelRow(f.label, f.pins, f.shared, byNum))
		}
	}
	group("screen", []string{"display pins", "display"}, screen)
	group("inputs", []string{"input pins", "inputs"}, inputs)
	return rows
}

// panelRow is one panel function's row: "DC 25 ~40Hz", "BL 24 HI",
// "SDA 2 I2C1 shared", or for a function on many pins "DPI 22 pins".
func panelRow(label string, pins []int, shared bool, byNum map[int]gpiomgr.PinState) TextRow {
	name := panelFunctionName(label)
	if len(pins) > 1 {
		text := fmt.Sprintf("%s %d pins", name, len(pins))
		return TextRow{Candidates: []string{text, name}, Lit: true, Child: true, Item: Item{Key: label, State: text}}
	}
	n := pins[0]
	st, ok := byNum[n]
	what, lit := "--", false
	switch {
	case !ok || (st.Mode == gpiomgr.ModeUnknown && st.Func == ""):
		// Not readable on this host.
	case st.BusGroup() != "":
		what, lit = st.BusGroup(), true
	default:
		what, lit = st.LevelLabel(), st.Activity == gpiomgr.Cycling || bool(st.Level)
	}
	if shared {
		what += " shared"
	}
	state := what
	if ok && st.Activity == gpiomgr.Cycling {
		state = "~"
	}
	num := strconv.Itoa(n)
	return TextRow{
		Candidates: []string{name + " " + num + " " + what, name + " " + what, name + " " + num},
		Lit:        lit,
		Child:      true,
		Item:       Item{Key: label, State: state},
	}
}

// panelFunctionName is a panel pin label as a row shows it: "display_dc" is
// "DC", "display1_cs" is "S1 CS" (screen 1 of a multi-screen panel),
// "display_initsclk" is "INIT SCLK", "input_up" is "UP".
func panelFunctionName(label string) string {
	group, role, ok := strings.Cut(label, "_")
	if !ok {
		return strings.ToUpper(label)
	}
	for _, prefix := range []string{"init", "touch"} {
		if rest, ok := strings.CutPrefix(role, prefix); ok && rest != "" {
			role = prefix + " " + rest
		}
	}
	name := strings.ToUpper(role)
	if screen, ok := strings.CutPrefix(group, "display"); ok && screen != "" {
		name = "S" + screen + " " + name
	}
	return name
}
