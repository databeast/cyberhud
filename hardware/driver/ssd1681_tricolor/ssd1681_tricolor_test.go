package ssd1681_tricolor

import (
	"bytes"
	"image"
	"image/color"
	"testing"

	"github.com/databeast/cyberhud/hardware/driver"
)

func TestPackFramesInkPlanes(t *testing.T) {
	d := &SSD1681TriColor{cfg: driver.DriverConfig{Width: 16, Height: 1}, ramWidth: 16, ramHeight: 1}
	img := image.NewRGBA(image.Rect(0, 0, 16, 1))
	img.Set(0, 0, color.White)                          // bright content -> black ink
	img.Set(1, 0, color.RGBA{0xFF, 0, 0, 0xFF})         // red -> red plane only
	img.Set(2, 0, color.RGBA{0x20, 0x20, 0x20, 0xFF})   // dark background -> paper
	img.Set(9, 0, color.RGBA{0xFF, 0xBF, 0, 0xFF})      // amber -> red plane
	img.Set(10, 0, color.RGBA{0x70, 0, 0, 0xFF})        // dim red -> red plane

	black, red := d.packFrames(img)
	wantBlack := []byte{0x7F, 0xFF}
	wantRed := []byte{0x40, 0x60}
	if !bytes.Equal(black, wantBlack) {
		t.Fatalf("black plane = % X, want % X", black, wantBlack)
	}
	if !bytes.Equal(red, wantRed) {
		t.Fatalf("red plane = % X, want % X", red, wantRed)
	}
}

func TestPackFramesRotated(t *testing.T) {
	// Landscape 16x8 logical maps onto a portrait 8x16 RAM rotated 90 degrees.
	d := &SSD1681TriColor{cfg: driver.DriverConfig{Width: 16, Height: 8}, ramWidth: 8, ramHeight: 16, rotate90: true}
	img := image.NewRGBA(image.Rect(0, 0, 16, 8))
	img.Set(0, 0, color.White)
	img.Set(0, 2, color.White)

	black, _ := d.packFrames(img)
	if len(black) != 16 {
		t.Fatalf("black plane length = %d, want 16", len(black))
	}
	if black[0] != 0xFA {
		t.Fatalf("black[0] = %#02x, want 0xFA", black[0])
	}
}
