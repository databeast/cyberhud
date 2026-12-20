package consoleproto

import (
	"encoding/json"
	"fmt"
	"strings"
)

// noneHead is the head of an OK response with an empty list.
const noneHead = "(none)"

// AliasField renders a region's alias as a key=value field with a leading
// space, or nothing when it has none.
func AliasField(alias string) string {
	if alias == "" {
		return ""
	}
	return " alias=" + alias
}

// ---------------------------------------------------------------------------
// display status / display list

// RegionRow is one region in a "display status" response.
type RegionRow struct {
	ID         RegionID
	Name       string // omitted when empty
	Controller string // omitted when empty
	Alias      string // omitted when empty
	// Orientation is how the region's content is turned. Empty means normal,
	// which is not sent.
	Orientation string
	Mode        string
	Modes       []string
}

// FormatStatus formats a "display status" response.
func FormatStatus(rows []RegionRow) string {
	if len(rows) == 0 {
		return okWord + " " + noneHead
	}
	var sb strings.Builder
	sb.WriteString(okWord)
	for _, r := range rows {
		fmt.Fprintf(&sb, "\n  region=%s", r.ID)
		if r.Name != "" {
			fmt.Fprintf(&sb, " name=%s", Quote(r.Name))
		}
		if r.Controller != "" {
			fmt.Fprintf(&sb, " controller=%s", r.Controller)
		}
		sb.WriteString(AliasField(r.Alias))
		if r.Orientation != "" {
			fmt.Fprintf(&sb, " orientation=%s", r.Orientation)
		}
		fmt.Fprintf(&sb, " mode=%s modes=%s", r.Mode, strings.Join(r.Modes, ","))
	}
	return sb.String()
}

// ParseStatus parses a "display status" response.
func ParseStatus(resp Response) []RegionRow {
	var rows []RegionRow
	for _, line := range bodyLines(resp, "region=") {
		f := Fields(line)
		rows = append(rows, RegionRow{
			ID:          RegionID(f["region"]),
			Name:        f["name"],
			Controller:  f["controller"],
			Alias:       f["alias"],
			Orientation: f["orientation"],
			Mode:        f["mode"],
			Modes:       List(f["modes"]),
		})
	}
	return rows
}

// ---------------------------------------------------------------------------
// display geometry

// Geometry is a "display geometry" response: the virtual display size and
// each region's rectangle in it.
type Geometry struct {
	VirtualW, VirtualH int
	Regions            []GeometryRow
}

// GeometryRow is one region's placement in virtual-display pixels.
type GeometryRow struct {
	ID         RegionID
	Index      int
	Name       string // always sent, quoted
	X, Y, W, H int
	Alias      string // omitted when empty
}

// FormatGeometry formats a "display geometry" response.
func FormatGeometry(g Geometry) string {
	var sb strings.Builder
	sb.WriteString(okWord)
	fmt.Fprintf(&sb, "\n  virtual w=%d h=%d", g.VirtualW, g.VirtualH)
	for _, r := range g.Regions {
		fmt.Fprintf(&sb, "\n  region=%s index=%d name=%s x=%d y=%d w=%d h=%d%s",
			r.ID, r.Index, Quote(r.Name), r.X, r.Y, r.W, r.H, AliasField(r.Alias))
	}
	return sb.String()
}

// ParseGeometry parses a "display geometry" response.
func ParseGeometry(resp Response) Geometry {
	var g Geometry
	for _, raw := range resp.Body {
		line := strings.TrimSpace(raw)
		switch {
		case strings.HasPrefix(line, "virtual "):
			f := Fields(line)
			g.VirtualW, g.VirtualH = atoi(f["w"]), atoi(f["h"])
		case strings.HasPrefix(line, "region="):
			f := Fields(line)
			g.Regions = append(g.Regions, GeometryRow{
				ID:    RegionID(f["region"]),
				Index: atoi(f["index"]),
				Name:  f["name"],
				X:     atoi(f["x"]),
				Y:     atoi(f["y"]),
				W:     atoi(f["w"]),
				H:     atoi(f["h"]),
				Alias: f["alias"],
			})
		}
	}
	return g
}

// ---------------------------------------------------------------------------
// display screens

// ScreenRow is one physical screen in a "display screens" response.
type ScreenRow struct {
	Name string
	W, H int
	// Orientation is the screen's current orientation, empty when the daemon
	// has none to report. Pending is the one waiting for a restart; it is sent
	// only with Orientation.
	Orientation string
	Pending     string
}

