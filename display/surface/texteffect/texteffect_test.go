package texteffect

import (
	"image"
	"image/color"
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

func TestNewProgress(t *testing.T) {
	start := time.Unix(100, 0)
	d := 2 * time.Second
	cases := []struct {
		now  time.Time
		want Progress
	}{
		{start.Add(-time.Second), 0},
		{start, 0},
		{start.Add(time.Second), 0.5},
		{start.Add(d), 1},
		{start.Add(10 * d), 1},
	}
	for _, c := range cases {
		if got := NewProgress(c.now, start, d); got != c.want {
			t.Errorf("NewProgress(%v) = %v, want %v", c.now.Sub(start), got, c.want)
		}
	}
	if NewProgress(start, start, 0) != 1 {
		t.Error("zero duration must be already done")
	}
}

func TestProgressEaseStepClamp(t *testing.T) {
	if Progress(0).Ease() != 0 || Progress(1).Ease() != 1 || Progress(0.5).Ease() != 0.5 {
		t.Error("smoothstep endpoints/midpoint wrong")
	}
	if Progress(-3).Clamp() != 0 || Progress(9).Clamp() != 1 {
		t.Error("Clamp wrong")
	}
	if Progress(0).Step(4) != 0 || Progress(1).Step(4) != 4 || Progress(0.5).Step(4) != 2 || Progress(1).Step(0) != 0 {
		t.Error("Step wrong")
	}
}

func TestFadeConstructorsAndZeroValueIsVisible(t *testing.T) {
	var zero Fade
	if zero != Visible || zero.Opacity() != 1 {
		t.Fatal("zero Fade must be fully visible")
	}
	if FadeIn(0) != Gone || FadeIn(1) != Visible || FadeOut(0) != Visible || FadeOut(1) != Gone {
		t.Error("FadeIn/FadeOut endpoints wrong")
	}
	if FadeFromOpacity(0.25) != 0.75 || FadeFromOpacity(2) != 0 || FadeFromOpacity(-1) != 1 {
		t.Error("FadeFromOpacity wrong")
	}
}

func TestBayerIsPermutation(t *testing.T) {
	seen := map[uint8]bool{}
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			seen[bayer[y][x]] = true
		}
	}
	if len(seen) != 64 {
		t.Fatalf("bayer matrix has %d distinct values, want 64", len(seen))
	}
}

func TestCoverageEndpointsAndDissolveIsBinary(t *testing.T) {
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			if Coverage(x, y, Visible, Dissolve) != 255 || Coverage(x, y, Gone, Dissolve) != 0 {
				t.Fatal("endpoints wrong")
			}
			if c := Coverage(x, y, 0.5, Dissolve); c != 0 && c != 255 {
				t.Fatalf("dissolve produced mid-level coverage %d", c)
			}
		}
	}
}

func TestDissolveDensityTracksOpacityAndIsMonotonic(t *testing.T) {
	prevOn := 65
	for _, f := range []Fade{0.0, 0.25, 0.5, 0.75, 1.0} {
		on := 0
		for y := 0; y < 8; y++ {
			for x := 0; x < 8; x++ {
				if Coverage(x, y, f, Dissolve) == 255 {
					on++
					// Kept at this fade means kept at every smaller fade.
					if f > 0 && Coverage(x, y, f-0.25, Dissolve) != 255 {
						t.Fatalf("pixel (%d,%d) kept at fade %v but not at %v", x, y, f, f-0.25)
					}
				}
			}
		}
		want := int(f.Opacity() * 64)
		if on != want {
			t.Errorf("fade %v: %d of 64 pixels on, want %d", f, on, want)
		}
		if on > prevOn {
			t.Errorf("pixels increased as fade grew")
		}
		prevOn = on
	}
}

func TestBlendIsSmooth(t *testing.T) {
	if got := Coverage(3, 3, 0.5, Blend); got < 126 || got > 129 {
		t.Errorf("blend at 0.5 = %d, want ~128", got)
	}
}

