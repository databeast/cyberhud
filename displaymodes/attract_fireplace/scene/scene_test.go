package scene

import (
	"bytes"
	"testing"

	kit "github.com/databeast/cyberhud/display/attractkit"
	"github.com/databeast/cyberhud/displaymodes/attract_fireplace/source"
	"github.com/databeast/cyberhud/hardware/panelcap"
)

func render(w, h, cell int, mono bool, depth panelcap.Depth, t float64) *kit.Canvas {
	sc := With(source.DefaultPolicy(), cell)
	c := kit.NewCanvas(w, h, sc, mono)
	c.T, c.Depth, c.Seed = t, depth, 7
	sc.Draw(c)
	return c
}

// The same time gives the same pixels.
func TestDeterministic(t *testing.T) {
	a := render(120, 80, 1, false, panelcap.DepthColor, 12.5)
	b := render(120, 80, 1, false, panelcap.DepthColor, 12.5)
	if !bytes.Equal(a.Back.Pix, b.Back.Pix) {
		t.Fatal("two renders at the same T differ")
	}
}

// The fire is hotter at the bottom of the panel than at the top.
func TestHotterAtBottom(t *testing.T) {
	c := render(160, 120, 1, false, panelcap.DepthColor, scenePeakT)
	var top, bottom int
	for x := 0; x < c.W; x++ {
		for y := 0; y < c.H/4; y++ {
			top += int(c.Back.RGBAAt(x, y).R)
			bottom += int(c.Back.RGBAAt(x, c.H-1-y).R)
		}
	}
	if bottom <= top*2 {
		t.Fatalf("bottom quarter red sum %d should far exceed top quarter's %d", bottom, top)
	}
}

// A 1-bit panel gets only black and white, with both present.
func TestMonoIsBlackAndWhite(t *testing.T) {
	c := render(128, 64, 1, true, panelcap.DepthMono1, scenePeakT)
	black, white := 0, 0
	for i := 0; i < len(c.Back.Pix); i += 4 {
		switch {
		case c.Back.Pix[i] == 0 && c.Back.Pix[i+1] == 0 && c.Back.Pix[i+2] == 0:
			black++
		case c.Back.Pix[i] == 255 && c.Back.Pix[i+1] == 255 && c.Back.Pix[i+2] == 255:
			white++
		default:
			t.Fatalf("pixel %d is neither black nor white", i/4)
		}
	}
	if black == 0 || white == 0 {
		t.Fatalf("black=%d white=%d, want both", black, white)
	}
}

// A grayscale panel gets no hue.
func TestGrayscaleHasNoHue(t *testing.T) {
	c := render(128, 96, 1, false, panelcap.DepthGray, scenePeakT)
	for i := 0; i < len(c.Back.Pix); i += 4 {
		if c.Back.Pix[i] != c.Back.Pix[i+1] || c.Back.Pix[i+1] != c.Back.Pix[i+2] {
			t.Fatalf("pixel %d has hue", i/4)
		}
	}
}

// scenePeakT is a T at which the default cycle is near its peak.
const scenePeakT = Still
