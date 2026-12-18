package displaymodes

import "github.com/databeast/cyberhud/display/modeapi"

// The modes the runtime names directly (Req 37.1). Every other mode is only
// known through the registry.
const (
	// Systemd is the boot and shutdown screen.
	Systemd modeapi.ModeID = "systemd"
	// Dashboard is the default screen, and the one boot hands over to.
	Dashboard modeapi.ModeID = "dashboard"
	// Menu is the default screen when the panel has input.
	Menu modeapi.ModeID = "menu"
)
