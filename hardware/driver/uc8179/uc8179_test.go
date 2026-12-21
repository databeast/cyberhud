package uc8179

import (
	"bytes"
	"image"
	"image/color"
	"testing"

	"github.com/databeast/cyberhud/hardware/driver"
)

func TestPackFramesInkPlanes(t *testing.T) {
	d := &UC8179{cfg: driver.DriverConfig{Width: 16, Height: 1}}
	img := image.NewRGBA(image.Rect(0, 0, 16, 1))
	img.Set(0, 0, color.White)
	img.Set(1, 0, color.RGBA{0xFF, 0, 0, 0xFF})
	img.Set(2, 0, color.RGBA{0x20, 0x20, 0x20, 0xFF})
	img.Set(9, 0, color.RGBA{0xFF, 0xBF, 0, 0xFF})
	img.Set(10, 0, color.RGBA{0x70, 0, 0, 0xFF})

	bw, red := d.packFrames(img)
	wantBW := []byte{0x7F, 0xFF}
	wantRed := []byte{0x40, 0x60}
	if !bytes.Equal(bw, wantBW) {
		t.Fatalf("B/W plane = % X, want % X", bw, wantBW)
	}
	if !bytes.Equal(red, wantRed) {
		t.Fatalf("red plane = % X, want % X", red, wantRed)
	}
}
