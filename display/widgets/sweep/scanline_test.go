package sweep

import (
	"image"
	"image/color"
	"testing"

	"github.com/databeast/cyberhud/display/surface/texteffect"
)

var warm = color.RGBA{255, 240, 220, 160}

// headRow returns the first fully opaque row (Down/Up) in the sprite.
func opaqueRows(img *image.RGBA) (rows []int) {
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		if img.RGBAAt(0, y).A == 255 {
			rows = append(rows, y)
		}
	}
	return rows
}

func TestScanlineOnlyDuringThePass(t *testing.T) {
	cfg := ScanlineConfig{Bounds: image.Rect(0, 0, 40, 100), Color: warm}
	if Scanline(cfg, 0) != nil || Scanline(cfg, 1) != nil {
		t.Fatal("no sprite before the pass starts or after it ends")
	}
	if Scanline(ScanlineConfig{}, 0.5) != nil {
		t.Fatal("empty bounds must give nil")
	}
}

func TestScanlineDownMovesDownWithTrailAbove(t *testing.T) {
	cfg := ScanlineConfig{Bounds: image.Rect(0, 0, 40, 100), Thickness: 2, Trail: 10, Color: warm}
	early := opaqueRows(Scanline(cfg, 0.3).Image.(*image.RGBA))
	late := opaqueRows(Scanline(cfg, 0.6).Image.(*image.RGBA))
	if len(early) != 2 || len(late) != 2 || late[0] <= early[0] {
		t.Fatalf("head rows early %v late %v; want a 2px head moving down", early, late)
	}
	img := Scanline(cfg, 0.6).Image.(*image.RGBA)
	above, below := img.RGBAAt(0, late[0]-3).A, img.RGBAAt(0, late[1]+3).A
	if above == 0 || above == 255 || below != 0 {
		t.Fatalf("trail must glow behind (above) the head only: above %d below %d", above, below)
	}
	if img.RGBAAt(0, late[0]-2).A <= img.RGBAAt(0, late[0]-8).A {
		t.Fatal("trail must strengthen toward the head")
	}
}

func TestScanlineUpAndRight(t *testing.T) {
	up := ScanlineConfig{Bounds: image.Rect(0, 0, 40, 100), Direction: Up, Color: warm}
	if r := opaqueRows(Scanline(up, 0.2).Image.(*image.RGBA)); len(r) == 0 || r[0] < 50 {
		t.Fatalf("Up sweep starts near the bottom, head rows %v", r)
	}
	right := ScanlineConfig{Bounds: image.Rect(0, 0, 100, 20), Direction: Right, Thickness: 1, Color: warm}
	img := Scanline(right, 0.5).Image.(*image.RGBA)
	cols := 0
	for x := 0; x < 100; x++ {
		if img.RGBAAt(x, 10).A == 255 {
			cols++
			for y := 0; y < 20; y++ {
				if img.RGBAAt(x, y).A != 255 {
					t.Fatal("a Right sweep's head must span the full height")
				}
			}
		}
	}
	if cols != 1 {
		t.Fatalf("Right sweep head columns = %d, want 1", cols)
	}
}

func TestScanlineDissolveIsBinary(t *testing.T) {
	cfg := ScanlineConfig{Bounds: image.Rect(0, 0, 32, 64), Trail: 16, Color: warm, Dissolve: true}
	img := Scanline(cfg, texteffect.Progress(0.5)).Image.(*image.RGBA)
	for i := 3; i < len(img.Pix); i += 4 {
		if a := img.Pix[i]; a != 0 && a != 255 {
			t.Fatalf("dissolved trail has mid alpha %d", a)
		}
	}
}
