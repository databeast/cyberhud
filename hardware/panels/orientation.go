package panels

import (
	"strings"

	"github.com/databeast/cyberhud/hardware/driver"
)

// ValidOrientations returns the orientation values a screen accepts. It is
// driver.ValidOrientations, for callers that may import only this package.
func ValidOrientations() []string { return driver.ValidOrientations() }

// applyOrientations applies the requested orientation to every screen of a
// panel definition. all is the orientation for every screen ("" means none);
// perScreen maps lowercased screen names to an orientation that replaces all
// for that screen. A single-screen panel's screen is named "main", and its
// panel name is accepted too.
//
// Each screen gets exactly one orientation, applied once from the panel's
// declared state, so a per-screen override never compounds with all.
func applyOrientations(def *Definition, all driver.Orientation, perScreen map[string]driver.Orientation) {
	if !def.Multi() {
		if len(def.Screens) == 0 {
			return
		}
		o := all
		if v, ok := perScreen["main"]; ok {
			o = v
		} else if v, ok := perScreen[def.Name]; ok {
			o = v
		}
		if o != "" {
			applySingleOrientation(&def.Screens[0], o)
		}
		return
	}
	for i := range def.Screens {
		o := all
		if v, ok := perScreen[strings.ToLower(strings.TrimSpace(def.Screens[i].Name))]; ok {
			o = v
		}
		if o != "" {
			applyMultiOrientation(&def.Screens[i], o)
		}
	}
}

// applySingleOrientation orients a single-screen panel. A panel that declares
// hardware values for the orientation in its Orientations map uses them;
// otherwise the orientation is done in software by the flush path.
func applySingleOrientation(scr *Screen, orient driver.Orientation) {
	scr.Orientation = orient
	cfg, ok := scr.Orientations[orient]
	if !ok {
		scr.Rotation = Rotation(orient.Degrees())
		return
	}
	scr.Driver.MADCTL = cfg.MADCTL
	scr.Driver.XOffset = cfg.XOffset
	scr.Driver.YOffset = cfg.YOffset
	if cfg.Width > 0 {
		scr.Driver.Width = cfg.Width
	}
	if cfg.Height > 0 {
		scr.Driver.Height = cfg.Height
	}
	if cfg.Rotate180 {
		scr.Driver.Rotate180 = true
	}
	scr.Rotation = Rotation(cfg.Rotation)
}

// applyMultiOrientation orients one screen of a multi-screen panel, using
// its declared hardware values when it has them and software rotation added
// to the screen's own mounting rotation when it does not.
func applyMultiOrientation(scr *Screen, orient driver.Orientation) {
	scr.Orientation = orient
	cfg, ok := scr.Orientations[orient]
	if !ok {
		scr.Rotation = (scr.Rotation + Rotation(orient.Degrees())) % 360
		return
	}
	scr.Driver.MADCTL = cfg.MADCTL
	scr.Driver.XOffset = cfg.XOffset
	scr.Driver.YOffset = cfg.YOffset
	if cfg.Rotation != 0 {
		scr.Rotation = Rotation(cfg.Rotation)
	}
	if cfg.MirrorX {
		scr.MirrorX = true
	}
	if cfg.Rotate180 {
		scr.Driver.Rotate180 = true
	}
}
