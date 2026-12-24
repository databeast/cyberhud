// Command sizzlereel renders the display-mode gallery video: an intro card
// declaring the gallery, then, grouped by category, a category title card
// ahead of each category's first mode, and for every display mode a title card (its name,
// category and catalog summary, animated with the attract modes' effect stack)
// followed by the mode's animated snapshot playing on the screen of a real
// hardware board, at the panel's native resolution.
//
// Everything the reel shows comes from elsewhere in the repo: the mode list
// and text from the display catalog, the demo from each mode's
// snapshots/color-fast-240x240.gif (written by `make snapshots`), and the board
// from an SVG whose rect with id="screen" marks the panel's pixels. FFmpeg
// rasterises the board and encodes the video; all compositing happens here so
// every panel pixel lands exactly on a board pixel.
//
// Beside the video it writes a .txt of chapter timestamps (the intro, then
// each mode from its title card), ready to paste into a YouTube description.
//
// Run from the repository root, after `make snapshots`:
//
//	go run ./buildtools/sizzlereel
package main

import (
	"flag"
	"fmt"
	"image/png"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func main() {
	log.SetFlags(0)
	log.SetPrefix("sizzlereel: ")

	var cfg config
	flag.StringVar(&cfg.root, "root", ".", "repository root")
	flag.StringVar(&cfg.board, "board", "ghpages/docs/display-modes/lcd_hat_flat_top_view.svg", "board SVG, relative to -root; its rect id=\"screen\" is the panel")
	flag.StringVar(&cfg.out, "o", "dist/sizzlereel/cyberhud-display-modes.mp4", "output video, relative to -root")
	flag.StringVar(&cfg.style, "style", "color-fast-240x240", "snapshot style whose GIF is the demo")
	flag.StringVar(&cfg.only, "modes", "", "comma-separated mode IDs to include (default: every non-test mode)")
	flag.StringVar(&cfg.skip, "skip", "cycle", "comma-separated mode IDs to leave out: meta-modes with no view of their own")
	flag.IntVar(&cfg.cardDwell, "card-dwell", 4, "seconds each title card holds between its entrance and exit")
	flag.DurationVar(&cfg.demo, "demo", 3*time.Second, "minimum time each mode's demo plays; a GIF plays whole loops")
	flag.StringVar(&cfg.png, "png", "", "write one frame of the first category card (with -modes, the first mode's card) to this PNG, relative to -root, instead of the video")
	flag.BoolVar(&cfg.strict, "strict", false, "fail when a mode has no GIF instead of showing its still")
	flag.Parse()

	if err := run(cfg); err != nil {
		log.Fatal(err)
	}
}

type config struct {
	root, board, out, style, only, skip, png string
	cardDwell                     int
	demo                          time.Duration
	strict                        bool
}

func (c config) path(rel string) string {
	if filepath.IsAbs(rel) {
		return rel
	}
	return filepath.Join(c.root, rel)
}

func run(cfg config) error {
	load := loadBoard
	if cfg.png != "" {
		load = loadBoardGeometry // a card needs only the board's size, not FFmpeg
	}
	board, err := load(cfg.path(cfg.board))
	if err != nil {
		return err
	}
	entries, err := gallery(cfg, board.screen.Size())
	if err != nil {
		return err
	}
	if len(entries) == 0 {
		return fmt.Errorf("no modes to show")
	}

	if cfg.png != "" {
		return writeCardPNG(cfg, board, entries)
	}

	out := cfg.path(cfg.out)
	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		return err
	}
	enc, err := newEncoder(out, board.img.Rect.Dx(), board.img.Rect.Dy())
	if err != nil {
		return err
	}
	r := newRenderer(enc)

	start := time.Now()
	var chapters []chapter
	mark := func(title string) {
		chapters = append(chapters, chapter{at: time.Duration(r.frames) * frameInterval, title: title})
	}
	mark("Intro")
	r.segment("intro", introCard(board.img.Rect.Size(), len(entries), cfg.cardDwell, 0))
	runs := categoryRuns(entries)
	ci := 0
	for i, e := range entries {
		mark(e.def.Title)
		if i == 0 || e.def.Category != entries[i-1].def.Category {
			c := runs[ci]
			r.segment(c.name+" category card", categoryCard(board.img.Rect.Size(), c.name, ci, len(runs), c.modes, cfg.cardDwell))
			ci++
		}
		r.segment(e.def.ID+" card", modeCard(board.img.Rect.Size(), e, i, len(entries), cfg.cardDwell))
		r.segment(e.def.ID+" demo", demoSegment(board, e.demo, cfg.demo))
	}
	if err := r.err; err != nil {
		enc.abort()
		return err
	}
	if err := enc.close(); err != nil {
		return err
	}
	chapterPath := strings.TrimSuffix(out, filepath.Ext(out)) + ".txt"
	if err := os.WriteFile(chapterPath, []byte(formatChapters(chapters)), 0o644); err != nil {
		return err
	}
	log.Printf("wrote %s: %d modes, %d frames (%s of video) in %s",
		out, len(entries), r.frames, time.Duration(r.frames)*frameInterval, time.Since(start).Round(time.Second))
	log.Printf("wrote %s: %d chapters", chapterPath, len(chapters))
	return nil
}

// writeCardPNG writes one settled frame of the first category's title card, or
// with -modes the first mode's, to show how the cards look without encoding
// the reel.
func writeCardPNG(cfg config, b board, entries []entry) error {
	runs := categoryRuns(entries)
	seg := categoryCard(b.img.Rect.Size(), runs[0].name, 0, len(runs), runs[0].modes, cfg.cardDwell)
	if cfg.only != "" {
		seg = modeCard(b.img.Rect.Size(), entries[0], 0, len(entries), cfg.cardDwell)
	}
	img := seg.render(min(seg.frames-1, 3*fps))
	path := cfg.path(cfg.png)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := png.Encode(f, img); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	log.Printf("wrote %s", path)
	return nil
}

// categoryRun is a stretch of consecutive entries sharing a category.
type categoryRun struct {
	name  string
	modes int
}

// categoryRuns splits entries into consecutive same-category runs.
func categoryRuns(entries []entry) []categoryRun {
	var runs []categoryRun
	for i, e := range entries {
		if i == 0 || e.def.Category != entries[i-1].def.Category {
			runs = append(runs, categoryRun{name: e.def.Category})
		}
		runs[len(runs)-1].modes++
	}
	return runs
}

// chapter is where a section of the reel starts.
type chapter struct {
	at    time.Duration
	title string
}

// formatChapters lists the chapters one per line as "M:SS Title" (or
// "H:MM:SS Title" once the reel passes an hour), the form YouTube reads from
// a video description. The first chapter starts at 0:00, as YouTube requires.
func formatChapters(cs []chapter) string {
	var b strings.Builder
	for _, c := range cs {
		s := int(c.at / time.Second)
		if s >= 3600 {
			fmt.Fprintf(&b, "%d:%02d:%02d %s\n", s/3600, s/60%60, s%60, c.title)
		} else {
			fmt.Fprintf(&b, "%d:%02d %s\n", s/60, s%60, c.title)
		}
	}
	return b.String()
}

// splitList is a comma-separated flag value as trimmed, lower-cased items.
func splitList(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		if p = strings.ToLower(strings.TrimSpace(p)); p != "" {
			out = append(out, p)
		}
	}
	return out
}
