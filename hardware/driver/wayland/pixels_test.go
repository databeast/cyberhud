package wayland

import (
	"bytes"
	"image"
	"image/color"
	"testing"
)

func testImage() *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	img.Set(0, 0, color.RGBA{R: 1, G: 2, B: 3, A: 255})
	img.Set(1, 0, color.RGBA{R: 4, G: 5, B: 6, A: 255})
	img.Set(0, 1, color.RGBA{R: 7, G: 8, B: 9, A: 255})
	img.Set(1, 1, color.RGBA{R: 10, G: 11, B: 12, A: 255})
	return img
}

func TestCopyFrameXBGRIsStraightCopy(t *testing.T) {
	dst := make([]byte, 16)
	copyFrame(dst, 8, 2, 2, formatXBGR8888, testImage())
	want := []byte{1, 2, 3, 255, 4, 5, 6, 255, 7, 8, 9, 255, 10, 11, 12, 255}
	if !bytes.Equal(dst, want) {
		t.Errorf("got %v", dst)
	}
}

func TestCopyFrameXRGBSwapsRedAndBlue(t *testing.T) {
	dst := make([]byte, 16)
	copyFrame(dst, 8, 2, 2, formatXRGB8888, testImage())
	want := []byte{3, 2, 1, 255, 6, 5, 4, 255, 9, 8, 7, 255, 12, 11, 10, 255}
	if !bytes.Equal(dst, want) {
		t.Errorf("got %v", dst)
	}
}

func TestCopyFrameGenericImageMatchesRGBA(t *testing.T) {
	src := testImage()
	nrgba := image.NewNRGBA(src.Bounds())
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			nrgba.Set(x, y, src.At(x, y))
		}
	}
	for _, f := range []shmFormat{formatXBGR8888, formatXRGB8888} {
		a, b := make([]byte, 16), make([]byte, 16)
		copyFrame(a, 8, 2, 2, f, src)
		copyFrame(b, 8, 2, 2, f, nrgba)
		if !bytes.Equal(a, b) {
			t.Errorf("%s: generic path %v differs from RGBA path %v", f, b, a)
		}
	}
}

func TestCopyFrameRespectsStrideAndSubImage(t *testing.T) {
	big := image.NewRGBA(image.Rect(0, 0, 4, 4))
	big.Set(1, 1, color.RGBA{R: 9, A: 255})
	sub := big.SubImage(image.Rect(1, 1, 3, 3)).(*image.RGBA)
	dst := bytes.Repeat([]byte{0xee}, 2*12) // stride 12 for a 2-wide buffer
	copyFrame(dst, 12, 2, 2, formatXBGR8888, sub)
	if dst[0] != 9 || dst[8] != 0xee || dst[12] != 0 {
		t.Errorf("got %v", dst)
	}
}

func TestChooseFormat(t *testing.T) {
	if f := chooseFormat([]shmFormat{0, formatXRGB8888, formatXBGR8888}); f != formatXBGR8888 {
		t.Errorf("got %s, want XBGR8888 when offered", f)
	}
	if f := chooseFormat([]shmFormat{0, formatXRGB8888}); f != formatXRGB8888 {
		t.Errorf("got %s, want XRGB8888", f)
	}
}
