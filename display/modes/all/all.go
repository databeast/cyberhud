// Package all registers every built-in display mode. Importing it (blank) runs
// each mode package's init, which publishes the mode to the catalog and the
// mode registry. The daemon and build tools that need the full mode set import
// this package instead of listing the modes themselves.
//
// It also registers the mode-universal decorations (border frame, wallpaper)
// with the command and policy plumbing, so every mode accepts their keys.
// That is done here, at the composition root, rather than as an import side
// effect of the render-plane packages.
package all

import (
	"github.com/databeast/cyberhud/display/border"
	"github.com/databeast/cyberhud/display/wallpaper"

	_ "github.com/databeast/cyberhud/display/modes/attract_biohazard"
	_ "github.com/databeast/cyberhud/display/modes/attract_biometric"
	_ "github.com/databeast/cyberhud/display/modes/attract_bokeh"
	_ "github.com/databeast/cyberhud/display/modes/attract_cube"
	_ "github.com/databeast/cyberhud/display/modes/attract_dronehud"
	_ "github.com/databeast/cyberhud/display/modes/attract_flythrough"
	_ "github.com/databeast/cyberhud/display/modes/attract_frontpanel"
	_ "github.com/databeast/cyberhud/display/modes/attract_geometric"
	_ "github.com/databeast/cyberhud/display/modes/attract_hexcrack"
	_ "github.com/databeast/cyberhud/display/modes/attract_icebreaker"
	_ "github.com/databeast/cyberhud/display/modes/attract_imin"
	_ "github.com/databeast/cyberhud/display/modes/attract_matrix"
	_ "github.com/databeast/cyberhud/display/modes/attract_neonstreet"
	_ "github.com/databeast/cyberhud/display/modes/attract_netmap"
	_ "github.com/databeast/cyberhud/display/modes/attract_particles"
	_ "github.com/databeast/cyberhud/display/modes/attract_plasma"
	_ "github.com/databeast/cyberhud/display/modes/attract_popsquares"
	_ "github.com/databeast/cyberhud/display/modes/attract_popups"
	_ "github.com/databeast/cyberhud/display/modes/attract_punchtape"
	_ "github.com/databeast/cyberhud/display/modes/attract_reels"
	_ "github.com/databeast/cyberhud/display/modes/attract_shapes"
	_ "github.com/databeast/cyberhud/display/modes/attract_skyline"
	_ "github.com/databeast/cyberhud/display/modes/attract_slogans"
	_ "github.com/databeast/cyberhud/display/modes/attract_starfield"
	_ "github.com/databeast/cyberhud/display/modes/attract_terminal"
	_ "github.com/databeast/cyberhud/display/modes/attract_waveform"
	_ "github.com/databeast/cyberhud/display/modes/clock"
	_ "github.com/databeast/cyberhud/display/modes/cpu"
	_ "github.com/databeast/cyberhud/display/modes/cycle"
	_ "github.com/databeast/cyberhud/display/modes/dashboard"
	_ "github.com/databeast/cyberhud/display/modes/gauges"
	_ "github.com/databeast/cyberhud/display/modes/gpio"
	_ "github.com/databeast/cyberhud/display/modes/gpio_control"
	_ "github.com/databeast/cyberhud/display/modes/image"
	_ "github.com/databeast/cyberhud/display/modes/launch"
	_ "github.com/databeast/cyberhud/display/modes/load"
	_ "github.com/databeast/cyberhud/display/modes/menu"
	_ "github.com/databeast/cyberhud/display/modes/pager"
	_ "github.com/databeast/cyberhud/display/modes/qrcode"
	_ "github.com/databeast/cyberhud/display/modes/schedule"
	_ "github.com/databeast/cyberhud/display/modes/serial"
	_ "github.com/databeast/cyberhud/display/modes/stemma"
	_ "github.com/databeast/cyberhud/display/modes/storage"
	_ "github.com/databeast/cyberhud/display/modes/system"
	_ "github.com/databeast/cyberhud/display/modes/systemd"
	_ "github.com/databeast/cyberhud/display/modes/testfonts"
	_ "github.com/databeast/cyberhud/display/modes/testicons"
	_ "github.com/databeast/cyberhud/display/modes/testpattern"
	_ "github.com/databeast/cyberhud/display/modes/testwidgets"
	_ "github.com/databeast/cyberhud/display/modes/thermal"
	_ "github.com/databeast/cyberhud/display/modes/ticker"
	_ "github.com/databeast/cyberhud/display/modes/usb"
	_ "github.com/databeast/cyberhud/display/modes/wifi"
	_ "github.com/databeast/cyberhud/display/modes/zmq"
)

func init() {
	// Wallpaper first: its keys come before the border's in every mode's
	// options and query output, as they always have.
	wallpaper.Register()
	border.Register()
}
