package source

// Items returns the menu's entries: the names of the modes it lists. They are
// fixed, and menu.Destinations holds the mode each one opens.
func Items() []string {
	return []string{
		"STEMMA QT / QWIIC",
		"GPIO Pins",
		"GPIO Control",
		"USB Bench",
		"Serial Monitor",
		"System",
	}
}
