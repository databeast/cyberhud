package source

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	gpiomgr "github.com/databeast/cyberhud/hardware/gpio"
	"github.com/databeast/cyberhud/runtime/host"
)

// TextRow is one row of a text view, resolved for display: its text in
// descending order of detail (a style draws the first that fits its width,
// so a narrow panel loses detail rather than clipping), whether it is live,
// whether it sits under the row before it, and what it is doing as far as
// paging goes.
type TextRow struct {
	Candidates []string
	Lit        bool
	Child      bool
	Item       Item
}

// HostBuses is what the kernel says about the buses: its SPI and I2C devices
// and I2C clocks. The bus view reads it each frame through HostBusesOf.
type HostBuses struct {
	SPI      []host.SPIDevice
	I2C      []host.I2CDevice
	I2CClock map[int]host.Frequency
}

// HostBusesOf reads the kernel's bus facts for the I2C buses in i2cBuses. A
// test replaces it.
var HostBusesOf = func(i2cBuses []int) HostBuses {
	hb := HostBuses{SPI: host.SPIDevices(), I2C: host.I2CDevices(), I2CClock: map[int]host.Frequency{}}
	for _, n := range i2cBuses {
		if f, ok := host.I2CClock(n); ok {
			hb.I2CClock[n] = f
		}
	}
	return hb
}

// ScannedDevice is one device an I2C bus scan knows: its bus (as
// "/dev/i2c-1"), address and name, and whether it answered the last scan.
type ScannedDevice struct {
	Bus     string
	Addr    uint16
	Name    string
	Present bool
}

// ScannedDevices is the devices the STEMMA scanner knows, while it is
// running; nil otherwise. The scanner is the stemma mode's, so the daemon,
// which has both modes, wires it in (see SetScannedDevices); the bus view
// never starts it, since its probes would show up as the bus use it
// measures. A test replaces it.
var ScannedDevices = func() []ScannedDevice { return nil }

// busPin is one pin of a bus: its role on the bus ("MOSI", "SDA", "TX",
// "CE0"), its place on the header, and how its samples went.
type busPin struct {
	role  string
	phys  int
	state gpiomgr.PinState
}

// bus is one bus or peripheral, by name, with its pins in header order.
type bus struct {
	name   string
	pins   []busPin
	shared bool
}

// busNumber is the index in a bus name ("SPI0" is 0, "I2C1" is 1), -1 when
// it has none.
func (b bus) number() int {
	i := len(b.name)
	for i > 0 && b.name[i-1] >= '0' && b.name[i-1] <= '9' {
		i--
	}
	n, err := strconv.Atoi(b.name[i:])
	if err != nil {
		return -1
	}
	return n
}

// pin is the bus's pin of role, and whether it has one.
func (b bus) pin(role string) (busPin, bool) {
	for _, p := range b.pins {
		if p.role == role {
			return p, true
		}
	}
	return busPin{}, false
}

// BusRows is the bus view of pins: for each bus on the header, a header row
// (its name, how busy it was, its clock where the kernel says, and whether
// the display shares it), a row of its pins by role and header position, and
// a row for each thing on it: an SPI bus's chip selects with the kernel
// device behind each and how busy each was, an I2C bus's devices, a UART's
// transmit and receive lines, a PWM's duty. Buses come in name order.
func BusRows(pins []gpiomgr.PinState) []TextRow {
	buses := groupBuses(pins)
	var i2c []int
	for _, b := range buses {
		if strings.HasPrefix(b.name, "I2C") {
			i2c = append(i2c, b.number())
		}
	}
	hb := HostBusesOf(i2c)
	scanned := ScannedDevices()

	var rows []TextRow
	for _, b := range buses {
		rows = append(rows, busRows(b, hb, scanned)...)
	}
	return rows
}

