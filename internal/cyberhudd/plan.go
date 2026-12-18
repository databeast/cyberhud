package cyberhudd

import (
	"fmt"
	"strings"

	"github.com/databeast/cyberhud/display/catalog"
	"github.com/databeast/cyberhud/display/region"
	"github.com/databeast/cyberhud/hardware/panels"
)

// allModes returns every registered display mode ID.
func allModes() []string {
	return catalog.IDs()
}

// filterExcluded returns modes without the excluded ones, normalized to
// lowercase.
func filterExcluded(modes []string, excluded []string) []string {
	if len(modes) == 0 {
		return nil
	}
	ex := make(map[string]struct{}, len(excluded))
	for _, mode := range excluded {
		mode = strings.ToLower(strings.TrimSpace(mode))
		if mode == "" {
			continue
		}
		ex[mode] = struct{}{}
	}
	if len(ex) == 0 {
		return append([]string(nil), modes...)
	}
	out := make([]string, 0, len(modes))
	for _, mode := range modes {
		mode = strings.ToLower(strings.TrimSpace(mode))
		if mode == "" {
			continue
		}
		if _, blocked := ex[mode]; blocked {
			continue
		}
		out = append(out, mode)
	}
	return out
}

// panelLayouts returns the configured layouts plus, for every screen the
// config does not lay out, the panel's preset layout (Definition.Layout). With
// no preset, or an unknown one, it returns the configured layouts unchanged.
func panelLayouts(def panels.Definition, configured map[string][]region.SliceConfig, screens []region.ScreenInfo) (map[string][]region.SliceConfig, error) {
	if def.LayoutName == "" {
		return configured, nil
	}
	preset, err := region.ParsePreset(def.LayoutName)
	if err != nil {
		return configured, err
	}
	out := make(map[string][]region.SliceConfig, len(configured)+len(screens))
	laidOut := map[string]bool{}
	for name, slices := range configured {
		out[name] = slices
		laidOut[strings.ToLower(name)] = true
	}
	for _, scr := range screens {
		if laidOut[strings.ToLower(scr.Name)] {
			continue
		}
		slices, err := region.SlicesFromPreset(preset, scr.Size)
		if err != nil {
			return configured, fmt.Errorf("screen %q: %w", scr.Name, err)
		}
		entries := make([]region.SliceConfig, len(slices))
		for i, s := range slices {
			entries[i] = region.SliceConfig{X: s.Bounds.Min.X, Y: s.Bounds.Min.Y, W: s.Bounds.Dx(), H: s.Bounds.Dy()}
		}
		out[scr.Name] = entries
	}
	return out, nil
}

// ScreenPlan is the startup mode plan for one screen: the modes its regions
// may show and the mode they start in.
type ScreenPlan struct {
	Index      int
	Name       string
	Controller string
	Modes      []string
	Default    string
}

// PlanRegions computes, once, the startup mode plan for every screen of a
// panel: the modes the panel does not exclude, the default the standard
// policy picks for them, and the boot policy's override (nil for none),
// which is put first and made the default (Req 27.1 to 27.3). It is exported
// for the panel baseline.
func PlanRegions(def panels.Definition, input bool, boot catalog.BootPolicy) []ScreenPlan {
	type screen struct {
		index      int
		name       string
		controller string
		excluded   []string
	}
	// A single-screen panel's plan is named for the panel.
	var screens []screen
	for i, s := range def.Screens {
		name := s.Name
		if !def.Multi() {
			name = def.Name
		}
		screens = append(screens, screen{i, name, string(s.Controller), s.Policy.Excluded})
	}

	modes := allModes()
	var policy catalog.StandardPolicy
	out := make([]ScreenPlan, 0, len(screens))
	for _, s := range screens {
		allowed := filterExcluded(modes, s.excluded)
		p := ScreenPlan{Index: s.index, Name: s.name, Controller: s.controller, Modes: allowed, Default: policy.ResolveDefault(allowed, input)}
		if boot != nil {
			if mode := strings.ToLower(strings.TrimSpace(boot.BootMode(s.index))); mode != "" {
				p.Modes = prependMode(mode, allowed)
				p.Default = mode
			}
		}
		out = append(out, p)
	}
	return out
}

// prependMode returns modes with mode first and not repeated.
func prependMode(mode string, modes []string) []string {
	out := make([]string, 0, len(modes)+1)
	out = append(out, mode)
	for _, m := range modes {
		if m != mode {
			out = append(out, m)
		}
	}
	return out
}

// activationModes turns a plan into the mode fields of a
// PanelActivationConfig: the primary screen's modes and default, and every
// screen's own list and default.
func activationModes(plan []ScreenPlan, cfg *region.PanelActivationConfig) {
	cfg.RegionModes = make(map[string][]string, len(plan))
	cfg.ScreenModes = make(map[string]string, len(plan))
	for _, p := range plan {
		cfg.RegionModes[p.Name] = append([]string(nil), p.Modes...)
		cfg.ScreenModes[p.Name] = p.Default
		if p.Index == 0 {
			cfg.AvailModes = p.Modes
			cfg.DefaultMode = p.Default
		}
	}
	if cfg.DefaultMode == "" && len(cfg.AvailModes) > 0 {
		cfg.DefaultMode = cfg.AvailModes[0]
	}
}