// FormatScreens formats a "display screens" response. orientations are the
// values "display orientation" accepts; they are sent first, when there are any.
func FormatScreens(rows []ScreenRow, orientations []string) string {
	if len(rows) == 0 && len(orientations) == 0 {
		return okWord + " " + noneHead
	}
	var sb strings.Builder
	sb.WriteString(okWord)
	if len(orientations) > 0 {
		fmt.Fprintf(&sb, "\n  orientations=%s", strings.Join(orientations, ","))
	}
	for _, s := range rows {
		fmt.Fprintf(&sb, "\n  screen=%s w=%d h=%d", s.Name, s.W, s.H)
		if s.Orientation != "" {
			fmt.Fprintf(&sb, " orientation=%s", s.Orientation)
			if s.Pending != "" {
				fmt.Fprintf(&sb, " pending=%s", s.Pending)
			}
		}
	}
	return sb.String()
}

// ParseOrientations returns the orientation values a "display screens"
// response advertises, or nil when it names none.
func ParseOrientations(resp Response) []string {
	for _, line := range bodyLines(resp, "orientations=") {
		return List(Fields(line)["orientations"])
	}
	return nil
}

// ParseScreens parses a "display screens" response.
func ParseScreens(resp Response) []ScreenRow {
	var rows []ScreenRow
	for _, line := range bodyLines(resp, "screen=") {
		f := Fields(line)
		rows = append(rows, ScreenRow{
			Name:        f["screen"],
			W:           atoi(f["w"]),
			H:           atoi(f["h"]),
			Orientation: f["orientation"],
			Pending:     f["pending"],
		})
	}
	return rows
}

// ---------------------------------------------------------------------------
// display presets

// FormatPresets formats a "display presets" response.
func FormatPresets(names []string) string {
	var sb strings.Builder
	sb.WriteString(okWord)
	for _, name := range names {
		fmt.Fprintf(&sb, "\n  preset=%s", name)
	}
	return sb.String()
}

// ParsePresets parses a "display presets" response.
func ParsePresets(resp Response) []string {
	var out []string
	for _, line := range bodyLines(resp, "preset=") {
		if p := Fields(line)["preset"]; p != "" {
			out = append(out, p)
		}
	}
	return out
}

// ---------------------------------------------------------------------------
// display modes

// ModeRegion is one region in a "display modes" response, with the modes it
// may show.
type ModeRegion struct {
	ID         RegionID
	Name       string // omitted when empty
	Controller string // omitted when empty
	Current    string
	Modes      []ModeRow
}

// ModeRow is one mode a region may show.
type ModeRow struct {
	ID       string
	Title    string
	Scope    string // omitted when empty
	Category string // omitted when empty
	Summary  string
	Options  []OptionRow
}

// OptionRow is one configurable policy option of a mode.
type OptionRow struct {
	Key     string
	Type    string
	Default string
	Summary string
	Allowed []string // sent only when non-empty
	// Group names the framework feature an option every mode carries belongs
	// to (e.g. "Border"); sent only when non-empty, and empty for the mode's
	// own options.
	Group string
}

// modeIndent and helpOptionIndent are the indents of mode and option lines.
const (
	modeIndent       = "    "
	modeOptionIndent = "      "
	helpOptionIndent = "    "
)

// FormatModes formats a "display modes" response.
func FormatModes(regions []ModeRegion) string {
	if len(regions) == 0 {
		return okWord + " " + noneHead
	}
	var sb strings.Builder
	sb.WriteString(okWord)
	for _, r := range regions {
		fmt.Fprintf(&sb, "\n  region=%s", r.ID)
		if r.Name != "" {
			fmt.Fprintf(&sb, " name=%s", Quote(r.Name))
		}
		if r.Controller != "" {
			fmt.Fprintf(&sb, " controller=%s", r.Controller)
		}
		fmt.Fprintf(&sb, " current=%s", r.Current)
		for _, m := range r.Modes {
			fmt.Fprintf(&sb, "\n%smode=%s title=%s", modeIndent, m.ID, Quote(m.Title))
			if m.Scope != "" {
				fmt.Fprintf(&sb, " scope=%s", m.Scope)
			}
			if m.Category != "" {
				fmt.Fprintf(&sb, " category=%s", Quote(m.Category))
			}
			fmt.Fprintf(&sb, " summary=%s", Quote(m.Summary))
			writeOptions(&sb, modeOptionIndent, m.Options)
		}
	}
	return sb.String()
}

// ParseModes parses a "display modes" response. Mode lines belong to the
// region line above them, option lines to the mode line above them.
func ParseModes(resp Response) []ModeRegion {
	var out []ModeRegion
	for _, raw := range resp.Body {
		line := strings.TrimSpace(raw)
		switch {
		case strings.HasPrefix(line, "region="):
			f := Fields(line)
			out = append(out, ModeRegion{
				ID:         RegionID(f["region"]),
				Name:       f["name"],
				Controller: f["controller"],
				Current:    f["current"],
			})
		case strings.HasPrefix(line, "mode="):
			if len(out) == 0 {
				continue
			}
			f := Fields(line)
			r := &out[len(out)-1]
			r.Modes = append(r.Modes, ModeRow{
				ID:       f["mode"],
				Title:    f["title"],
				Scope:    f["scope"],
				Category: f["category"],
				Summary:  f["summary"],
			})
		case strings.HasPrefix(line, "option="):
			if len(out) == 0 || len(out[len(out)-1].Modes) == 0 {
				continue
			}
			modes := out[len(out)-1].Modes
			m := &modes[len(modes)-1]
			m.Options = append(m.Options, parseOption(line))
		}
	}
	return out
}

