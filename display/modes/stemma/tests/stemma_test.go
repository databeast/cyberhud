package tests_test

import (
	"image"
	"image/color"
	"strings"
	"testing"

	"github.com/databeast/cyberhud/display/modes/stemma"
	"github.com/databeast/cyberhud/display/modes/stemma/source"
	"github.com/databeast/cyberhud/display/surface/textlayout"
)

// --- Scanner ---

func TestScannerNew_defaults(t *testing.T) {
	s := source.New(nil, 0)
	if s == nil {
		t.Fatal("expected non-nil Scanner")
	}
	// Before any scan, Devices() should return an empty slice.
	devs := s.Devices()
	if len(devs) != 0 {
		t.Fatalf("expected 0 devices before scan, got %d", len(devs))
	}
}

func TestScannerPresentDevices_empty(t *testing.T) {
	s := source.New([]string{"/dev/i2c-99"}, 0)
	// Bus doesn't exist; PresentDevices must still return a slice (possibly empty).
	present := s.PresentDevices()
	if present == nil {
		t.Fatal("PresentDevices must not return nil")
	}
}

func TestDeviceKey(t *testing.T) {
	// scanAll on a non-existent bus must not panic.
	s := source.New([]string{"/dev/i2c-99"}, 0)
	s.Start()
	s.Stop()
	// After Stop, Devices() must still work.
	_ = s.Devices()
}

func TestScannerDevices_stableOrder(t *testing.T) {
	s := source.NewTestScanner(
		&source.Device{Bus: "/dev/i2c-3", Addr: 0x10},
		&source.Device{Bus: "/dev/i2c-1", Addr: 0x76},
		&source.Device{Bus: "/dev/i2c-1", Addr: 0x3C},
		&source.Device{Bus: "/dev/i2c-3", Addr: 0x08},
	)
	want := []struct {
		bus  string
		addr uint16
	}{
		{"/dev/i2c-1", 0x3C}, {"/dev/i2c-1", 0x76}, {"/dev/i2c-3", 0x08}, {"/dev/i2c-3", 0x10},
	}
	for round := 0; round < 20; round++ {
		devs := s.Devices()
		if len(devs) != len(want) {
			t.Fatalf("Devices() len=%d, want %d", len(devs), len(want))
		}
		for i, w := range want {
			if devs[i].Bus != w.bus || devs[i].Addr != w.addr {
				t.Fatalf("round %d: Devices()[%d] = %s 0x%02X, want %s 0x%02X", round, i, devs[i].Bus, devs[i].Addr, w.bus, w.addr)
			}
		}
	}
}

// --- Rows ---

// fakeIcon returns an 8x8 image for the status icons.
func fakeIcon(name string) (image.Image, bool) {
	switch name {
	case "check", "error":
		return image.NewRGBA(image.Rect(0, 0, 8, 8)), true
	default:
		return nil, false
	}
}

