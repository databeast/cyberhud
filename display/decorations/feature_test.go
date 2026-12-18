package decorations

import (
	"image/color"
	"strings"
	"testing"
)

// toy is a small decoration exercising every key kind.
type toy struct {
	On     bool
	Mode   string
	Size   int
	Colors []ColorName
}

var toyFeature = New("toy", func() toy { return toy{Mode: "plain", Size: 1} },
	Spec[toy]{Key: "toy", Kind: KindBool, Summary: "On.", Set: func(s *toy, v string) { s.On = v == "true" }},
	Spec[toy]{Key: "toy_mode", Kind: KindEnum, Summary: "Mode.",
		Allowed: func() []string { return []string{"plain", "fancy", "wild"} },
		Set:     func(s *toy, v string) { s.Mode = v }},
	Spec[toy]{Key: "toy_size", Kind: KindInt, Min: 0, Max: 10, Summary: "Size.",
		Set: func(s *toy, v string) { s.Size = Atoi(v) }},
	Spec[toy]{Key: "toy_colors", Kind: KindColorList, Summary: "Colors.",
		Set: func(s *toy, v string) { s.Colors = ColorList(v) }},
)

var panel = Panel{Width: 240, Height: 240, Fast: true}

func TestEveryKindRoundTripsThroughSetSnapshotRestore(t *testing.T) {
	const mode, other = "toy-roundtrip", "toy-roundtrip-restored"
	t.Cleanup(func() { toyFeature.Clear(mode); toyFeature.Clear(other) })

	for k, v := range map[string]string{"toy": "true", "toy_mode": "wild", "toy_size": "7", "toy_colors": "amber,red"} {
		if reason := toyFeature.Validate(k, v); reason != "" {
			t.Fatalf("%s=%s rejected: %s", k, v, reason)
		}
		toyFeature.Set(mode, k, v)
		if got := toyFeature.Get(mode, k); got != v {
			t.Errorf("Get(%s) = %q, want %q", k, got, v)
		}
	}

	snap := toyFeature.Snapshot(mode)
	if snap["toy"] != true || snap["toy_size"] != 7 {
		t.Errorf("snapshot should carry native types, got %#v", snap)
	}

	// Restore as JSON decoding would deliver it: numbers as float64.
	wire := map[string]interface{}{"style": "x"}
	for k, v := range snap {
		if n, ok := v.(int); ok {
			wire[k] = float64(n)
			continue
		}
		wire[k] = v
	}
	rest, err := toyFeature.Restore(other, wire)
	if err != nil {
		t.Fatalf("restore: %v", err)
	}
	if len(rest) != 1 || rest["style"] != "x" {
		t.Errorf("restore should return only other keys, got %#v", rest)
	}
	a, b := toyFeature.Resolve(mode, nil, panel), toyFeature.Resolve(other, nil, panel)
	if !a.On || a.Mode != "wild" || a.Size != 7 || len(a.Colors) != 2 {
		t.Errorf("resolved %+v", a)
	}
	if a.On != b.On || a.Mode != b.Mode || a.Size != b.Size || len(a.Colors) != len(b.Colors) {
		t.Errorf("restored settings differ: %+v vs %+v", a, b)
	}
}

func TestAutoClearsAnExplicitValue(t *testing.T) {
	const mode = "toy-auto"
	t.Cleanup(func() { toyFeature.Clear(mode) })

	toyFeature.Set(mode, "toy", "true")
	if !toyFeature.Resolve(mode, nil, panel).On {
		t.Fatal("explicit toy=true should apply")
	}
	toyFeature.Set(mode, "toy", "AUTO")
	if got := toyFeature.Get(mode, "toy"); got != Auto {
		t.Errorf("Get after auto = %q, want auto", got)
	}
	if toyFeature.Resolve(mode, nil, panel).On {
		t.Error("auto should fall back to the global default")
	}
	if _, saved := toyFeature.Snapshot(mode)["toy"]; saved {
		t.Error("a key on auto must not be persisted")
	}
}

