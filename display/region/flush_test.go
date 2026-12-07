package region

import (
	"image"
	"image/color"
	"strings"
	"testing"
)

// gradient returns a w×h image whose pixel (x,y) is uniquely identifiable.
func gradient(w, h int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetRGBA(x, y, color.RGBA{uint8(x*10 + 1), uint8(y*10 + 1), 7, 255})
		}
	}
	return img
}

func sameImage(a, b *image.RGBA) bool {
	if a.Bounds().Dx() != b.Bounds().Dx() || a.Bounds().Dy() != b.Bounds().Dy() {
		return false
	}
	for y := 0; y < a.Bounds().Dy(); y++ {
		for x := 0; x < a.Bounds().Dx(); x++ {
			if pixel(a, x, y) != pixel(b, x, y) {
				return false
			}
		}
	}
	return true
}

func newFlushFixture(t *testing.T, w, h int, screens ...ScreenPosition) (*VirtualDisplay, *FlushPath) {
	t.Helper()
	vd, err := NewVirtualDisplay(image.Rect(0, 0, w, h))
	if err != nil {
		t.Fatal(err)
	}
	return vd, NewFlushPath(vd, screens)
}

func TestFlushExtractsEachScreenAtZeroOrigin(t *testing.T) {
	left := &fakeTarget{name: "left"}
	right := &fakeTarget{name: "right"}
	vd, fp := newFlushFixture(t, 20, 10,
		ScreenPosition{Index: 0, Name: "left", Bounds: image.Rect(0, 0, 10, 10), Target: left},
		ScreenPosition{Index: 1, Name: "right", Bounds: image.Rect(10, 0, 20, 10), Target: right},
	)
	fill(vd.FrameBuffer(), image.Rect(0, 0, 10, 10), red)
	fill(vd.FrameBuffer(), image.Rect(10, 0, 20, 10), green)
	vd.FrameBuffer().SetRGBA(10, 0, blue) // right screen's own (0,0)

	if err := fp.Flush(); err != nil {
		t.Fatal(err)
	}

	l, r := left.last(t), right.last(t)
	if l.Bounds().Dx() != 10 || l.Bounds().Dy() != 10 || r.Bounds().Dx() != 10 || r.Bounds().Dy() != 10 {
		t.Fatalf("frame sizes: left %v right %v, want 10x10", l.Bounds(), r.Bounds())
	}
	if got := pixel(l, 9, 9); got != red {
		t.Errorf("left (9,9) = %v, want red", got)
	}
	if got := pixel(r, 0, 0); got != blue {
		t.Errorf("right (0,0) = %v, want blue (screen origin must be translated to 0,0)", got)
	}
	if got := pixel(r, 9, 9); got != green {
		t.Errorf("right (9,9) = %v, want green", got)
	}
}

func TestFlushProcessesScreensInIndexOrderRegardlessOfInputOrder(t *testing.T) {
	var order []string
	mk := func(name string) *fakeTarget { return &fakeTarget{name: name, order: &order} }
	screens := []ScreenPosition{
		{Index: 2, Name: "c", Bounds: image.Rect(20, 0, 30, 10), Target: mk("c")},
		{Index: 0, Name: "a", Bounds: image.Rect(0, 0, 10, 10), Target: mk("a")},
		{Index: 1, Name: "b", Bounds: image.Rect(10, 0, 20, 10), Target: mk("b")},
	}
	_, fp := newFlushFixture(t, 30, 10, screens...)

	if err := fp.Flush(); err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(order, ","); got != "a,b,c" {
		t.Fatalf("flush order = %s, want a,b,c", got)
	}
	if screens[0].Name != "c" {
		t.Fatal("NewFlushPath reordered the caller's slice")
	}
}

func TestFlushUncoveredPixelsAreOpaqueBlackAndNeverStale(t *testing.T) {
	tgt := &fakeTarget{name: "t"}
	vd, fp := newFlushFixture(t, 4, 4, ScreenPosition{Name: "t", Bounds: image.Rect(0, 0, 4, 4), Target: tgt})

	fill(vd.FrameBuffer(), vd.Bounds(), red)
	if err := fp.Flush(); err != nil {
		t.Fatal(err)
	}
	if got := pixel(tgt.last(t), 1, 1); got != red {
		t.Fatalf("first frame (1,1) = %v, want red", got)
	}

	// Transparent framebuffer: the reused buffer must not keep the old red.
	fill(vd.FrameBuffer(), vd.Bounds(), color.RGBA{})
	if err := fp.Flush(); err != nil {
		t.Fatal(err)
	}
	if got := pixel(tgt.last(t), 1, 1); got != black {
		t.Fatalf("second frame (1,1) = %v, want opaque black", got)
	}
}

