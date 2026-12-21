package main

import (
	"strings"

	"github.com/databeast/cyberhud/internal/consoleproto"
)

// State is the combined read model the web UI renders: the list of regions with
// their current and available modes, plus the virtual-display geometry.
type State struct {
	Regions  []Region
	Geometry Geometry
	// Screens and Presets drive the layout controls. Both are empty when the
	// daemon does not report them, and the controls are then not shown.
	Screens []Screen
	Presets []string
	// Orientations are the values the daemon advertised for "display
	// orientation", in the order it listed them.
	Orientations []string
	// Input is the input bindings panel; nil when the panel has no inputs.
	Input *InputView
}

// RegionByID returns the region with the given addressing ID (e.g. "main.0"),
// or nil if not found.
func (s *State) RegionByID(id string) *Region {
	for i := range s.Regions {
		if s.Regions[i].ID == id {
			return &s.Regions[i]
		}
	}
	return nil
}

// Fetcher is the minimal daemon interface the HTTP handlers depend on. It is
// satisfied by *Client and by test fakes.
type Fetcher interface {
	// FetchState assembles the full read model from the daemon.
	FetchState() (*State, error)
	// Send issues a raw control command (e.g. "display set main.0 clock") and
	// returns the response; used by the fire-and-confirm control handlers.
	Send(cmd string) (consoleproto.Response, error)
}

// query sends a read command and returns its response, or false when the
// socket failed or the daemon answered ERR.
func query(f Fetcher, cmd string) (consoleproto.Response, bool) {
	resp, err := f.Send(cmd)
	return resp, err == nil && resp.OK
}

// FetchState implements Fetcher for the live daemon Client. It issues the read
// commands and assembles them into a single State. "display status" is the
// authoritative region list; "display modes" enriches mode metadata; "display
// geometry" provides placement; "display policy", "display screens", "display
// presets", the input commands and "input actions" fill in the rest. Every
// failure but one degrades gracefully (the page still renders a region list);
// a "display status" failure is fatal.
func (c *Client) FetchState() (*State, error) {
	status, err := c.Send("display status")
	if err != nil {
		return nil, err
	}
	if !status.OK {
		return nil, &daemonError{msg: status.Head}
	}
	regions := regionsFrom(consoleproto.ParseStatus(status))

	if resp, ok := query(c, "display modes"); ok {
		regions = mergeModes(regions, modesFrom(consoleproto.ParseModes(resp)))
	}

	var geo Geometry
	if resp, ok := query(c, "display geometry"); ok {
		geo = geometryFrom(consoleproto.ParseGeometry(resp))
	}

	// Fetch per-mode policy values so each carousel card can render its own
	// config editor prefilled with current values. The active mode's values come
	// from the region's live policy ("display policy <region>"); every other mode
	// with options is queried by its global policy snapshot ("display policy
	// <mode-id>"). Modes with no options are skipped. Failures degrade gracefully
	// (the editor falls back to option defaults). Snapshots are cached per mode ID
	// so a mode appearing in several regions is only fetched once.
	modePolicyCache := map[string]map[string]string{}
	for i := range regions {
		for j := range regions[i].Modes {
			m := &regions[i].Modes[j]
			if len(m.Options) == 0 {
				continue
			}
			if regions[i].IsActive(m.ID) {
				if resp, ok := query(c, "display policy "+regions[i].ID); ok {
					m.Policy = policyValues(consoleproto.ParsePolicy(resp))
				}
				continue
			}
			if cached, ok := modePolicyCache[m.ID]; ok {
				m.Policy = cached
				continue
			}
			if resp, ok := query(c, "display policy "+m.ID); ok {
				m.Policy = policyValues(consoleproto.ParsePolicy(resp))
				modePolicyCache[m.ID] = m.Policy
			}
		}
	}

	st := &State{Regions: regions, Geometry: geo}
	if resp, ok := query(c, "display screens"); ok {
		st.Screens = screensFrom(consoleproto.ParseScreens(resp))
		st.Orientations = consoleproto.ParseOrientations(resp)
	}
	if resp, ok := query(c, "display presets"); ok {
		st.Presets = consoleproto.ParsePresets(resp)
	}
	st.Input = fetchInput(c)
	if resp, ok := query(c, "input actions"); ok {
		attachActions(regions, resp)
	}
	return st, nil
}

// attachActions gives each mode of each region the actions the daemon lists
// for it. A response that does not parse leaves the modes without any.
func attachActions(regions []Region, resp consoleproto.Response) {
	var acts consoleproto.InputActions
	if consoleproto.ParseJSON(resp, &acts) != nil {
		return
	}
	byMode := make(map[string][]ModeAction, len(acts.Modes))
	for _, m := range acts.Modes {
		for _, a := range m.Actions {
			// A mode's target is "<mode>:<action>"; the ID is what follows.
			id := strings.TrimPrefix(a.Target, m.Mode+":")
			byMode[m.Mode] = append(byMode[m.Mode], ModeAction{ID: id, Label: a.Label})
		}
	}
	for i := range regions {
		for j := range regions[i].Modes {
			m := &regions[i].Modes[j]
			m.Actions = byMode[strings.ToLower(m.ID)]
		}
	}
}

// daemonError wraps an ERR response from the daemon.
type daemonError struct{ msg string }

func (e *daemonError) Error() string { return "daemon: " + e.msg }
