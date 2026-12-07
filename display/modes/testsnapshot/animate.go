package testsnapshot

import (
	"fmt"
	"image"
	"image/gif"
	"os"
	"path/filepath"
	"testing"

	"github.com/databeast/cyberhud/hardware/panels/pngpanel"
)

// MaxAnimationFrameCount caps the frames RenderAnimation captures: 30 seconds
// at the default 30fps interval. Animations are held in memory as paletted
// frames until encoded, so the cap bounds memory as well as file size.
const MaxAnimationFrameCount = 900

// AnimationResult describes an animated snapshot RenderAnimation wrote.
type AnimationResult struct {
	// Path is the written .gif file.
	Path string

	// Frames is the number of frames in the GIF. It equals the configured
	// frame count unless a readiness predicate extended the capture.
	Frames int

	// LossyFrames counts color frames that used more than 256 distinct colors
	// and were quantized to fit the GIF palette. Zero means every frame is
	// pixel-identical to the panel output. Mono and grayscale panels are always
	// zero. A reviewer judging fine color detail should check this first.
	LossyFrames int
}

// RenderAnimation renders a display mode through the same production pipeline
// as RenderSnapshot and writes every render pass as one frame of a looping GIF.
//
// It accepts the same options as RenderSnapshot. WithFrameCount is the number
// of frames captured, and WithFrameInterval is both the frame clock step and
// the GIF playback delay, so the animation plays at the speed the mode runs on
// hardware. Each frame goes through the PNG panel's own color conversion
// (pngpanel.Convert), so a GIF frame shows the same pixels a PNG snapshot taken
// at that instant would.
//
// When WithReadyWhen is set, frames rendered while waiting for readiness are
// kept: they are what the hardware would show during that time.
//
// The file is written to <outputDir>/<basename>.gif. RenderSnapshot writes
// <basename>_0001.png, so both can share a directory.
func RenderAnimation(t *testing.T, opts ...SnapshotOption) AnimationResult {
	t.Helper()
	cfg := applyDefaults(opts)
	cfg.t = t
	validate(t, cfg, MaxAnimationFrameCount)

	anim := newGIF()
	timeline := gifTimeline{interval: cfg.frameInterval}
	lossy := 0

	runPipeline(t, cfg, func(panel *pngpanel.PNGPanel, fb *image.RGBA) {
		out, err := panel.Convert(fb)
		if err != nil {
			t.Fatalf("snapshottest: panel.Convert failed on frame %d: %v", len(anim.Image)+1, err)
		}
		frame, wasLossy := palettize(out)
		if wasLossy {
			lossy++
		}
		anim.Image = append(anim.Image, frame)
		anim.Delay = append(anim.Delay, timeline.next())
		anim.Disposal = append(anim.Disposal, gif.DisposalNone)
	}, nil)

	path := animationPath(cfg)
	if err := writeGIF(path, anim); err != nil {
		t.Fatalf("snapshottest: %v", err)
	}

	return AnimationResult{Path: path, Frames: len(anim.Image), LossyFrames: lossy}
}

// animationPath computes the path to the rendered GIF file.
func animationPath(cfg *snapshotConfig) string {
	return filepath.Join(cfg.outputDir, cfg.basename+".gif")
}

// writeGIF encodes anim to path atomically (temp file, then rename), matching
// how the PNG panel writes, so a reader never sees a half-written file.
func writeGIF(path string, anim *gif.GIF) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("cannot create output directory for %q: %w", path, err)
	}
	tmp := path + ".tmp"
	f, err := os.Create(tmp)
	if err != nil {
		return fmt.Errorf("write failed for %q: %w", path, err)
	}
	if err := gif.EncodeAll(f, anim); err != nil {
		f.Close()
		os.Remove(tmp)
		return fmt.Errorf("GIF encode failed for %q: %w", path, err)
	}
	if err := f.Close(); err != nil {
		os.Remove(tmp)
		return fmt.Errorf("write failed for %q: %w", path, err)
	}
	if err := os.Rename(tmp, path); err != nil {
		os.Remove(tmp)
		return fmt.Errorf("rename failed for %q: %w", path, err)
	}
	return nil
}