func TestNewSnapshot_rows(t *testing.T) {
	devs := []*source.Device{
		{Bus: "/dev/i2c-1", Addr: 0x76, Name: "BME280", Present: true},
		{Bus: "/dev/i2c-3", Addr: 0x3C, Name: "OLED", Present: false},
	}
	snap := source.NewSnapshot(devs, textlayout.CapColorFast, fakeIcon)
	if len(snap.Rows) != 2 || snap.Total != 2 || snap.Present != 1 {
		t.Fatalf("snapshot rows=%d total=%d present=%d, want 2/2/1", len(snap.Rows), snap.Total, snap.Present)
	}
	if got := snap.Summary(); got != "1/2 present" {
		t.Fatalf("Summary() = %q, want \"1/2 present\"", got)
	}
	r0, r1 := snap.Rows[0], snap.Rows[1]
	if len(r0.Candidates) == 0 || !strings.Contains(r0.Candidates[0], "/dev/i2c-1") || !strings.Contains(r1.Candidates[0], "/dev/i2c-3") {
		t.Fatalf("full candidates missing bus data: %v / %v", r0.Candidates, r1.Candidates)
	}
	// The first three candidates shed detail in order: bus, then address.
	for i := 1; i < 3; i++ {
		if len(r0.Candidates[i]) >= len(r0.Candidates[i-1]) {
			t.Fatalf("candidates are not in descending detail: %v", r0.Candidates)
		}
	}
	// The row text must be drawable: the panel fonts are ASCII-only.
	for _, r := range snap.Rows {
		for _, s := range append([]string{r.Mark}, r.Candidates...) {
			for _, ch := range s {
				if ch > 0x7E {
					t.Fatalf("row text %q has non-ASCII rune %q, which the bitmap fonts draw as a box", s, ch)
				}
			}
		}
	}
	if r0.Color != stemma.ColorPresent || r1.Color != stemma.ColorAbsent {
		t.Fatalf("row colors = %v / %v, want present / absent", r0.Color, r1.Color)
	}
	if r0.Icon == nil || r1.Icon == nil || r0.Label == "" {
		t.Fatalf("icons / labels not resolved: %+v %+v", r0, r1)
	}
}

func TestNewSnapshot_noIconResolver(t *testing.T) {
	snap := source.NewSnapshot([]*source.Device{{Addr: 0x76, Name: "BME280", Present: true}}, textlayout.CapColorFast, nil)
	if snap.HasIcons || snap.Rows[0].Icon != nil {
		t.Fatalf("snapshot without a resolver has icons: %+v", snap)
	}
}

func TestNewSnapshot_empty(t *testing.T) {
	snap := source.NewSnapshot(nil, textlayout.CapColorFast, fakeIcon)
	if len(snap.Rows) != 0 || snap.Total != 0 || snap.Present != 0 {
		t.Fatalf("empty snapshot = %+v", snap)
	}
}

// A 1-bit panel turns any color under luminance 128 black, so row text in the
// color palette's green or red would vanish there. Mono rows must be bright
// enough to survive that threshold, whatever their presence.
func TestPaletteFor_visibleOnEveryPanel(t *testing.T) {
	lum := func(c color.Color) uint32 {
		r, g, b, _ := c.RGBA()
		return (299*(r>>8) + 587*(g>>8) + 114*(b>>8)) / 1000
	}
	for _, c := range []int{textlayout.CapMonoSlow, textlayout.CapMonoFast} {
		p := source.PaletteFor(c)
		if lum(p.Active) < 128 || lum(p.Inactive) < 128 {
			t.Errorf("capability %d: palette luminance %d / %d is under the 1-bit threshold of 128", c, lum(p.Active), lum(p.Inactive))
		}
	}
	for _, c := range []int{textlayout.CapGrayscaleSlow, textlayout.CapGrayscaleFast} {
		p := source.PaletteFor(c)
		if lum(p.Active) <= lum(p.Inactive) {
			t.Errorf("capability %d: present (%d) is not brighter than absent (%d)", c, lum(p.Active), lum(p.Inactive))
		}
	}
	for _, c := range []int{textlayout.CapColorSlow, textlayout.CapColorFast} {
		if p := source.PaletteFor(c); p.Active != stemma.ColorPresent || p.Inactive != stemma.ColorAbsent {
			t.Errorf("capability %d: palette is not the color palette", c)
		}
	}
}

// --- Policy and command ---

func TestPolicy_default(t *testing.T) {
	stemma.SetPolicy(stemma.DefaultPolicy())
	p := stemma.GetPolicy()
	if p.Style != "" {
		t.Fatalf("DefaultPolicy().Style = %q, want \"\"", p.Style)
	}
}

func TestPolicy_normalization(t *testing.T) {
	stemma.SetPolicy(stemma.Policy{Style: "INVALID"})
	p := stemma.GetPolicy()
	if p.Style != "" {
		t.Fatalf("SetPolicy invalid style -> Style=%q, want \"\"", p.Style)
	}
}

