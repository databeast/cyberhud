package epd4in26

import (
	"image"
	"image/color"
	"testing"

	"github.com/databeast/cyberhud/hardware/driver"
)

func TestPackFramePolarity(t *testing.T) {
	d := &EPD4in26{cfg: driver.DriverConfig{Width: 16, Height: 2}}
	img := image.NewRGBA(image.Rect(0, 0, 16, 2))
	img.Set(0, 0, color.White)
	img.Set(9, 1, color.White)
	// Above driver.MonoThreshold but below the old 0x8000 cutoff: must ink.
	img.Set(3, 0, color.RGBA{0x60, 0x60, 0x60, 0xFF})
	// Below driver.MonoThreshold: stays paper.
	img.Set(5, 0, color.RGBA{0x20, 0x20, 0x20, 0xFF})

	got := d.packFrame(img)
	want := []byte{0x6F, 0xFF, 0xFF, 0xBF}
	if string(got) != string(want) {
		t.Fatalf("packFrame = % X, want % X", got, want)
	}
}
