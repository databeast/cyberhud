package panels

import (
	"strings"

	"github.com/databeast/cyberhud/hardware/driver"
)

// applyOrientations applies the requested orientation to every screen of a
// panel definition. all is the orientation for every screen ("" means none);
// perScreen maps lowercased screen names to an orientation that replaces all
// for that screen. A single-screen panel's screen is named "main", and its
// panel name is accepted too.
//
// Each screen gets exactly one orientation, applied once from the panel's
// declared state, so a per-screen override never compounds with all.
func applyOrientations(def *Definition, all driver.Orientation, perScreen map[string]driver.Orientation) {
	if len(def.Virtual) == 0 {
		o := all
		if v, ok := perScreen["main"]; ok {
			o = v
		} else if v, ok := perScreen[def.Name]; ok {
			o = v
		}
		if o != "" {
			applyPanelOrientation(def, o)
		}
		return
	}
	for i := range def.Virtual {
		o := all
		if v, ok := perScreen[strings.ToLower(strings.TrimSpace(def.Virtual[i].Name))]; ok {
			o = v
		}
		if o != "" {
			applyVirtualOrientation(&def.Virtual[i], o)
		}
	}
}

// applyPanelOrientation orients a single-screen panel. A panel that declares
// hardware values for the orientation in its Orientations map uses them;
// otherwise the orientation is done in software by the flush path.
func applyPanelOrientation(def *Definition, orient driver.Orientation) {
	def.Orientation = orient
	cfg, ok := def.Orientations[orient]
	if !ok {
		def.Rotation = orient.Degrees()
		return
	}
	def.Config.MADCTL = cfg.MADCTL
	def.Config.XOffset = cfg.XOffset
	def.Config.YOffset = cfg.YOffset
	if cfg.Width > 0 {
		def.Config.Width = cfg.Width
	}
	if cfg.Height > 0 {
		def.Config.Height = cfg.Height
	}
	if cfg.Rotate180 {
		def.Config.Rotate180 = true
	}
	def.Rotation = cfg.Rotation
}

// applyVirtualOrientation orients one screen of a multi-screen panel, using
// its declared hardware values when it has them and software rotation added
// to the screen's own mounting rotation when it does not.
func applyVirtualOrientation(scr *Screen, orient driver.Orientation) {
	scr.Orientation = orient
	cfg, ok := scr.Orientations[orient]
	if !ok {
		scr.Rotation = (scr.Rotation + orient.Degrees()) % 360
		return
	}
	scr.Config.MADCTL = cfg.MADCTL
	scr.Config.XOffset = cfg.XOffset
	scr.Config.YOffset = cfg.YOffset
	if cfg.Rotation != 0 {
		scr.Rotation = cfg.Rotation
	}
	if cfg.MirrorX {
		scr.MirrorX = true
	}
	if cfg.Rotate180 {
		scr.Config.Rotate180 = true
	}
}
