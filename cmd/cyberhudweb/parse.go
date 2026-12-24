package main

import (
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/databeast/cyberhud/internal/consoleproto"
)

// This file turns the daemon's responses, parsed by consoleproto, into the web
// UI's read model. The web server and templates work only with the typed
// structs below.

// Region is the web UI's read model for one display region, assembled from
// "display status"/"display modes" responses.
type Region struct {
	Index      int
	Name       string    // region surface name, e.g. "main"
	ID         string    // addressing token, e.g. "main.0"
	Alias      string    // optional extra name, e.g. "top"
	Controller string
	Current    string    // current mode ID
	Modes      []ModeRef // available modes, in advertised order
	// Orientation is how the region's content is turned: normal, cw, flip or
	// ccw. The daemon omits it for normal.
	Orientation string
}

// CurrentMode returns the ModeRef for the region's active mode, or nil if the
// current mode is not in the advertised list.
func (r *Region) CurrentMode() *ModeRef {
	for i := range r.Modes {
		if strings.EqualFold(r.Modes[i].ID, r.Current) {
			return &r.Modes[i]
		}
	}
	return nil
}

// IsActive reports whether the given mode ID is the region's current mode.
func (r *Region) IsActive(modeID string) bool {
	return strings.EqualFold(r.Current, modeID)
}

// Categories returns the distinct mode categories present in this region, in
// first-appearance order, for building the carousel's category-jump controls.
func (r *Region) Categories() []string {
	var out []string
	seen := map[string]bool{}
	for _, m := range r.Modes {
		c := m.Category
		if c == "" {
			c = "General"
		}
		if !seen[c] {
			seen[c] = true
			out = append(out, c)
		}
	}
	return out
}

// EditField is one row in the config editor: an option's metadata joined with
// its current value, ready for the template to render a typed input.
type EditField struct {
	Option
	Value string // current value (falls back to Default when unknown)
}

// NumberInput reports whether the field can render as a browser number input.
// Numeric options may also accept keywords (decoration ints take "auto"); a
// number input cannot hold those and would submit an empty value, so such
// fields fall back to a text input.
func (f EditField) NumberInput() bool {
	if f.Type != "int" && f.Type != "float" {
		return false
	}
	if f.Value == "" {
		return true
	}
	_, err := strconv.ParseFloat(f.Value, 64)
	return err == nil
}

// ModeRef is one available mode for a region, with human-facing metadata when
// the daemon provides it (from "display modes").
type ModeRef struct {
	ID       string
	Title    string
	Category string   // UI grouping, e.g. "Attract", "System", "Data"
	Summary  string
	Options  []Option // configurable policy options, when the mode advertises any
	// Policy holds this mode's current option values, keyed by option key, as
	// display strings. For the active mode these come from the region's live
	// policy; for inactive modes, from the mode's global policy snapshot.
	Policy map[string]string
	// Actions are the actions the mode advertises for inputs to invoke, in
	// its priority order (from "input actions"). Empty when it has none.
	Actions []ModeAction
}

// ModeAction is one action a mode advertises: its ID, as bindings name it,
// and its label.
type ModeAction struct {
	ID    string
	Label string
}

// Cat returns the mode's category, defaulting to "General" when unset. Used as
// a stable grouping/anchor key in the carousel.
func (m *ModeRef) Cat() string {
	if m.Category == "" {
		return "General"
	}
	return m.Category
}

// EditFields returns this mode's editable options joined with their current
// values (falling back to each option's default when a value is unknown).
// Returns nil when the mode advertises no options.
func (m *ModeRef) EditFields() []EditField {
	if len(m.Options) == 0 {
		return nil
	}
	fields := make([]EditField, 0, len(m.Options))
	for _, opt := range m.Options {
		val, ok := m.Policy[opt.Key]
		if !ok {
			val = opt.Default
		}
		fields = append(fields, EditField{Option: opt, Value: val})
	}
	return fields
}