func TestApplyDissolvesSpriteAndLeavesVisibleUntouched(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 8, 8))
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			img.SetRGBA(x, y, color.RGBA{255, 255, 255, 255})
		}
	}
	Apply(img, image.Point{}, Visible, Dissolve)
	for _, p := range img.Pix {
		if p != 255 {
			t.Fatal("Visible fade must not touch the image")
		}
	}
	Apply(img, image.Point{}, 0.5, Dissolve)
	on := 0
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			a := img.RGBAAt(x, y).A
			if a != 0 && a != 255 {
				t.Fatalf("dissolve left a mid alpha %d", a)
			}
			if a == 255 {
				on++
			}
		}
	}
	if on != 32 {
		t.Errorf("%d pixels survive at fade 0.5, want 32", on)
	}
}

func TestApplyOriginAnchorsPattern(t *testing.T) {
	a := image.NewRGBA(image.Rect(0, 0, 8, 8))
	b := image.NewRGBA(image.Rect(0, 0, 8, 8))
	for _, img := range []*image.RGBA{a, b} {
		for i := range img.Pix {
			img.Pix[i] = 255
		}
	}
	Apply(a, image.Point{}, 0.5, Dissolve)
	Apply(b, image.Pt(8, 8), 0.5, Dissolve) // a whole matrix period away: same pattern
	if string(a.Pix) != string(b.Pix) {
		t.Error("origin shifted by the matrix period must give the same pattern")
	}
}

func TestDecryptEndpointsLengthAndDeterminism(t *testing.T) {
	text := "multi-user.target"
	if Decrypt(text, 1, 7) != text {
		t.Fatal("progress 1 must be the final text")
	}
	for _, p := range []Progress{0, 0.1, 0.33, 0.6, 0.9, 0.999} {
		got := Decrypt(text, p, 7)
		if utf8.RuneCountInString(got) != utf8.RuneCountInString(text) {
			t.Fatalf("p=%v changed length: %q", p, got)
		}
		if got != Decrypt(text, p, 7) {
			t.Fatalf("p=%v not deterministic", p)
		}
		for _, r := range got {
			if r > 0x7e {
				t.Fatalf("p=%v produced non-ASCII %q", p, r)
			}
		}
	}
	if Decrypt(text, 0, 7) == text {
		t.Error("progress 0 must not already be the final text")
	}
}

func TestDecryptKeepsSpacesAndNonASCII(t *testing.T) {
	got := Decrypt("a b\u00e9c", 0, 1)
	r := []rune(got)
	if r[1] != ' ' || r[3] != '\u00e9' {
		t.Errorf("space / non-ASCII rune was scrambled: %q", got)
	}
}

func TestDecryptResolvesLeftToRight(t *testing.T) {
	text := strings.Repeat("abcdefghij", 6)
	got := []rune(Decrypt(text, 0.5, 42))
	want := []rune(text)
	half := len(want) / 2
	left, right := 0, 0
	for i := range want {
		if got[i] != want[i] {
			continue
		}
		if i < half {
			left++
		} else {
			right++
		}
	}
	if left <= right {
		t.Errorf("expected the left half to resolve first, got %d left vs %d right matches", left, right)
	}
	if left < half*3/4 {
		t.Errorf("only %d of %d left-half runes locked at p=0.5", left, half)
	}
}

func TestDecryptSeedChangesPattern(t *testing.T) {
	if Decrypt("abcdefghij", 0.2, 1) == Decrypt("abcdefghij", 0.2, 2) {
		t.Error("different seeds should scramble differently")
	}
}

func TestTypewriter(t *testing.T) {
	text := "Loading: basic.target"
	if Typewriter(text, 0) != "" || Typewriter(text, 1) != text {
		t.Fatal("endpoints wrong")
	}
	prev := ""
	for i := 0; i <= 50; i++ {
		got := Typewriter(text, Progress(float64(i)/50))
		if !strings.HasPrefix(text, got) || len(got) < len(prev) {
			t.Fatalf("step %d: %q is not a growing prefix", i, got)
		}
		prev = got
	}
	if got := Typewriter("h\u00e9llo", 0.4); got != "h\u00e9" {
		t.Errorf("rune boundary cut wrong: %q", got)
	}
}