func TestFlushCompositesTranslucentPixelsOverBlack(t *testing.T) {
	tgt := &fakeTarget{name: "t"}
	vd, fp := newFlushFixture(t, 2, 1, ScreenPosition{Name: "t", Bounds: image.Rect(0, 0, 2, 1), Target: tgt})
	// Premultiplied half-red: over opaque black this is 128,0,0 fully opaque.
	vd.FrameBuffer().SetRGBA(0, 0, color.RGBA{128, 0, 0, 128})

	if err := fp.Flush(); err != nil {
		t.Fatal(err)
	}
	if got, want := pixel(tgt.last(t), 0, 0), (color.RGBA{128, 0, 0, 255}); got != want {
		t.Fatalf("translucent pixel = %v, want %v", got, want)
	}
}

func TestFlushSkipsNilTargetAndScreensOutsideTheDisplay(t *testing.T) {
	outside := &fakeTarget{name: "outside"}
	ok := &fakeTarget{name: "ok"}
	_, fp := newFlushFixture(t, 10, 10,
		ScreenPosition{Index: 0, Name: "nil", Bounds: image.Rect(0, 0, 10, 10)},
		ScreenPosition{Index: 1, Name: "outside", Bounds: image.Rect(50, 50, 60, 60), Target: outside},
		ScreenPosition{Index: 2, Name: "ok", Bounds: image.Rect(0, 0, 10, 10), Target: ok},
	)
	if err := fp.Flush(); err != nil {
		t.Fatal(err)
	}
	if outside.count() != 0 {
		t.Error("a screen entirely outside the virtual display received a frame")
	}
	if ok.count() != 1 {
		t.Errorf("ok target got %d frames, want 1", ok.count())
	}
}

func TestFlushContinuesPastFailingScreenAndJoinsErrors(t *testing.T) {
	quietLogs(t)
	bad1 := &fakeTarget{name: "bad1", err: errTarget}
	good := &fakeTarget{name: "good"}
	bad2 := &fakeTarget{name: "bad2", err: errTarget}
	_, fp := newFlushFixture(t, 30, 10,
		ScreenPosition{Index: 0, Name: "bad1", Bounds: image.Rect(0, 0, 10, 10), Target: bad1},
		ScreenPosition{Index: 1, Name: "good", Bounds: image.Rect(10, 0, 20, 10), Target: good},
		ScreenPosition{Index: 2, Name: "bad2", Bounds: image.Rect(20, 0, 30, 10), Target: bad2},
	)

	err := fp.Flush()
	if err == nil {
		t.Fatal("expected a joined error")
	}
	if good.count() != 1 {
		t.Error("screen after a failing screen was not flushed")
	}
	if bad2.count() != 1 {
		t.Error("last screen was not flushed after an earlier failure")
	}
	for _, want := range []string{`"bad1"`, `"bad2"`} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not name screen %s", err, want)
		}
	}
	if strings.Contains(err.Error(), `"good"`) {
		t.Errorf("error %q blames the healthy screen", err)
	}
}

func TestFlushRotation180(t *testing.T) {
	tgt := &fakeTarget{name: "t"}
	vd, fp := newFlushFixture(t, 3, 2, ScreenPosition{Name: "t", Bounds: image.Rect(0, 0, 3, 2), Target: tgt, Rotation: 180})
	src := gradient(3, 2)
	copy(vd.FrameBuffer().Pix, src.Pix)

	if err := fp.Flush(); err != nil {
		t.Fatal(err)
	}
	got := tgt.last(t)
	if got.Bounds().Dx() != 3 || got.Bounds().Dy() != 2 {
		t.Fatalf("180° frame is %v, want 3x2", got.Bounds())
	}
	for y := 0; y < 2; y++ {
		for x := 0; x < 3; x++ {
			if want := pixel(src, 2-x, 1-y); pixel(got, x, y) != want {
				t.Fatalf("(%d,%d) = %v, want %v", x, y, pixel(got, x, y), want)
			}
		}
	}
}

func TestFlushQuarterTurnsSwapDimensionsAndInvertEachOther(t *testing.T) {
	// The direction of 90 versus 270 is intentionally not pinned here: the
	// field is documented as clockwise but see the report on rotateBuf. What
	// must hold either way is the geometry and that the two are inverses.
	src := gradient(3, 2)

	render := func(rot int) *image.RGBA {
		tgt := &fakeTarget{name: "t"}
		vd, fp := newFlushFixture(t, 3, 2, ScreenPosition{Name: "t", Bounds: image.Rect(0, 0, 3, 2), Target: tgt, Rotation: rot})
		copy(vd.FrameBuffer().Pix, src.Pix)
		if err := fp.Flush(); err != nil {
			t.Fatal(err)
		}
		return tgt.last(t)
	}

	r90, r270 := render(90), render(270)
	for name, img := range map[string]*image.RGBA{"90": r90, "270": r270} {
		if img.Bounds().Dx() != 2 || img.Bounds().Dy() != 3 {
			t.Fatalf("rotation %s frame is %v, want 2x3", name, img.Bounds())
		}
	}
	if sameImage(r90, r270) {
		t.Fatal("90 and 270 produced identical output")
	}

	// Rotating the 90 result by 90 again must equal the 180 result, and
	// rotating it by 270 must give back the source (whichever way "90" turns).
	back := image.NewRGBA(image.Rect(0, 0, 3, 2))
	rotateBuf(r90, back, 270)
	if !sameImage(back, src) {
		t.Error("270 applied to the 90 output did not restore the source")
	}
	r180 := image.NewRGBA(image.Rect(0, 0, 3, 2))
	rotateBuf(r90, r180, 90)
	want180 := image.NewRGBA(image.Rect(0, 0, 3, 2))
	rotateBuf(src, want180, 180)
	if !sameImage(r180, want180) {
		t.Error("two quarter turns did not equal a half turn")
	}
}

