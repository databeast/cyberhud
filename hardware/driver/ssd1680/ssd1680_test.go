package ssd1680

import (
	"image"
	"image/color"
	"testing"

	"github.com/databeast/cyberhud/hardware/driver"
)

func TestPackFramePolarity(t *testing.T) {
	d := &SSD1680{cfg: driver.DriverConfig{Width: 16, Height: 2}, ramWidth: 16, ramHeight: 2}
	img := image.NewRGBA(image.Rect(0, 0, 16, 2))
	img.Set(0, 0, color.White)              // bright content -> ink (cleared bit)
	img.Set(9, 1, color.White)              // bright content in second byte, second row
	img.Set(3, 0, color.RGBA{0x20, 0x20, 0x20, 0xFF}) // dim background -> stays paper

	got := d.packFrame(img)
	want := []byte{0x7F, 0xFF, 0xFF, 0xBF}
	if string(got) != string(want) {
		t.Fatalf("packFrame = % X, want % X", got, want)
	}
}