// groupBuses gathers the bus pins of pins by bus, in name order.
func groupBuses(pins []gpiomgr.PinState) []bus {
	phys := map[int]int{}
	for _, hp := range header40 {
		if hp.Class == ClassGPIO {
			phys[hp.BCM] = hp.Phys
		}
	}
	byName := map[string]*bus{}
	var names []string
	for _, p := range pins {
		name := p.BusGroup()
		if name == "" {
			continue
		}
		b, ok := byName[name]
		if !ok {
			b = &bus{name: name}
			byName[name] = b
			names = append(names, name)
		}
		_, role, _ := strings.Cut(p.Func, "_")
		b.pins = append(b.pins, busPin{role: role, phys: phys[p.Number], state: p})
		b.shared = b.shared || p.Shared
	}
	sort.Strings(names)
	out := make([]bus, 0, len(names))
	for _, n := range names {
		b := *byName[n]
		sort.Slice(b.pins, func(i, j int) bool { return b.pins[i].phys < b.pins[j].phys })
		out = append(out, b)
	}
	return out
}

// low is how busy a line that idles HIGH was: its share of samples LOW.
func low(p busPin) gpiomgr.Share { return 1 - p.state.HighShare }

// pct writes a share as "12%".
func pct(s gpiomgr.Share) string { return fmt.Sprintf("%d%%", s.Percent()) }

// state is a share's paging state: whether it is in use at all, so its
// percentage moving is not a change but a quiet line starting is.
func state(s gpiomgr.Share) string {
	if s.Percent() > 0 {
		return "busy"
	}
	return "idle"
}

func busRows(b bus, hb HostBuses, scanned []ScannedDevice) []TextRow {
	var lines []TextRow
	busy, hasBusy := gpiomgr.Share(0), false
	clock := ""
	child := func(key, st string, lit bool, candidates ...string) {
		lines = append(lines, TextRow{Candidates: candidates, Lit: lit, Child: true, Item: Item{Key: b.name + "/" + key, State: st}})
	}

	switch {
	case strings.HasPrefix(b.name, "SPI"):
		devs := map[int]string{}
		for _, d := range hb.SPI {
			if d.Bus == b.number() {
				devs[d.ChipSelect] = d.Driver
			}
		}
		for _, p := range b.pins {
			cs, ok := strings.CutPrefix(p.role, "CE")
			if !ok {
				continue
			}
			n, _ := strconv.Atoi(cs)
			use := low(p)
			busy, hasBusy = max(busy, use), true
			drv, known := devs[n]
			switch {
			case !known:
				drv = "no device"
			case drv == "":
				drv = "no driver"
			}
			child(p.role, state(use)+drv, use.Percent() > 0,
				fmt.Sprintf("%s %s %s", p.role, drv, pct(use)),
				fmt.Sprintf("%s %s", p.role, pct(use)))
		}
	case strings.HasPrefix(b.name, "I2C"):
		if scl, ok := b.pin("SCL"); ok {
			busy, hasBusy = low(scl), true
		}
		if f, ok := hb.I2CClock[b.number()]; ok {
			clock = fmt.Sprintf("%dkHz", f/1000)
		}
		for _, d := range i2cDevices(b.number(), hb.I2C, scanned) {
			child(fmt.Sprintf("%02X", d.addr), d.state(), d.present,
				fmt.Sprintf("%s0x%02X %s", d.mark(), d.addr, d.name),
				fmt.Sprintf("%s0x%02X %s", d.mark(), d.addr, firstWord(d.name)),
				fmt.Sprintf("%s0x%02X", d.mark(), d.addr))
		}
	case strings.HasPrefix(b.name, "UART"):
		var parts, short []string
		st := ""
		for _, role := range []string{"TX", "RX"} {
			if p, ok := b.pin(role); ok {
				use := low(p)
				busy, hasBusy = max(busy, use), true
				parts = append(parts, role+" "+pct(use))
				short = append(short, pct(use))
				st += state(use)
			}
		}
		if len(parts) > 0 {
			child("lines", st, busy.Percent() > 0, strings.Join(parts, "  "), strings.Join(short, " "))
		}
	case strings.HasPrefix(b.name, "PWM"):
		for _, p := range b.pins {
			duty := p.state.HighShare
			child(strconv.Itoa(p.phys), state(duty), duty.Percent() > 0,
				fmt.Sprintf("pin %d duty %s", p.phys, pct(duty)),
				fmt.Sprintf("%d %s", p.phys, pct(duty)))
		}
	}

	return append([]TextRow{busHeader(b, busy, hasBusy, clock), busPinsRow(b)}, lines...)
}

