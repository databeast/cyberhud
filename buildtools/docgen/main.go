// Command docgen writes the documentation's generated tables from the
// registries: each display mode's options, from its catalog definition, and
// each panel's GPIO pins, from its definition. Pages include a table with
//
//	--8<-- "_generated/options/<mode>.md"
//	--8<-- "_generated/pins/<panel page>.md"
//
// The fragments are written at docs build time and are not committed (one
// source, no copy to drift). Run from the repository root before mkdocs:
//
//	go run ./buildtools/docgen
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/databeast/cyberhud/display/border"
	"github.com/databeast/cyberhud/display/catalog"
	"github.com/databeast/cyberhud/display/highlight"
	"github.com/databeast/cyberhud/display/wallpaper"
	_ "github.com/databeast/cyberhud/displaymodes/all"
	"github.com/databeast/cyberhud/hardware/panels"
	_ "github.com/databeast/cyberhud/hardware/panels/all"
)

func main() {
	out := flag.String("out", filepath.Join("ghpages", "docs", "_generated"), "directory to write the fragments into")
	flag.Parse()

	options, err := writeOptions(filepath.Join(*out, "options"))
	if err != nil {
		log.Fatal(err)
	}
	pins, err := writePins(filepath.Join(*out, "pins"))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("docgen: %d option tables, %d pin tables in %s\n", options, pins, *out)
}

// fresh empties dir (docgen's own output) and creates it.
func fresh(dir string) error {
	if err := os.RemoveAll(dir); err != nil {
		return err
	}
	return os.MkdirAll(dir, 0o755)
}

// writeOptions writes options/<DocSlug>.md for every mode with options.
func writeOptions(dir string) (int, error) {
	if err := fresh(dir); err != nil {
		return 0, err
	}
	n := 0
	for _, d := range catalog.Definitions() {
		opts := modeOwned(d.Options)
		if len(opts) == 0 {
			continue
		}
		if err := os.WriteFile(filepath.Join(dir, d.DocSlug()+".md"), []byte(optionsTable(opts)), 0o644); err != nil {
			return n, err
		}
		n++
	}
	// The decorations every mode accepts are documented once, on their own
	// pages: _generated/options/_border.md, _wallpaper.md and _highlight.md.
	for name, opts := range map[string][]catalog.OptionDefinition{
		"_border":    border.Decoration.Options(),
		"_wallpaper": wallpaper.Decoration.Options(),
		"_highlight": highlight.Decoration.Options(),
	} {
		if err := os.WriteFile(filepath.Join(dir, name+".md"), []byte(optionsTable(opts)), 0o644); err != nil {
			return n, err
		}
		n++
	}
	return n, nil
}

// modeOwned is opts without the decoration keys every mode accepts.
func modeOwned(opts []catalog.OptionDefinition) []catalog.OptionDefinition {
	var out []catalog.OptionDefinition
	for _, o := range opts {
		if border.Decoration.IsKey(o.Key) || wallpaper.Decoration.IsKey(o.Key) || highlight.Decoration.IsKey(o.Key) {
			continue
		}
		out = append(out, o)
	}
	return out
}

// optionsTable is a mode's options as a Markdown table.
func optionsTable(opts []catalog.OptionDefinition) string {
	var b strings.Builder
	b.WriteString("| Key | Type | Description | Default | Allowed Values |\n")
	b.WriteString("|-----|------|-------------|---------|----------------|\n")
	for _, o := range opts {
		fmt.Fprintf(&b, "| %s | %s | %s | %s | %s |\n",
			cell(o.Key), cell(o.Type), cell(o.Summary), cell(valueText(o.Default)), cell(allowedText(o)))
	}
	return b.String()
}

// valueText shows an empty value as "(empty)".
func valueText(v string) string {
	if v == "" {
		return "(empty)"
	}
	return v
}