func TestLayersResolvePerKey(t *testing.T) {
	const mode = "toy-layers"
	t.Cleanup(func() { toyFeature.Clear(mode) })

	toyFeature.RegisterModeDefault(mode, func(p Panel) Values {
		v := Values{"toy_mode": "fancy", "toy_size": "3"}
		if p.Mono {
			v["toy"] = "true"
		}
		return v
	})
	style := Static(Values{"toy_mode": "wild"})
	toyFeature.Set(mode, "toy_size", "9")

	s := toyFeature.Resolve(mode, style, panel)
	if s.Mode != "wild" {
		t.Errorf("style default should beat mode default: %q", s.Mode)
	}
	if s.Size != 9 {
		t.Errorf("explicit should beat every default: %d", s.Size)
	}
	if s.On {
		t.Error("color panel: mode default leaves it off")
	}
	if !toyFeature.Resolve(mode, style, Panel{Mono: true}).On {
		t.Error("mono panel: mode default turns it on")
	}
	if len(s.Colors) != 0 {
		t.Errorf("unset keys take the global default: %+v", s)
	}
}

func TestInvalidValuesAreRejectedAndDefaultsIgnoreTypos(t *testing.T) {
	for key, bad := range map[string]string{
		"toy": "maybe", "toy_mode": "loud", "toy_size": "11", "toy_colors": "amber",
	} {
		if toyFeature.Validate(key, bad) == "" {
			t.Errorf("%s=%s should be rejected", key, bad)
		}
	}
	if toyFeature.Validate("toy_colors", "amber,puce") == "" {
		t.Error("unknown color names should be rejected")
	}
	if toyFeature.Validate("not_a_toy_key", "true") == "" {
		t.Error("unknown keys should be rejected")
	}

	const mode = "toy-typo"
	toyFeature.RegisterModeDefault(mode, Static(Values{"toy": "true", "toy_mode": "fancyy"}))
	s := toyFeature.Resolve(mode, nil, panel)
	if !s.On || s.Mode != "plain" {
		t.Errorf("a typo in one default key must not break the others: %+v", s)
	}
}

func TestRestoreReportsBadValuesButKeepsGoodOnes(t *testing.T) {
	const mode = "toy-restore-bad"
	t.Cleanup(func() { toyFeature.Clear(mode) })
	_, err := toyFeature.Restore(mode, map[string]interface{}{"toy": true, "toy_size": "huge"})
	if err == nil || !strings.Contains(err.Error(), "toy_size") || !strings.HasPrefix(err.Error(), "toy:") {
		t.Fatalf("want an error naming the feature and toy_size, got %v", err)
	}
	if toyFeature.Get(mode, "toy") != "true" {
		t.Error("the valid key should still be applied")
	}
}

func TestDefaultsAreTaggedAndMerge(t *testing.T) {
	a := toyFeature.Default(Static(Values{"toy": "true"}))
	b := Defaults{"other": Static(nil)}
	m := Merge(a, b)
	if m.For("toy") == nil || m.For("other") == nil || m.For("missing") != nil {
		t.Errorf("merged defaults: %v", m)
	}
	if !toyFeature.Resolve("toy-defaults", m.For("toy"), panel).On {
		t.Error("a tagged style default should apply")
	}
}

func TestParseColorName(t *testing.T) {
	for in, want := range map[string]ColorName{" Accent ": Accent, "RED": "red", "amber": "amber"} {
		if got, err := ParseColorName(in); err != nil || got != want {
			t.Errorf("ParseColorName(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	for _, in := range []string{"", "none", "auto", "magenta"} {
		if got, err := ParseColorName(in); err == nil {
			t.Errorf("ParseColorName(%q) = %q, want an error", in, got)
		}
	}
}

func TestAccentFallsBackToWhite(t *testing.T) {
	if ResolveColor(Accent, color.RGBA{}) != White {
		t.Error("a style reporting no accent draws white")
	}
	amber := ResolveColor("amber", color.RGBA{})
	if amber == White {
		t.Fatal("amber should be a palette color")
	}
	if ResolveColor(Accent, amber) != amber {
		t.Error("accent draws in the reported color")
	}
}
