package scene

// Machine is what the power-on self test reports: the firmware banner, the
// processor, the memory it counts and the devices it probes. It is
// fiction for now. Everything the scene prints about the machine comes from
// here, so real host facts can replace it without touching the drawing.
type Machine struct {
	// Banner is the firmware's name and version; Copyright its second line.
	Banner, Copyright string
	// CPU is the processor line, after its label.
	CPU string
	// RAMKB is the memory counted, in kilobytes.
	RAMKB int
	// Devices are probed in this order.
	Devices []Device
	// Boot is the device the loader reads from; Loader the program it starts.
	Boot, Loader string
}

// Device is one line of the roll call: what was probed, and what answered. An
// empty Result is an empty slot.
type Device struct {
	Label, Result string
}

// Fiction is the machine the scene shows.
var Fiction = Machine{
	Banner:    "CYBERHUD BIOS v4.20",
	Copyright: "(C) DATABEAST",
	CPU:       "DB-86 8-CORE 4200MHZ",
	RAMKB:     16777216,
	Devices: []Device{
		{"IDE PRIMARY MASTER", "ST3500 500GB"},
		{"IDE PRIMARY SLAVE", ""},
		{"SATA PORT 0", "SSD 1TB"},
		{"USB PORTS", "4 FOUND"},
		{"KEYBOARD", "DETECTED"},
		{"NETWORK", "LINK UP"},
	},
	Boot:   "HARD DISK",
	Loader: "CYBERHUD",
}