// allowedText is an option's allowed values, "true, false" for a bool, or
// "any" when it takes any value of its type.
func allowedText(o catalog.OptionDefinition) string {
	if len(o.Allowed) == 0 {
		if o.Type == "bool" {
			return "true, false"
		}
		return "any"
	}
	vals := make([]string, len(o.Allowed))
	for i, v := range o.Allowed {
		if v == "" {
			v = "empty"
		}
		vals[i] = v
	}
	return strings.Join(vals, ", ")
}

// cell escapes s for a Markdown table cell.
func cell(s string) string {
	return strings.ReplaceAll(strings.ReplaceAll(s, "|", `\|`), "\n", " ")
}

// writePins writes pins/<DocPage>.md for every panel page. Panels sharing a
// page each get their own table, under their name.
func writePins(dir string) (int, error) {
	if err := fresh(dir); err != nil {
		return 0, err
	}
	byPage := map[string][]panels.Definition{}
	for _, d := range panels.All() {
		byPage[d.DocPage()] = append(byPage[d.DocPage()], d)
	}
	pages := make([]string, 0, len(byPage))
	for p := range byPage {
		pages = append(pages, p)
	}
	sort.Strings(pages)
	for _, page := range pages {
		defs := byPage[page]
		sort.Slice(defs, func(i, j int) bool { return defs[i].Name < defs[j].Name })
		var b strings.Builder
		for i, d := range defs {
			if len(defs) > 1 {
				if i > 0 {
					b.WriteString("\n")
				}
				fmt.Fprintf(&b, "**%s**\n\n", d.Name)
			}
			b.WriteString(pinTable(docPins(d)))
		}
		if err := os.WriteFile(filepath.Join(dir, page+".md"), []byte(b.String()), 0o644); err != nil {
			return 0, err
		}
	}
	return len(pages), nil
}

// docPins is the pins a panel's page lists: everything the panel claims,
// each screen's bus first.
func docPins(d panels.Definition) []panels.PinAssignment {
	return d.PinAssignments()
}

// pinTable is a panel's GPIO assignments as a Markdown table.
func pinTable(pins []panels.PinAssignment) string {
	if len(pins) == 0 {
		return "The panel claims no GPIO pins.\n"
	}
	var b strings.Builder
	b.WriteString("| Function | GPIO Pin |\n")
	b.WriteString("|----------|----------|\n")
	for _, p := range pins {
		fmt.Fprintf(&b, "| %s | %s |\n", cell(pinFunction(p.Label)), cell(p.GPIO))
	}
	return b.String()
}

// pinFunctions names the functions of the pin labels panels report.
var pinFunctions = map[string]string{
	"dc":       "DC (Data/Command)",
	"rst":      "RST (Reset)",
	"bl":       "Backlight",
	"busy":     "BUSY",
	"mosi":     "SPI MOSI",
	"sclk":     "SPI SCLK",
	"cs":       "SPI CS",
	"sda":      "I2C SDA",
	"scl":      "I2C SCL",
	"dpi":      "DPI video",
	"initmosi": "Panel init SPI MOSI",
	"initsclk": "Panel init SPI SCLK",
	"initcs":   "Panel init SPI CS",
	"touchsda": "Touch I2C SDA",
	"touchscl": "Touch I2C SCL",
	"key1":     "KEY1",
	"key2":     "KEY2",
	"key3":     "KEY3",
	"up":       "Joystick Up",
	"down":     "Joystick Down",
	"left":     "Joystick Left",
	"right":    "Joystick Right",
	"press":    "Joystick Press",
}

// pinFunction is the table's name for a pin label: "display_dc" is
// "DC (Data/Command)", "display1_cs" is "Screen 1 SPI CS".
func pinFunction(label string) string {
	group, pin, ok := strings.Cut(label, "_")
	if !ok {
		return label
	}
	name, known := pinFunctions[pin]
	if !known {
		name = pin
	}
	if screen, isScreen := strings.CutPrefix(group, "display"); isScreen && screen != "" {
		return "Screen " + screen + " " + name
	}
	return name
}
