package source

import (
	"strings"
	"testing"

	"github.com/databeast/cyberhud/display/surface/textlayout"
	"github.com/databeast/cyberhud/display/surface/tiercatalog"
)

// A font name that is not a registered family used to reach tierselect.Select,
// which panics. It must fall back to spleen and say so.
func TestUnknownFontFamilyFallsBack(t *testing.T) {
	hints := textlayout.Resolve(textlayout.HintSpec{Width: 240, Height: 240, Base: textlayout.DefaultBase()})

	for _, family := range []string{"ascii-5x7", "mono-16px", "no-such-family"} {
		face := ResolveFace(hints, family, tiercatalog.TierNormal)
		if face == nil || !strings.HasPrefix(face.ID(), "spleen-") {
			t.Errorf("ResolveFace(%q) = %v, want a spleen face", family, face)
		}
		got, _, warning := resolveDirectiveFont(LineDirective{Font: family}, Policy{}, hints, tiercatalog.TierNormal)
		if got == nil || !strings.HasPrefix(got.ID(), "spleen-") {
			t.Errorf("resolveDirectiveFont(%q) face = %v, want a spleen face", family, got)
		}
		if warning == "" {
			t.Errorf("resolveDirectiveFont(%q) gave no warning", family)
		}
	}

	face, _, warning := resolveDirectiveFont(LineDirective{Font: "spleen"}, Policy{}, hints, tiercatalog.TierNormal)
	if face == nil || !strings.HasPrefix(face.ID(), "spleen-") || warning != "" {
		t.Errorf("resolveDirectiveFont(spleen) = %v, %q; want a spleen face and no warning", face, warning)
	}
}

func TestFontFamilyCodecRefusesUnknownFamily(t *testing.T) {
	c := fontFamilyCodec()
	for _, ok := range []string{"auto", "spleen"} {
		if v, err := c.Parse(ok); err != nil || v != ok {
			t.Errorf("Parse(%q) = %q, %v; want it accepted", ok, v, err)
		}
	}
	for _, bad := range []string{"ascii-5x7", "mono-16px", "spleen-8x16", ""} {
		if v, err := c.Parse(bad); err == nil {
			t.Errorf("Parse(%q) = %q; want an error", bad, v)
		}
	}
}
