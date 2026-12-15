package image

import (
	stdimage "image"
	"image/color"
	"os"
	"path/filepath"
	"testing"

	"github.com/databeast/cyberhud/display/modes/testsnapshot"
)

var snapshotOutputDir = filepath.Join("snapshots")

func testImage() stdimage.Image {
	img := stdimage.NewRGBA(stdimage.Rect(0, 0, 96, 64))
	for y := 0; y < 64; y++ {
		for x := 0; x < 96; x++ {
			img.SetRGBA(x, y, color.RGBA{R: uint8(x * 255 / 95), G: uint8(y * 255 / 63), B: uint8((x + y) * 255 / 158), A: 0xff})
		}
	}
	return img
}

func TestImagePNGSnapshots(t *testing.T) {
	cases := []struct {
		name     string
		width    int
		height   int
		category testsnapshot.DisplayCategory
		policy   Policy
	}{
		{"mono-fast-128x64-truncate", 128, 64, testsnapshot.CategoryMono, Policy{Fit: FitTruncate, Substyle: StyleDefault}},
		{"color-fast-240x240-scale-bordered", 240, 240, testsnapshot.CategoryColor, Policy{Fit: FitScale, Substyle: StyleBordered}},
		{"color-fast-320x240-stretch", 320, 240, testsnapshot.CategoryColor, Policy{Fit: FitStretch, Substyle: StyleDefault}},
	}

	if err := os.RemoveAll(snapshotOutputDir); err != nil {
		t.Fatalf("failed to clean snapshot output directory: %v", err)
	}
	if err := os.MkdirAll(snapshotOutputDir, 0o755); err != nil {
		t.Fatalf("failed to create snapshot output directory: %v", err)
	}

	var pngPaths []string
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			pngPath := testsnapshot.RenderSnapshot(t,
				testsnapshot.WithMode("image"),
				testsnapshot.WithDimensions(tc.width, tc.height),
				testsnapshot.WithDisplayCategory(tc.category),
				testsnapshot.WithOutputDir(snapshotOutputDir),
				testsnapshot.WithBasename(tc.name),
				testsnapshot.WithReset(Clear),
				testsnapshot.WithPreRender(func() {
					SetImage(testImage(), tc.policy)
				}),
			)
			testsnapshot.VerifyAll(t, pngPath, tc.width, tc.height)
			pngPaths = append(pngPaths, pngPath)
		})
	}

	if err := testsnapshot.WriteGalleryFragmentFromPaths(snapshotOutputDir, "image", pngPaths); err != nil {
		t.Fatalf("failed to write gallery fragment: %v", err)
	}
}

// storyImages are the pictures pushed to the panel in turn during the GIF:
// the gradient the stills use, a landscape-shaped set of rings, and a tall
// banded image, so the fit and border are seen working on three shapes.
func storyImages() []stdimage.Image {
	rings := stdimage.NewRGBA(stdimage.Rect(0, 0, 120, 80))
	for y := 0; y < 80; y++ {
		for x := 0; x < 120; x++ {
			dx, dy := x-60, y-40
			if (dx*dx+dy*dy)/90%2 == 0 {
				rings.SetRGBA(x, y, color.RGBA{0xFF, 0xB0, 0x30, 0xFF})
			} else {
				rings.SetRGBA(x, y, color.RGBA{0x40, 0x18, 0x60, 0xFF})
			}
		}
	}
	bands := stdimage.NewRGBA(stdimage.Rect(0, 0, 48, 96))
	for y := 0; y < 96; y++ {
		for x := 0; x < 48; x++ {
			v := uint8(y * 255 / 95)
			bands.SetRGBA(x, y, color.RGBA{v, 0x60, 0xFF - v, 0xFF})
		}
	}
	return []stdimage.Image{testImage(), rings, bands}
}

// TestImageGIFSnapshots records pictures being pushed to the square median
// panel one after another, scaled to fit inside the border. Runs after the
// PNG test, which clears the snapshot directory.
func TestImageGIFSnapshots(t *testing.T) {
	const framesPerImage = 45 // an image every 1.5 s at 33 ms frames
	imgs := storyImages()
	pol := Policy{Fit: FitScale, Substyle: StyleBordered}
	t.Cleanup(Clear)
	testsnapshot.RenderGIFSet(t, "image", snapshotOutputDir,
		[]testsnapshot.GIFStyle{{Name: "color-fast-240x240", Width: 240, Height: 240}},
		testsnapshot.WithFrameCount(framesPerImage*len(imgs)),
		testsnapshot.WithReset(Clear),
		testsnapshot.WithPreRender(func() { SetImage(imgs[0], pol) }),
		testsnapshot.WithBeforeFrame(func(frame int) {
			if frame > 0 && frame%framesPerImage == 0 && frame/framesPerImage < len(imgs) {
				SetImage(imgs[frame/framesPerImage], pol)
			}
		}),
	)
}