// FieldGroup is one tab of a mode's option editor: the mode's own options,
// or the options of one framework feature every mode carries.
type FieldGroup struct {
	// Name is the tab's label: "Options" for the mode's own, else the
	// feature's group as the daemon reports it.
	Name   string
	Fields []EditField
}

// ownOptionsTab labels the tab of a mode's own options.
const ownOptionsTab = "Options"

// FieldGroups is EditFields split into tabs, in the order the daemon lists
// the options: the mode's own come first, then each feature's. A mode with no
// own options has no "Options" tab. Nil when the mode advertises no options.
func (m *ModeRef) FieldGroups() []FieldGroup {
	var groups []FieldGroup
	index := map[string]int{}
	for _, f := range m.EditFields() {
		name := f.Group
		if name == "" {
			name = ownOptionsTab
		}
		i, ok := index[name]
		if !ok {
			i = len(groups)
			index[name] = i
			groups = append(groups, FieldGroup{Name: name})
		}
		groups[i].Fields = append(groups[i].Fields, f)
	}
	return groups
}

// Option describes one configurable policy option of a mode. Type is one of
// string/int/float/bool. Allowed, when non-empty, enumerates the valid values
// (an enum), which the editor renders as a select; otherwise the editor
// renders a typed input.
type Option struct {
	Key     string
	Type    string
	Default string
	Summary string
	Allowed []string
	// Group is the framework feature an option every mode carries belongs to
	// (e.g. "Border"), as the daemon reports it; empty for the mode's own.
	Group string
}

// RegionGeom is one region's placement rectangle in virtual-display coordinates,
// from "display geometry".
type RegionGeom struct {
	Index int
	Name  string
	X     int
	Y     int
	W     int
	H     int
}

// Geometry is the virtual display size plus each region's placement.
type Geometry struct {
	VirtualW int
	VirtualH int
	Regions  []RegionGeom
}

// regionsFrom builds the region list from a "display status" response. A
// region the daemon sends without a name is named after its surface, and one
// without an orientation is normal.
func regionsFrom(rows []consoleproto.RegionRow) []Region {
	var regions []Region
	for _, row := range rows {
		r := Region{
			Index:       row.ID.Index(),
			Name:        row.Name,
			ID:          string(row.ID),
			Alias:       row.Alias,
			Controller:  row.Controller,
			Current:     row.Mode,
			Orientation: row.Orientation,
		}
		if r.Orientation == "" {
			r.Orientation = "normal"
		}
		if r.Name == "" {
			r.Name = row.ID.Surface()
		}
		for _, m := range row.Modes {
			r.Modes = append(r.Modes, ModeRef{ID: m})
		}
		regions = append(regions, r)
	}
	return regions
}

// modesFrom maps each region ID in a "display modes" response to its modes,
// with their metadata and options, in advertised order.
func modesFrom(table []consoleproto.ModeRegion) map[string][]ModeRef {
	out := make(map[string][]ModeRef, len(table))
	for _, r := range table {
		var modes []ModeRef
		for _, m := range r.Modes {
			ref := ModeRef{ID: m.ID, Title: m.Title, Category: m.Category, Summary: m.Summary}
			for _, o := range m.Options {
				ref.Options = append(ref.Options, Option{Key: o.Key, Type: o.Type, Default: o.Default, Summary: o.Summary, Allowed: o.Allowed, Group: o.Group})
			}
			modes = append(modes, ref)
		}
		out[string(r.ID)] = modes
	}
	return out
}

// geometryFrom builds the geometry from a "display geometry" response. A
// region without a name is named after its surface.
func geometryFrom(g consoleproto.Geometry) Geometry {
	geo := Geometry{VirtualW: g.VirtualW, VirtualH: g.VirtualH}
	for _, r := range g.Regions {
		rg := RegionGeom{Index: r.Index, Name: r.Name, X: r.X, Y: r.Y, W: r.W, H: r.H}
		if rg.Name == "" {
			rg.Name = r.ID.Surface()
		}
		geo.Regions = append(geo.Regions, rg)
	}
	return geo
}