// busHeader is a bus's header row: "I2C1 100kHz 3% busy, shared" at most,
// down to its bare name.
func busHeader(b bus, busy gpiomgr.Share, hasBusy bool, clock string) TextRow {
	full := []string{b.name}
	if clock != "" {
		full = append(full, clock)
	}
	short := []string{b.name}
	st := "up"
	if hasBusy {
		full = append(full, pct(busy)+" busy")
		short = append(short, pct(busy))
		st = state(busy)
	}
	tag := ""
	if b.shared {
		tag = ", shared"
		st += " shared"
	}
	candidates := []string{strings.Join(full, " ") + tag}
	if b.shared {
		candidates = append(candidates, strings.Join(short, " ")+" shared")
	}
	candidates = append(candidates, strings.Join(short, " "), b.name)
	return TextRow{Candidates: candidates, Lit: true, Item: Item{Key: b.name, State: st}}
}

// busPinsRow is a bus's pins by role and header position, "MOSI 19 MISO 21",
// or only the positions where that does not fit.
func busPinsRow(b bus) TextRow {
	var full, short []string
	for _, p := range b.pins {
		full = append(full, fmt.Sprintf("%s %d", p.role, p.phys))
		short = append(short, strconv.Itoa(p.phys))
	}
	return TextRow{
		Candidates: []string{strings.Join(full, " "), "pins " + strings.Join(short, " "), strings.Join(short, " ")},
		Child:      true,
		Item:       Item{Key: b.name + "/pins", State: strings.Join(short, " ")},
	}
}

// i2cDevice is one device on an I2C bus, from the kernel or the STEMMA
// scanner: its address, what to call it, and whether it answered the last
// scan (kernel devices without a scan are taken as present).
type i2cDevice struct {
	addr    uint16
	name    string
	present bool
}

func (d i2cDevice) mark() string {
	if d.present {
		return ""
	}
	return "-"
}

func (d i2cDevice) state() string {
	if d.present {
		return "present " + d.name
	}
	return "absent " + d.name
}

// i2cDevices merges the kernel's devices on bus n with the scanner's, in
// address order. A device the kernel binds a driver to is named by its
// driver; one only the scanner knows, by the scanner's name for its address.
func i2cDevices(n int, kernel []host.I2CDevice, scanned []ScannedDevice) []i2cDevice {
	byAddr := map[uint16]*i2cDevice{}
	path := fmt.Sprintf("/dev/i2c-%d", n)
	for _, d := range scanned {
		if strings.TrimSpace(d.Bus) != path {
			continue
		}
		byAddr[d.Addr] = &i2cDevice{addr: d.Addr, name: d.Name, present: d.Present}
	}
	for _, d := range kernel {
		if d.Bus != n {
			continue
		}
		name := d.Driver
		if name == "" {
			name = d.Name
		}
		if e, ok := byAddr[d.Addr]; ok {
			e.name = name
			continue
		}
		byAddr[d.Addr] = &i2cDevice{addr: d.Addr, name: name, present: true}
	}
	out := make([]i2cDevice, 0, len(byAddr))
	for _, d := range byAddr {
		out = append(out, *d)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].addr < out[j].addr })
	return out
}

// firstWord is s cut to its first word: "SSD1306 OLED display" is "SSD1306".
func firstWord(s string) string {
	if f := strings.Fields(s); len(f) > 0 {
		return f[0]
	}
	return s
}
