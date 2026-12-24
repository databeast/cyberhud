package image

import (
	"bytes"
	"encoding/base64"
	stdimage "image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/databeast/cyberhud/display/frameclock"
	"github.com/databeast/cyberhud/display/modeapi"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
)

var (
	cRed   = color.RGBA{255, 0, 0, 255}
	cGreen = color.RGBA{0, 255, 0, 255}
	cBlue  = color.RGBA{0, 0, 255, 255}
)

func solidImage(c color.RGBA) *stdimage.RGBA {
	img := stdimage.NewRGBA(stdimage.Rect(0, 0, 16, 16))
	for i := 0; i < len(img.Pix); i += 4 {
		img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = c.R, c.G, c.B, c.A
	}
	return img
}

func pngBytes(t *testing.T, c color.RGBA) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := png.Encode(&buf, solidImage(c)); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// colorDir writes one solid PNG per color into a new directory, named so that
// they sort in the order given, and returns it.
func colorDir(t *testing.T, colors ...color.RGBA) string {
	t.Helper()
	dir := t.TempDir()
	for i, c := range colors {
		name := filepath.Join(dir, string(rune('a'+i))+".png")
		if err := os.WriteFile(name, pngBytes(t, c), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// testShow resets the mode, applies p, and returns an instance on a manual
// clock showing a 32x32 color panel.
func testShow(t *testing.T, p Policy) (*instance, *frameclock.Clock) {
	t.Helper()
	Clear()
	t.Cleanup(Clear)
	SetPolicy(p)
	clock := frameclock.NewManual(time.Date(2024, 1, 15, 12, 0, 0, 0, time.UTC))
	hints := textlayout.TextHints{PixelWidth: 32, PixelHeight: 32, Capability: style.ColorFast}
	return newInstance(modeapi.Env{Clock: clock, Hints: hints}).(*instance), clock
}

// shown is the color at the middle of the picture the instance draws now.
func shown(t *testing.T, inst *instance) color.RGBA {
	t.Helper()
	vd := inst.BuildView()
	if len(vd.Sprites) == 0 {
		t.Fatal("no sprite drawn")
	}
	return vd.Sprites[0].Image.RGBAAt(16, 16)
}

// cutPolicy is a slideshow of dir with no transition and a one second dwell.
func cutPolicy(dir string) Policy {
	p := DefaultPolicy()
	p.Dwell = time.Second
	p.Transition = "cut"
	p.Paths = []string{dir}
	return p
}

func TestSlideshowAdvancesByDwellAndLoops(t *testing.T) {
	inst, clock := testShow(t, cutPolicy(colorDir(t, cRed, cGreen, cBlue)))
	for i, want := range []color.RGBA{cRed, cGreen, cBlue, cRed} {
		if got := shown(t, inst); got != want {
			t.Fatalf("image %d is %v, want %v", i, got, want)
		}
		clock.Advance(1100 * time.Millisecond)
	}
}

func TestSlideshowHoldsBeforeDwell(t *testing.T) {
	inst, clock := testShow(t, cutPolicy(colorDir(t, cRed, cGreen)))
	shown(t, inst)
	clock.Advance(900 * time.Millisecond)
	if got := shown(t, inst); got != cRed {
		t.Fatalf("changed before the dwell: %v", got)
	}
}

func TestSlideshowStopsOnLastWithoutLoop(t *testing.T) {
	p := cutPolicy(colorDir(t, cRed, cGreen))
	p.Loop = false
	inst, clock := testShow(t, p)
	for range 5 {
		shown(t, inst)
		clock.Advance(1100 * time.Millisecond)
	}
	if got := shown(t, inst); got != cGreen {
		t.Fatalf("show did not stop on the last image: %v", got)
	}
}

func TestShuffleShowsEveryImageOncePerRound(t *testing.T) {
	p := cutPolicy(colorDir(t, cRed, cGreen, cBlue))
	p.Order = OrderShuffle
	inst, clock := testShow(t, p)
	seen := map[color.RGBA]int{}
	for range 3 {
		seen[shown(t, inst)]++
		clock.Advance(1100 * time.Millisecond)
	}
	if len(seen) != 3 {
		t.Fatalf("a round of three showed %v", seen)
	}
}

func TestTransitionBlendsThenSettles(t *testing.T) {
	p := cutPolicy(colorDir(t, cRed, cBlue))
	p.Transition = "fade"
	p.TransitionTime = time.Second
	inst, clock := testShow(t, p)
	shown(t, inst)
	clock.Advance(1000 * time.Millisecond) // dwell over: the change starts
	shown(t, inst)
	clock.Advance(500 * time.Millisecond)
	mid := shown(t, inst)
	if mid == cRed || mid == cBlue {
		t.Fatalf("halfway through a fade the picture is %v", mid)
	}
	clock.Advance(600 * time.Millisecond)
	if got := shown(t, inst); got != cBlue {
		t.Fatalf("after the transition the picture is %v", got)
	}
}

func TestStepActionsMoveTheShow(t *testing.T) {
	inst, _ := testShow(t, cutPolicy(colorDir(t, cRed, cGreen, cBlue)))
	shown(t, inst)
	inst.Invoke(actNextImage)
	if got := shown(t, inst); got != cGreen {
		t.Fatalf("next image shows %v", got)
	}
	inst.Invoke(actPrevImage)
	inst.Invoke(actPrevImage)
	if got := shown(t, inst); got != cBlue {
		t.Fatalf("two back from green shows %v, want blue (wrapped)", got)
	}
}

func TestUnreadableImageIsSkipped(t *testing.T) {
	dir := colorDir(t, cRed, cBlue)
	if err := os.WriteFile(filepath.Join(dir, "aa.png"), []byte("junk"), 0o600); err != nil {
		t.Fatal(err)
	}
	inst, clock := testShow(t, cutPolicy(dir))
	for range 4 {
		got := shown(t, inst)
		if got != cRed && got != cBlue {
			t.Fatalf("showed %v", got)
		}
		clock.Advance(1100 * time.Millisecond)
	}
}

func TestDirectoryIsRescanned(t *testing.T) {
	dir := colorDir(t, cRed)
	inst, clock := testShow(t, cutPolicy(dir))
	if got := shown(t, inst); got != cRed {
		t.Fatalf("got %v", got)
	}
	if err := os.WriteFile(filepath.Join(dir, "b.png"), pngBytes(t, cGreen), 0o600); err != nil {
		t.Fatal(err)
	}
	clock.Advance(scanEvery + time.Second)
	// The rescan finds the new file, and the dwell is long over.
	if got := shown(t, inst); got != cGreen {
		t.Fatalf("the added image never showed: %v", got)
	}
}

func TestNothingToShow(t *testing.T) {
	inst, _ := testShow(t, DefaultPolicy())
	vd := inst.BuildView()
	if len(vd.Sprites) != 0 {
		t.Fatal("drew a sprite with no image")
	}
}

func TestCommandsEditTheShow(t *testing.T) {
	Clear()
	t.Cleanup(Clear)
	dir := colorDir(t, cRed, cGreen)
	file := filepath.Join(dir, "a.png")
	b64 := base64.StdEncoding.EncodeToString(pngBytes(t, cBlue))

	for _, c := range []struct {
		args []string
		want string
	}{
		{[]string{"set", "file", file}, "OK image sources=1"},
		{[]string{"add", "file", dir}, "OK image sources=2"},
		{[]string{"add", "base64", b64}, "OK image sources=3"},
		{[]string{"add", "file", filepath.Join(dir, "nope.png")}, "ERR"},
		{[]string{"add", "base64", "!!!"}, "ERR"},
		{[]string{"add", "ftp", "x"}, "ERR"},
		{[]string{"remove", "1"}, "OK image sources=2"}, // the pushed image is number 1
		{[]string{"remove", "nothing"}, "ERR"},
		{[]string{"remove", dir}, "OK image sources=1"},
	} {
		if got := policy.Handle(c.args); !strings.HasPrefix(got, c.want) {
			t.Errorf("image %v = %q, want prefix %q", c.args, got, c.want)
		}
	}
	policy.Handle([]string{"add", "file", dir})
	if got := policy.Handle([]string{"list"}); !strings.Contains(got, "directory, 2 images") {
		t.Errorf("list = %q", got)
	}
	if got := policy.Handle([]string{"clear"}); got != "OK image cleared" || len(GetPolicy().Paths) != 0 {
		t.Errorf("clear = %q, paths %v", got, GetPolicy().Paths)
	}
}

func TestSetReplacesTheShow(t *testing.T) {
	Clear()
	t.Cleanup(Clear)
	dir := colorDir(t, cRed)
	policy.Handle([]string{"add", "file", dir})
	policy.Handle([]string{"set", "base64", base64.StdEncoding.EncodeToString(pngBytes(t, cBlue))})
	if len(GetPolicy().Paths) != 0 || pushedImages() != 1 {
		t.Fatalf("paths %v, pushed %d", GetPolicy().Paths, pushedImages())
	}
}

func TestPathsSurviveSaveAndRestore(t *testing.T) {
	Clear()
	t.Cleanup(Clear)
	dir := colorDir(t, cRed)
	policy.Handle([]string{"add", "file", dir})
	policy.Handle([]string{"dwell=30", "transition=iris", "order=shuffle"})
	saved := policy.ToMap(GetPolicy())
	Clear()
	if err := policy.Snapshotter().RestorePolicy(saved); err != nil {
		t.Fatal(err)
	}
	got := GetPolicy()
	if len(got.Paths) != 1 || got.Paths[0] != dir || got.Dwell != 30*time.Second || got.Transition != "iris" || got.Order != OrderShuffle {
		t.Fatalf("restored %+v", got)
	}
}

func TestPolicyKeysAreValidated(t *testing.T) {
	Clear()
	t.Cleanup(Clear)
	for _, arg := range []string{"dwell=0", "dwell=99999", "transition=spin", "transition_ms=5", "order=backwards", "fit=huge", "loop=maybe"} {
		if got := policy.Handle([]string{arg}); !strings.HasPrefix(got, "ERR") {
			t.Errorf("image %s = %q, want an error", arg, got)
		}
	}
	if got := policy.Handle([]string{"fit=fill", "background=white", "animate=false"}); !strings.HasPrefix(got, "OK") {
		t.Errorf("valid keys: %q", got)
	}
}