// Screen is one physical screen of the panel, the space a layout preset
// slices, from "display screens".
type Screen struct {
	Name string
	W    int
	H    int
	// Orientation is the screen's current orientation and Pending the one
	// waiting for a restart. Both are empty when the daemon does not report them.
	Orientation string
	Pending     string
}

// orientationLabels are the display labels of the orientation values the
// daemon advertises. A value without a label is shown as itself.
var orientationLabels = map[string]string{
	"normal": "0°",
	"cw":     "90° cw",
	"flip":   "180°",
	"ccw":    "90° ccw",
}

// OrientationOption is one entry of an orientation select.
type OrientationOption struct{ Value, Label string }

// orientationOptions pairs each advertised orientation value with its label.
func orientationOptions(values []string) []OrientationOption {
	out := make([]OrientationOption, 0, len(values))
	for _, v := range values {
		label, ok := orientationLabels[v]
		if !ok {
			label = v
		}
		out = append(out, OrientationOption{Value: v, Label: label})
	}
	return out
}

// Wanted is the orientation the screen will have after a restart.
func (s Screen) Wanted() string {
	if s.Pending != "" {
		return s.Pending
	}
	return s.Orientation
}

// screensFrom builds the screen list from a "display screens" response.
func screensFrom(rows []consoleproto.ScreenRow) []Screen {
	var out []Screen
	for _, s := range rows {
		out = append(out, Screen{Name: s.Name, W: s.W, H: s.H, Orientation: s.Orientation, Pending: s.Pending})
	}
	return out
}

// mergeModes enriches regions (from regionsFrom) with the richer mode metadata
// from modesFrom, matching by region ID. Modes present in status but missing
// from the modes map keep their bare ID.
func mergeModes(regions []Region, modesByID map[string][]ModeRef) []Region {
	for i := range regions {
		rich, ok := modesByID[regions[i].ID]
		if !ok || len(rich) == 0 {
			continue
		}
		regions[i].Modes = rich
	}
	return regions
}

// policyValues turns a "display policy" response into a flat map of option
// key to its current value as a display string. Values decode from JSON
// (strings, numbers, bools) and are normalized to the string forms the editor
// and the daemon's key=value apply path expect: bools as "true"/"false",
// integral numbers without a decimal point. Returns an empty map when the
// response holds no JSON object.
func policyValues(p consoleproto.ModePolicy) map[string]string {
	out := make(map[string]string)
	var parsed map[string]any
	if err := json.Unmarshal(p.JSON, &parsed); err != nil {
		return out
	}
	for k, v := range parsed {
		out[k] = jsonValueToString(v)
	}
	return out
}

// jsonValueToString renders a decoded JSON value as the string form used by the
// editor inputs and the daemon's key=value wire format.
func jsonValueToString(v any) string {
	switch n := v.(type) {
	case nil:
		return ""
	case string:
		return n
	case bool:
		if n {
			return "true"
		}
		return "false"
	case float64:
		// JSON numbers decode as float64. Render integral values without a
		// trailing ".0" so they match int option expectations.
		if n == math.Trunc(n) && !math.IsInf(n, 0) {
			return strconv.FormatInt(int64(n), 10)
		}
		return strconv.FormatFloat(n, 'g', -1, 64)
	case []any:
		// A list option (modes, regions) is written and read as comma-separated
		// values; Go's own formatting would give "[a b]", which the daemon
		// rejects when the editor submits it.
		parts := make([]string, len(n))
		for i, v := range n {
			parts[i] = jsonValueToString(v)
		}
		return strings.Join(parts, ",")
	default:
		return fmt.Sprintf("%v", n)
	}
}
