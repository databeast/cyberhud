// Package all registers every built-in display mode. Importing it (blank) runs
// each mode package's init, which publishes the mode to the catalog and the
// mode registry. The daemon and build tools that need the full mode set import
// this package instead of listing the modes themselves.
//
// It also registers the mode-universal decorations (border frame, wallpaper,
// selection highlight)
// with the command and policy plumbing, so every mode accepts their keys.
// That is done here, at the composition root, rather than as an import side
// effect of the render-plane packages.
package all

import (
	"github.com/databeast/cyberhud/display/border"
	"github.com/databeast/cyberhud/display/highlight"
	"github.com/databeast/cyberhud/display/modeapi"
	"github.com/databeast/cyberhud/display/wallpaper"

	_ "github.com/databeast/cyberhud/displaymodes/attract_airlock"
	_ "github.com/databeast/cyberhud/displaymodes/attract_biohazard"
	_ "github.com/databeast/cyberhud/displaymodes/attract_biometric"
	_ "github.com/databeast/cyberhud/displaymodes/attract_bokeh"
	_ "github.com/databeast/cyberhud/displaymodes/attract_circuit"
	_ "github.com/databeast/cyberhud/displaymodes/attract_cube"
	_ "github.com/databeast/cyberhud/displaymodes/attract_defrag"
	_ "github.com/databeast/cyberhud/displaymodes/attract_dialup"
	_ "github.com/databeast/cyberhud/displaymodes/attract_dronehud"
	_ "github.com/databeast/cyberhud/displaymodes/attract_fireplace"
	_ "github.com/databeast/cyberhud/displaymodes/attract_flythrough"
	_ "github.com/databeast/cyberhud/displaymodes/attract_frontpanel"
	_ "github.com/databeast/cyberhud/displaymodes/attract_geometric"
	_ "github.com/databeast/cyberhud/displaymodes/attract_hexcrack"
	_ "github.com/databeast/cyberhud/displaymodes/attract_icebreaker"
	_ "github.com/databeast/cyberhud/displaymodes/attract_imin"
	_ "github.com/databeast/cyberhud/displaymodes/attract_lake"
	_ "github.com/databeast/cyberhud/displaymodes/attract_matrix"
	_ "github.com/databeast/cyberhud/displaymodes/attract_neonstreet"
	_ "github.com/databeast/cyberhud/displaymodes/attract_netmap"
	_ "github.com/databeast/cyberhud/displaymodes/attract_orbital"
	_ "github.com/databeast/cyberhud/displaymodes/attract_particles"
	_ "github.com/databeast/cyberhud/displaymodes/attract_plasma"
	_ "github.com/databeast/cyberhud/displaymodes/attract_post"
	_ "github.com/databeast/cyberhud/displaymodes/attract_popsquares"
	_ "github.com/databeast/cyberhud/displaymodes/attract_popups"
	_ "github.com/databeast/cyberhud/displaymodes/attract_punchtape"
	_ "github.com/databeast/cyberhud/displaymodes/attract_reels"
	_ "github.com/databeast/cyberhud/displaymodes/attract_seismograph"
	_ "github.com/databeast/cyberhud/displaymodes/attract_selfdestruct"
	_ "github.com/databeast/cyberhud/displaymodes/attract_shapes"
	_ "github.com/databeast/cyberhud/displaymodes/attract_skyline"
	_ "github.com/databeast/cyberhud/displaymodes/attract_slogans"
	_ "github.com/databeast/cyberhud/displaymodes/attract_sonar"
	_ "github.com/databeast/cyberhud/displaymodes/attract_starfield"
	_ "github.com/databeast/cyberhud/displaymodes/attract_terminal"
	_ "github.com/databeast/cyberhud/displaymodes/attract_waveform"
	_ "github.com/databeast/cyberhud/displaymodes/bluetooth"
	_ "github.com/databeast/cyberhud/displaymodes/clock"
	_ "github.com/databeast/cyberhud/displaymodes/cpu"
	_ "github.com/databeast/cyberhud/displaymodes/cycle"
	_ "github.com/databeast/cyberhud/displaymodes/dashboard"
	_ "github.com/databeast/cyberhud/displaymodes/gauges"
	_ "github.com/databeast/cyberhud/displaymodes/gpio"
	_ "github.com/databeast/cyberhud/displaymodes/gpio_control"
	_ "github.com/databeast/cyberhud/displaymodes/image"
	_ "github.com/databeast/cyberhud/displaymodes/launch"
	_ "github.com/databeast/cyberhud/displaymodes/load"
	_ "github.com/databeast/cyberhud/displaymodes/menu"
	_ "github.com/databeast/cyberhud/displaymodes/mqtt"
	_ "github.com/databeast/cyberhud/displaymodes/pager"
	_ "github.com/databeast/cyberhud/displaymodes/power"
	_ "github.com/databeast/cyberhud/displaymodes/qrcode"
	_ "github.com/databeast/cyberhud/displaymodes/schedule"
	_ "github.com/databeast/cyberhud/displaymodes/serial"
	_ "github.com/databeast/cyberhud/displaymodes/servicemon"
	_ "github.com/databeast/cyberhud/displaymodes/stemma"
	_ "github.com/databeast/cyberhud/displaymodes/storage"
	_ "github.com/databeast/cyberhud/displaymodes/system"
	_ "github.com/databeast/cyberhud/displaymodes/systemd"
	_ "github.com/databeast/cyberhud/displaymodes/testfonts"
	_ "github.com/databeast/cyberhud/displaymodes/testicons"
	_ "github.com/databeast/cyberhud/displaymodes/testpattern"
	_ "github.com/databeast/cyberhud/displaymodes/testwidgets"
	_ "github.com/databeast/cyberhud/displaymodes/thermal"
	_ "github.com/databeast/cyberhud/displaymodes/ticker"
	_ "github.com/databeast/cyberhud/displaymodes/usb"
	_ "github.com/databeast/cyberhud/displaymodes/users"
	_ "github.com/databeast/cyberhud/displaymodes/vumeter"
	_ "github.com/databeast/cyberhud/displaymodes/wifi"
	_ "github.com/databeast/cyberhud/displaymodes/zmq"
)

func init() {
	// Wallpaper first: its keys come before the border's in every mode's
	// options and query output, as they always have. The highlight's follow.
	wallpaper.Register()
	border.Register()
	highlight.Register()
	// Decorations that animate over any mode keep it rendering fast enough
	// to show them.
	modeapi.RegisterTickFloor(border.TickFloor)
	modeapi.RegisterTickFloor(highlight.TickFloor)
}
