package cyberhudd

import (
	"image"
	"testing"

	"github.com/databeast/cyberhud/display/modeapi"
	"github.com/databeast/cyberhud/display/modes/serial"
	"github.com/databeast/cyberhud/display/modes/serial/source"
	"github.com/databeast/cyberhud/display/region"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
	"github.com/databeast/cyberhud/runtime/ui"
)

type matrixRenderInstance struct {
	hints textlayout.TextHints
}

func (*matrixRenderInstance) ID() string                     { return "serial" }
func (*matrixRenderInstance) Activate()                      {}
func (*matrixRenderInstance) Deactivate()                    {}
func (*matrixRenderInstance) ActionHandler() modeapi.Handler { return nil }
func (i *matrixRenderInstance) BuildView() style.ViewData    { return serial.BuildView(i.hints) }

// seedSerial sets the serial policy, then seeds the monitor's state; setting
// the policy afterwards would reset the seeded lines.
func seedSerial(s serial.Snapshot) {
	serial.SetPolicy(serial.DefaultPolicy())
	source.Seed(s, serial.DefaultPolicy())
}

func TestMatrixSerialRendersThroughRegion(t *testing.T) {
	t.Cleanup(func() {
		serial.SetPolicy(serial.DefaultPolicy())
		source.Reset()
	})
	for _, tt := range []struct {
		product string
		w, h    int
		cap     style.Capability
	}{
		{"adafruit-13x9-is31fl3741", 13, 9, style.ColorFast},
		{"adafruit-15x7-charlieplex", 15, 7, style.GrayscaleFast},
		{"adafruit-4120-charlieplex", 16, 8, style.GrayscaleFast},
	} {
		t.Run(tt.product, func(t *testing.T) {
			seedSerial(serial.Snapshot{Lines: []string{"ABC"}})
			bounds := image.Rect(0, 0, tt.w, tt.h)
			hints := textlayout.TextHints{PixelWidth: tt.w, PixelHeight: tt.h, Capability: tt.cap}
			factory := func(_ modeapi.ModeID, env modeapi.Env) (modeapi.ModeInstance, bool) {
				return &matrixRenderInstance{hints: env.Hints}, true
			}
			d, err := ui.NewDisplay(region.PanelActivationConfig{
				Screens: []region.ScreenPosition{{
					Bounds: bounds, Capability: tt.cap,
					HintProvider: func() textlayout.TextHints { return hints },
				}},
				DefaultMode:   "serial",
				AvailModes:    []string{"serial"},
				ModeValidator: func(string) bool { return true },
				PanelProduct:  tt.product,
			}, factory, nil, ui.WithLogf(t.Logf))
			if err != nil {
				t.Fatal(err)
			}
			r := d.RegionManager.Regions()[0]
			// No render loop runs, so the switch applies now.
			if _, err := d.RegionManager.Switch(r.Name(), "serial", modeapi.CauseBootstrap); err != nil {
				t.Fatal(err)
			}
			if err := d.Renderer.Render(r, nil); err != nil {
				t.Fatal(err)
			}
			fb := r.Surface().FrameBuffer()
			lit := 0
			for y := 0; y < tt.h; y++ {
				for x := 0; x < tt.w; x++ {
					c := fb.RGBAAt(x, y)
					if c.R != 0 || c.G != 0 || c.B != 0 {
						lit++
					}
				}
			}
			if lit == 0 {
				t.Fatal("serial character did not reach the framebuffer")
			}
		})
	}
}