func TestPolicy_restoreRoundTrip(t *testing.T) {
	stemma.SetPolicy(stemma.Policy{Style: "mono-slow-128x64-compact"})
	saved := stemma.GetPolicy().ToMap()
	stemma.SetPolicy(stemma.DefaultPolicy())
	if err := stemma.RestorePolicyForTest(saved); err != nil {
		t.Fatalf("RestorePolicy: %v", err)
	}
	if got := stemma.GetPolicy().Style; got != "mono-slow-128x64-compact" {
		t.Fatalf("restored Style = %q", got)
	}
	stemma.SetPolicy(stemma.DefaultPolicy())
}

func TestHandleCommand_query(t *testing.T) {
	stemma.SetPolicy(stemma.DefaultPolicy())
	resp := stemma.HandleCommand(nil)
	if !strings.HasPrefix(resp, "OK stemma") {
		t.Fatalf("HandleCommand(nil) = %q, want prefix \"OK stemma\"", resp)
	}
	if !strings.Contains(resp, "style=") {
		t.Fatalf("HandleCommand(nil) = %q, want to contain \"style=\"", resp)
	}
}

func TestHandleCommand_set_valid(t *testing.T) {
	stemma.SetPolicy(stemma.DefaultPolicy())
	resp := stemma.HandleCommand([]string{"style=mono-slow-128x64"})
	if !strings.HasPrefix(resp, "OK") {
		t.Fatalf("HandleCommand set valid = %q, want prefix \"OK\"", resp)
	}
	p := stemma.GetPolicy()
	if p.Style != "mono-slow-128x64" {
		t.Fatalf("after set style=mono-slow-128x64, Policy.Style = %q", p.Style)
	}
}

func TestHandleCommand_invalid_value(t *testing.T) {
	stemma.SetPolicy(stemma.DefaultPolicy())
	resp := stemma.HandleCommand([]string{"style=badval"})
	if !strings.HasPrefix(resp, "ERR") {
		t.Fatalf("HandleCommand invalid value = %q, want prefix \"ERR\"", resp)
	}
	// Policy should be unchanged.
	p := stemma.GetPolicy()
	if p.Style != "" {
		t.Fatalf("after invalid set, Policy.Style = %q, want \"\"", p.Style)
	}
}

func TestHandleCommand_unknown_key(t *testing.T) {
	resp := stemma.HandleCommand([]string{"bogus=val"})
	if !strings.HasPrefix(resp, "ERR") {
		t.Fatalf("HandleCommand unknown key = %q, want prefix \"ERR\"", resp)
	}
	if !strings.Contains(resp, "bogus") {
		t.Fatalf("HandleCommand unknown key = %q, want to contain \"bogus\"", resp)
	}
}

// --- Views ---

func TestBuildView_noDevices(t *testing.T) {
	stemma.SetPolicy(stemma.DefaultPolicy())

	hints := textlayout.TextHints{
		PixelWidth:   128,
		PixelHeight:  64,
		GlyphAdvance: 6,
		RowHeight:    10,
	}
	result := stemma.BuildView(nil, hints, fakeIcon, nil)
	if len(result.Items) != 1 || result.Items[0] != "(no devices found)" {
		t.Fatalf("BuildView no devices Items = %v", result.Items)
	}
	if result.Colors != nil {
		t.Fatalf("BuildView no devices Colors = %v, want nil", result.Colors)
	}
	if result.Sprites != nil {
		t.Fatalf("BuildView no devices Sprites = %v, want nil", result.Sprites)
	}
}

