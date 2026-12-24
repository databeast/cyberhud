package main

import (
	"bytes"
	"fmt"
	"image"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/databeast/cyberhud/display/catalog"
	_ "github.com/databeast/cyberhud/displaymodes/all"
	"github.com/databeast/cyberhud/displaymodes/attract_slogans/source"
)

// testCategory is the catalog category of the diagnostic modes, which are not
// part of the gallery.
const testCategory = "Test"

// entry is one mode in the gallery: its catalog definition, with text made
// safe for the bitmap fonts, and the demo that plays on the board.
type entry struct {
	def  catalog.Definition
	demo *demo
}

// gallery is the modes to show, grouped by category (catalog order within a
// group; the order given, with -modes), each with its demo loaded.
// A mode with no GIF shows its still (or, with -strict, fails the run); a
// mode with neither is left out with a warning.
func gallery(cfg config, screen image.Point) ([]entry, error) {
	defs := catalog.Definitions()
	if only := splitList(cfg.only); len(only) > 0 {
		defs = catalog.DescribeMany(only)
	} else {
		skip := map[string]bool{}
		for _, id := range splitList(cfg.skip) {
			skip[id] = true
		}
		kept := defs[:0]
		for _, d := range defs {
			if d.Category != testCategory && !skip[d.ID] {
				kept = append(kept, d)
			}
		}
		defs = groupByCategory(kept)
	}

	var out []entry
	var stills []string
	for _, d := range defs {
		d.Title = source.Normalize(d.Title)
		d.Category = source.Normalize(d.Category)
		d.Summary = source.Normalize(d.Summary)

		dir := cfg.path(filepath.Join("displaymodes", strings.ReplaceAll(d.ID, "-", "_"), "snapshots"))
		doc, _ := os.ReadFile(cfg.path(filepath.Join("ghpages", "docs", "display-modes", d.DocSlug()+".md")))
		gifPath := snapshotFile(dir, cfg.style, ".gif", doc)
		pngPath := snapshotFile(dir, cfg.style, "_0001.png", doc)
		var dm *demo
		var err error
		switch {
		case exists(gifPath):
			dm, err = loadGIF(gifPath)
		case cfg.strict:
			return nil, fmt.Errorf("%s: no %s", d.ID, gifPath)
		case exists(pngPath):
			dm, err = loadStill(pngPath)
			stills = append(stills, d.ID)
		default:
			log.Printf("warning: %s has no %s snapshot; left out", d.ID, cfg.style)
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("%s: %w", d.ID, err)
		}
		if dm.size != screen {
			return nil, fmt.Errorf("%s: demo is %v but the board's screen is %v", d.ID, dm.size, screen)
		}
		out = append(out, entry{def: d, demo: dm})
	}
	if len(stills) > 0 {
		log.Printf("warning: %d modes have no GIF and show a still: %s", len(stills), strings.Join(stills, ", "))
	}
	return out, nil
}

// groupByCategory puts each category's modes together. Categories come in the
// order their first mode appears in defs, and modes keep their order within a
// category.
func groupByCategory(defs []catalog.Definition) []catalog.Definition {
	var cats []string
	byCat := map[string][]catalog.Definition{}
	for _, d := range defs {
		if _, ok := byCat[d.Category]; !ok {
			cats = append(cats, d.Category)
		}
		byCat[d.Category] = append(byCat[d.Category], d)
	}
	out := make([]catalog.Definition, 0, len(defs))
	for _, c := range cats {
		out = append(out, byCat[c]...)
	}
	return out
}

// snapshotFile is the style's snapshot in dir: <style><suffix>, or, for a mode
// whose styles at that size are all sub-styles (thermal's -overview, -graph
// ...), the one <style>-<variant><suffix> there is, or, with several, the one
// whose GIF the mode's doc page (doc) shows as its preview. With none, it is
// the plain name, which does not exist.
func snapshotFile(dir, style, suffix string, doc []byte) string {
	plain := filepath.Join(dir, style+suffix)
	if exists(plain) {
		return plain
	}
	m, _ := filepath.Glob(filepath.Join(dir, style+"-*"+suffix))
	if len(m) == 1 {
		return m[0]
	}
	// Several variants: the one the mode's doc page shows as its preview.
	for _, p := range m {
		stem := strings.TrimSuffix(filepath.Base(p), suffix)
		if bytes.Contains(doc, []byte(stem+".gif")) {
			return p
		}
	}
	return plain
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
