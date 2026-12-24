package image

import (
	stdimage "image"
	"image/color"
	"testing"

	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/internal/snapshot"
)

func testImage() stdimage.Image {
	img := stdimage.NewRGBA(stdimage.Rect(0, 0, 96, 64))
	for y := 0; y < 64; y++ {
		for x := 0; x < 96; x++ {
			img.SetRGBA(x, y, color.RGBA{R: uint8(x * 255 / 95), G: uint8(y * 255 / 63), B: uint8((x + y) * 255 / 158), A: 0xff})
		}
	}
	return img
}

// stillPolicies are the fit and border each still shows, by still name.
var stillPolicies = map[string]Policy{
	"mono-fast-128x64-truncate":         withFit(FitTruncate, StyleDefault),
	"color-fast-240x240-scale-bordered": withFit(FitScale, StyleBordered),
	"color-fast-320x240-stretch":        withFit(FitStretch, StyleDefault),
}

// withFit is the default policy showing images as fit and substyle say.
func withFit(fit Fit, substyle string) Policy {
	p := DefaultPolicy()
	p.Fit, p.Substyle = fit, substyle
	return p
}

// TestSnapshotsPNG renders the test gradient in each fit on its panel.
func TestSnapshotsPNG(t *testing.T) {
	snapshot.Run(t, snapshot.Mode{
		ID: "image",
		Styles: []snapshot.StyleInfo{
			{Name: "mono-fast-128x64-truncate", Width: 128, Height: 64, Capability: style.MonoFast},
			{Name: "color-fast-240x240-scale-bordered", Width: 240, Height: 240, Capability: style.ColorFast},
			{Name: "color-fast-320x240-stretch", Width: 320, Height: 240, Capability: style.ColorFast},
		},
		GalleryFragment: true,
		Reset:           Clear,
		Prepare: func(s snapshot.StyleInfo) func() {
			p := stillPolicies[s.Name]
			return func() { SetImage(testImage(), p) }
		},
	})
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

// TestSnapshotsGIF records pictures being pushed to the square median panel
// one after another, scaled to fit inside the border. The panel is not one
// of the stills, so this records with RenderGIFSet directly.
func TestSnapshotsGIF(t *testing.T) {
	const framesPerImage = 45 // an image every 1.5 s at 33 ms frames
	imgs := storyImages()
	pol := withFit(FitScale, StyleBordered)
	pol.Transition = "cut"
	t.Cleanup(Clear)
	snapshot.RenderGIFSet(t, "image", snapshot.OutputDir(t, snapshot.DefaultDir),
		[]snapshot.GIFStyle{{Name: "color-fast-240x240", Width: 240, Height: 240}},
		snapshot.WithFrameCount(framesPerImage*len(imgs)),
		snapshot.WithReset(Clear),
		snapshot.WithPreRender(func() { SetImage(imgs[0], pol) }),
		snapshot.WithBeforeFrame(func(frame int) {
			if frame > 0 && frame%framesPerImage == 0 && frame/framesPerImage < len(imgs) {
				SetImage(imgs[frame/framesPerImage], pol)
			}
		}),
	)
}
