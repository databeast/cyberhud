package source

import (
	"bytes"
	"image"
	"image/color"
	"image/gif"
	"image/png"
	"testing"
	"time"
)

func solid(w, h int, c color.RGBA) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for i := 0; i < len(img.Pix); i += 4 {
		img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = c.R, c.G, c.B, c.A
	}
	return img
}

var (
	red   = color.RGBA{255, 0, 0, 255}
	blue  = color.RGBA{0, 0, 255, 255}
	black = color.RGBA{0, 0, 0, 255}
)

func TestPlaceFits(t *testing.T) {
	src := solid(40, 20, red) // twice as wide as tall
	cases := []struct {
		fit        Fit
		inside     image.Point // must be the picture
		outside    image.Point // must be the background
		hasOutside bool
	}{
		{FitScale, image.Pt(50, 50), image.Pt(50, 5), true},          // 100x50 centered in 100x100
		{FitStretch, image.Pt(1, 1), image.Point{}, false},           // covers everything
		{FitFill, image.Pt(1, 1), image.Point{}, false},              // covers everything
		{FitCenter, image.Pt(50, 50), image.Pt(10, 10), true},        // 40x20 centered
		{FitTruncate, image.Pt(5, 5), image.Pt(80, 80), true},        // 40x20 at the origin
	}
	for _, c := range cases {
		out := Place(src, 100, 100, c.fit, black)
		if out.Bounds().Dx() != 100 || out.Bounds().Dy() != 100 {
			t.Fatalf("%s: canvas is %v", c.fit, out.Bounds())
		}
		if got := out.RGBAAt(c.inside.X, c.inside.Y); got != red {
			t.Errorf("%s: pixel %v is %v, want the picture", c.fit, c.inside, got)
		}
		if c.hasOutside {
			if got := out.RGBAAt(c.outside.X, c.outside.Y); got != black {
				t.Errorf("%s: pixel %v is %v, want the background", c.fit, c.outside, got)
			}
		}
	}
}

func TestPlaceFillCoversWithoutBackground(t *testing.T) {
	out := Place(solid(40, 20, red), 100, 100, FitFill, color.RGBA{255, 255, 255, 255})
	for y := 0; y < 100; y++ {
		for x := 0; x < 100; x++ {
			if out.RGBAAt(x, y) != red {
				t.Fatalf("fill left background at (%d,%d): %v", x, y, out.RGBAAt(x, y))
			}
		}
	}
}

func TestBlendEnds(t *testing.T) {
	from, to := solid(32, 24, red), solid(32, 24, blue)
	for _, k := range Transitions {
		if got := Blend(from, to, k, 0); got != from {
			t.Errorf("%s at 0 is not the first picture", k)
		}
		if got := Blend(from, to, k, 1); got != to {
			t.Errorf("%s at 1 is not the second picture", k)
		}
		mid := Blend(from, to, k, 0.5)
		if mid.Bounds() != from.Bounds() {
			t.Errorf("%s at 0.5 is %v, want %v", k, mid.Bounds(), from.Bounds())
		}
	}
}

func TestBlendMidpoints(t *testing.T) {
	from, to := solid(10, 10, red), solid(10, 10, blue)
	if got := Blend(from, to, TransitionFade, 0.5).RGBAAt(0, 0); got != (color.RGBA{128, 0, 128, 255}) {
		t.Errorf("fade at 0.5 is %v", got)
	}
	push := Blend(from, to, TransitionPushLeft, 0.5)
	if push.RGBAAt(0, 0) != red || push.RGBAAt(9, 0) != blue {
		t.Errorf("push-left at 0.5: left %v right %v", push.RGBAAt(0, 0), push.RGBAAt(9, 0))
	}
	wipe := Blend(from, to, TransitionWipe, 0.5)
	if wipe.RGBAAt(0, 0) != blue || wipe.RGBAAt(9, 0) != red {
		t.Errorf("wipe at 0.5: left %v right %v", wipe.RGBAAt(0, 0), wipe.RGBAAt(9, 0))
	}
	iris := Blend(from, to, TransitionIris, 0.5)
	if iris.RGBAAt(5, 5) != blue || iris.RGBAAt(0, 0) != red {
		t.Errorf("iris at 0.5: center %v corner %v", iris.RGBAAt(5, 5), iris.RGBAAt(0, 0))
	}
}

func TestPickIsConcrete(t *testing.T) {
	for seed := -20; seed < 40; seed++ {
		if k := Pick(seed); k == TransitionCut || k == TransitionRandom {
			t.Fatalf("Pick(%d) = %s", seed, k)
		}
	}
}

func TestFrameAt(t *testing.T) {
	delays := []time.Duration{100 * time.Millisecond, 200 * time.Millisecond}
	for _, c := range []struct {
		at   time.Duration
		want int
	}{{0, 0}, {99 * time.Millisecond, 0}, {100 * time.Millisecond, 1}, {299 * time.Millisecond, 1}, {300 * time.Millisecond, 0}, {-time.Second, 0}} {
		if got := FrameAt(delays, c.at); got != c.want {
			t.Errorf("FrameAt(%v) = %d, want %d", c.at, got, c.want)
		}
	}
	if FrameAt(nil, time.Second) != 0 {
		t.Error("a still has frame 0")
	}
}

func TestDecodePNG(t *testing.T) {
	var buf bytes.Buffer
	if err := png.Encode(&buf, solid(8, 4, red)); err != nil {
		t.Fatal(err)
	}
	clip, err := Decode(&buf)
	if err != nil || len(clip.Frames) != 1 || clip.Duration() != 0 {
		t.Fatalf("clip %+v err %v", clip, err)
	}
}

func TestDecodeRejectsText(t *testing.T) {
	if _, err := Decode(bytes.NewReader([]byte("not an image"))); err == nil {
		t.Fatal("decoded text")
	}
}

func TestDecodeGIFKeepsFrames(t *testing.T) {
	pal := color.Palette{color.Black, color.White}
	g := &gif.GIF{}
	for i := 0; i < 3; i++ {
		f := image.NewPaletted(image.Rect(0, 0, 6, 6), pal)
		f.SetColorIndex(i, i, 1)
		g.Image = append(g.Image, f)
		g.Delay = append(g.Delay, 5) // 50 ms
		g.Disposal = append(g.Disposal, gif.DisposalNone)
	}
	var buf bytes.Buffer
	if err := gif.EncodeAll(&buf, g); err != nil {
		t.Fatal(err)
	}
	clip, err := Decode(&buf)
	if err != nil {
		t.Fatal(err)
	}
	if len(clip.Frames) != 3 || clip.Duration() != 150*time.Millisecond {
		t.Fatalf("frames %d duration %v", len(clip.Frames), clip.Duration())
	}
	// Each frame is a full opaque picture marking its own pixel.
	for i, fr := range clip.Frames {
		img := fr.(*image.RGBA)
		for j := 0; j < 3; j++ {
			want := black
			if j == i {
				want = color.RGBA{255, 255, 255, 255}
			}
			if got := img.RGBAAt(j, j); got != want {
				t.Errorf("frame %d pixel %d is %v, want %v", i, j, got, want)
			}
		}
	}
}