func TestFlushMirrorXFlipsAfterRotation(t *testing.T) {
	tgt := &fakeTarget{name: "t"}
	vd, fp := newFlushFixture(t, 3, 2, ScreenPosition{Name: "t", Bounds: image.Rect(0, 0, 3, 2), Target: tgt, MirrorX: true})
	src := gradient(3, 2)
	copy(vd.FrameBuffer().Pix, src.Pix)

	if err := fp.Flush(); err != nil {
		t.Fatal(err)
	}
	got := tgt.last(t)
	for y := 0; y < 2; y++ {
		for x := 0; x < 3; x++ {
			if want := pixel(src, 2-x, y); pixel(got, x, y) != want {
				t.Fatalf("(%d,%d) = %v, want %v", x, y, pixel(got, x, y), want)
			}
		}
	}
}

func TestFlushMirrorXIsAppliedEveryFrameNotCumulatively(t *testing.T) {
	tgt := &fakeTarget{name: "t"}
	vd, fp := newFlushFixture(t, 2, 1, ScreenPosition{Name: "t", Bounds: image.Rect(0, 0, 2, 1), Target: tgt, MirrorX: true})
	vd.FrameBuffer().SetRGBA(0, 0, red)
	vd.FrameBuffer().SetRGBA(1, 0, blue)

	for i := 0; i < 3; i++ {
		if err := fp.Flush(); err != nil {
			t.Fatal(err)
		}
		got := tgt.last(t)
		if pixel(got, 0, 0) != blue || pixel(got, 1, 0) != red {
			t.Fatalf("frame %d = %v,%v; want blue,red every time", i, pixel(got, 0, 0), pixel(got, 1, 0))
		}
	}
}

func TestMirrorXBufHandlesOddWidthAndLeavesMiddleColumn(t *testing.T) {
	img := gradient(5, 2)
	orig := gradient(5, 2)
	mirrorXBuf(img)
	for y := 0; y < 2; y++ {
		for x := 0; x < 5; x++ {
			if pixel(img, x, y) != pixel(orig, 4-x, y) {
				t.Fatalf("(%d,%d) wrong after mirror", x, y)
			}
		}
	}
}

func TestRotateBufMapsEveryPixelExactlyOnce(t *testing.T) {
	for _, deg := range []int{90, 180, 270} {
		src := gradient(4, 3)
		w, h := 4, 3
		if deg != 180 {
			w, h = 3, 4
		}
		dst := image.NewRGBA(image.Rect(0, 0, w, h))
		rotateBuf(src, dst, deg)

		seen := map[color.RGBA]int{}
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				seen[pixel(dst, x, y)]++
			}
		}
		if len(seen) != 12 {
			t.Errorf("rotation %d: %d distinct pixels, want 12 (a pixel was lost or duplicated)", deg, len(seen))
		}
	}
}

func TestRotateBufUnknownAngleLeavesDestinationUntouched(t *testing.T) {
	src := gradient(2, 2)
	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	rotateBuf(src, dst, 45)
	for _, b := range dst.Pix {
		if b != 0 {
			t.Fatal("unsupported angle wrote to the destination")
		}
	}
}

func TestNewFlushPathAllocatesRotationBuffersOnlyWhenNeeded(t *testing.T) {
	vd, _ := NewVirtualDisplay(image.Rect(0, 0, 10, 10))

	plain := NewFlushPath(vd, []ScreenPosition{{Bounds: image.Rect(0, 0, 10, 10)}})
	if plain.hwBufs != nil {
		t.Error("hardware buffers allocated for an unrotated panel")
	}

	rot := NewFlushPath(vd, []ScreenPosition{{Bounds: image.Rect(0, 0, 6, 4), Rotation: 90}})
	if rot.hwBufs == nil || rot.hwBufs[0].Bounds().Dx() != 4 || rot.hwBufs[0].Bounds().Dy() != 6 {
		t.Errorf("90° hardware buffer not swapped to 4x6: %v", rot.hwBufs)
	}

	half := NewFlushPath(vd, []ScreenPosition{{Bounds: image.Rect(0, 0, 6, 4), Rotation: 180}})
	if half.hwBufs == nil || half.hwBufs[0].Bounds().Dx() != 6 || half.hwBufs[0].Bounds().Dy() != 4 {
		t.Errorf("180° hardware buffer should keep 6x4: %v", half.hwBufs)
	}
}