func TestBuildView_compact(t *testing.T) {
	stemma.SetPolicy(stemma.Policy{Style: "mono-slow-128x64-compact"})
	defer stemma.SetPolicy(stemma.DefaultPolicy())

	devs := []*source.Device{
		{Addr: 0x76, Name: "BME280", Present: true},
		{Addr: 0x3C, Name: "OLED", Present: false},
		{Addr: 0x44, Name: "SHT30", Present: true},
	}
	hints := textlayout.TextHints{
		PixelWidth:   128,
		PixelHeight:  64,
		GlyphAdvance: 6,
		RowHeight:    10,
	}
	result := stemma.BuildView(devs, hints, fakeIcon, nil)
	if len(result.Items) != 1 {
		t.Fatalf("BuildView compact Items len=%d, want 1", len(result.Items))
	}
	if result.Items[0] != "2/3 present" {
		t.Fatalf("BuildView compact Items[0] = %q, want \"2/3 present\"", result.Items[0])
	}
	if result.Colors != nil {
		t.Fatalf("BuildView compact Colors = %v, want nil", result.Colors)
	}
	if result.Sprites != nil {
		t.Fatalf("BuildView compact Sprites = %v, want nil", result.Sprites)
	}
}

func TestBuildView_list(t *testing.T) {
	stemma.SetPolicy(stemma.Policy{Style: "mono-slow-128x64"})
	defer stemma.SetPolicy(stemma.DefaultPolicy())

	devs := []*source.Device{
		{Addr: 0x76, Name: "BME280", Present: true},
		{Addr: 0x3C, Name: "OLED", Present: false},
	}
	hints := textlayout.TextHints{
		PixelWidth:   128,
		PixelHeight:  64,
		GlyphAdvance: 6,
		RowHeight:    10,
		GlyphWidth:   5,
		GlyphHeight:  7,
		Capability:   textlayout.CapColorFast,
	}
	result := stemma.BuildView(devs, hints, fakeIcon, nil)
	if len(result.Items) != 2 {
		t.Fatalf("BuildView list Items len=%d, want 2", len(result.Items))
	}
	if len(result.Colors) != 2 {
		t.Fatalf("BuildView list Colors len=%d, want 2", len(result.Colors))
	}
	// Present device gets green, absent gets red.
	if result.Colors[0] != stemma.ColorPresent {
		t.Errorf("Colors[0] = %v, want ColorPresent", result.Colors[0])
	}
	if result.Colors[1] != stemma.ColorAbsent {
		t.Errorf("Colors[1] = %v, want ColorAbsent", result.Colors[1])
	}
	// Sprites should be present.
	if len(result.Sprites) != 2 {
		t.Fatalf("BuildView list Sprites len=%d, want 2", len(result.Sprites))
	}
}

func TestBuildView_list_truncation(t *testing.T) {
	stemma.SetPolicy(stemma.Policy{Style: "mono-slow-128x64"})
	defer stemma.SetPolicy(stemma.DefaultPolicy())

	devs := []*source.Device{
		{Addr: 0x76, Name: "A very long device name that exceeds normal width", Present: true},
	}
	// Very narrow display: 48px wide with 6px advance = 8 chars max.
	hints := textlayout.TextHints{
		PixelWidth:   48,
		PixelHeight:  64,
		GlyphAdvance: 6,
		RowHeight:    10,
		GlyphWidth:   5,
		GlyphHeight:  7,
	}
	result := stemma.BuildView(devs, hints, fakeIcon, nil)
	if len(result.Items) != 1 {
		t.Fatalf("BuildView truncation Items len=%d, want 1", len(result.Items))
	}
	// 48px at 6px per glyph is 8 characters, 2 of them the icon cell. A name
	// that cannot fit is shortened to its first word, never ellipsized.
	got := result.Items[0]
	if len([]rune(got)) > 8 {
		t.Errorf("BuildView narrow row %q is %d runes, want <= 8", got, len([]rune(got)))
	}
	if strings.Contains(got, "...") || strings.ContainsRune(got, '\u2026') {
		t.Errorf("BuildView narrow row %q is ellipsized", got)
	}
}
