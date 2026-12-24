package consoleproto

// KeyboardDevice is one keyboard the daemon has open.
type KeyboardDevice struct {
	Path string `json:"path"`
	Name string `json:"name"`
	// Grabbed is whether the daemon holds the device exclusively.
	Grabbed bool `json:"grabbed"`
}

// KeyboardStatus is the "keyboard" response: whether the keyboards are
// grabbed, the key names of the chord that toggles the grab, and the open
// keyboards.
type KeyboardStatus struct {
	Grabbed bool             `json:"grabbed"`
	Chord   []string         `json:"chord"`
	Devices []KeyboardDevice `json:"devices"`
}