func writeOptions(sb *strings.Builder, indent string, opts []OptionRow) {
	for _, o := range opts {
		fmt.Fprintf(sb, "\n%soption=%s type=%s default=%s summary=%s",
			indent, o.Key, o.Type, Quote(o.Default), Quote(o.Summary))
		if len(o.Allowed) > 0 {
			fmt.Fprintf(sb, " allowed=%s", Quote(strings.Join(o.Allowed, ",")))
		}
		if o.Group != "" {
			fmt.Fprintf(sb, " group=%s", Quote(o.Group))
		}
	}
}

func parseOption(line string) OptionRow {
	f := Fields(line)
	return OptionRow{
		Key:     f["option"],
		Type:    f["type"],
		Default: f["default"],
		Summary: f["summary"],
		Allowed: List(f["allowed"]),
		Group:   f["group"],
	}
}

// ---------------------------------------------------------------------------
// display policy

// ModePolicy is a "display policy" response: a mode's policy as JSON. Mode
// is set when the request named a region, and is the mode running there.
type ModePolicy struct {
	Mode string
	JSON json.RawMessage
}

// FormatPolicy formats a "display policy" response.
func FormatPolicy(p ModePolicy) string {
	if p.Mode == "" {
		return okWord + " " + string(p.JSON)
	}
	return fmt.Sprintf("%s mode=%s %s", okWord, p.Mode, p.JSON)
}

// ParsePolicy parses a "display policy" response.
func ParsePolicy(resp Response) ModePolicy {
	head := strings.TrimSpace(resp.Head)
	var p ModePolicy
	if strings.HasPrefix(head, "mode=") {
		mode, rest, _ := strings.Cut(head, " ")
		p.Mode = strings.TrimPrefix(mode, "mode=")
		head = strings.TrimSpace(rest)
	}
	p.JSON = json.RawMessage(head)
	return p
}

// ---------------------------------------------------------------------------
// help modes

// HelpCommand is one mode command in a "help modes" response. Mode is set
// when the command belongs to a registered mode.
type HelpCommand struct {
	Verb    string
	Usage   string // omitted when empty
	Summary string // omitted when empty
	Mode    *HelpMode
}

// HelpMode is the mode metadata of a HelpCommand.
type HelpMode struct {
	Title    string
	Scope    string
	Category string
	Options  []OptionRow
}

// FormatHelpModes formats a "help modes" response.
func FormatHelpModes(cmds []HelpCommand) string {
	if len(cmds) == 0 {
		return okWord + " " + noneHead
	}
	var sb strings.Builder
	sb.WriteString(okWord)
	for _, c := range cmds {
		fmt.Fprintf(&sb, "\n  verb=%s", c.Verb)
		if c.Usage != "" {
			fmt.Fprintf(&sb, " usage=%s", Quote(c.Usage))
		}
		if c.Summary != "" {
			fmt.Fprintf(&sb, " summary=%s", Quote(c.Summary))
		}
		if m := c.Mode; m != nil {
			fmt.Fprintf(&sb, " mode_title=%s scope=%s category=%s", Quote(m.Title), m.Scope, Quote(m.Category))
			writeOptions(&sb, helpOptionIndent, m.Options)
		}
	}
	return sb.String()
}

// ParseHelpModes parses a "help modes" response.
func ParseHelpModes(resp Response) []HelpCommand {
	var out []HelpCommand
	for _, raw := range resp.Body {
		line := strings.TrimSpace(raw)
		switch {
		case strings.HasPrefix(line, "verb="):
			f := Fields(line)
			c := HelpCommand{Verb: f["verb"], Usage: f["usage"], Summary: f["summary"]}
			if _, ok := f["mode_title"]; ok {
				c.Mode = &HelpMode{Title: f["mode_title"], Scope: f["scope"], Category: f["category"]}
			}
			out = append(out, c)
		case strings.HasPrefix(line, "option="):
			if len(out) == 0 || out[len(out)-1].Mode == nil {
				continue
			}
			m := out[len(out)-1].Mode
			m.Options = append(m.Options, parseOption(line))
		}
	}
	return out
}

// bodyLines returns the trimmed body lines that start with prefix.
func bodyLines(resp Response, prefix string) []string {
	var out []string
	for _, raw := range resp.Body {
		if line := strings.TrimSpace(raw); strings.HasPrefix(line, prefix) {
			out = append(out, line)
		}
	}
	return out
}
