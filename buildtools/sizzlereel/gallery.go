package main

import (
	"fmt"
	"image"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/databeast/cyberhud/display/catalog"
	_ "github.com/databeast/cyberhud/display/modes/all"
	"github.com/databeast/cyberhud/display/modes/attract_slogans/source"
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

// gallery is the modes to show, in catalog order, each with its demo loaded.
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
		defs = kept
	}

	var out []entry
	var stills []string
	for _, d := range defs {
		d.Title = source.Normalize(d.Title)
		d.Category = source.Normalize(d.Category)
		d.Summary = source.Normalize(d.Summary)

		dir := cfg.path(filepath.Join("display", "modes", strings.ReplaceAll(d.ID, "-", "_"), "snapshots"))
		gifPath := snapshotFile(dir, cfg.style, ".gif")
		pngPath := snapshotFile(dir, cfg.style, "_0001.png")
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

// snapshotFile is the style's snapshot in dir: <style><suffix>, or, for a mode
// whose styles at that size are all sub-styles (thermal's -overview, -graph
// ...), the one <style>-<variant><suffix> there is. With none, or several to
// choose between, it is the plain name, which does not exist.
func snapshotFile(dir, style, suffix string) string {
	plain := filepath.Join(dir, style+suffix)
	if exists(plain) {
		return plain
	}
	if m, _ := filepath.Glob(filepath.Join(dir, style+"-*"+suffix)); len(m) == 1 {
		return m[0]
	}
	return plain
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
