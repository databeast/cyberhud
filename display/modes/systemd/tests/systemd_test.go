package tests

import (
	"image"
	"strings"
	"testing"

	"github.com/databeast/cyberhud/display/decorations"
	"github.com/databeast/cyberhud/display/modes/systemd"
	"github.com/databeast/cyberhud/display/modes/systemd/source"
	"github.com/databeast/cyberhud/display/surface/textlayout"
	"github.com/databeast/cyberhud/display/wallpaper"
	"github.com/databeast/cyberhud/display/widgets"
)

func TestBuildItemsLoadingAndTransition(t *testing.T) {
	systemd.ResetStateForTest()
	systemd.SetProbesForTest(
		func() string { return "multi-user.target" },
		sequence([]string{"basic.target", "network-online.target"}),
		func() bool { return false },
		func() (int, int) { return 2, 8 },
	)

	items := systemd.BuildItems()
	if len(items) < 2 || items[0] != "Booting...." || items[1] != "Loading: basic.target" {
		t.Fatalf("first BuildItems()=%v", items)
	}

	items = systemd.BuildItems()
	if len(items) < 2 || items[1] != "Loaded: basic.target : Loading: network-online.target" {
		t.Fatalf("second BuildItems()=%v", items)
	}
}

func TestBuildItemsBootComplete(t *testing.T) {
	systemd.ResetStateForTest()
	systemd.SetProbesForTest(
		func() string { return "multi-user.target" },
		func() string { return "multi-user.target" },
		func() bool { return true },
		func() (int, int) { return 8, 8 },
	)
	items := systemd.BuildItems()
	if len(items) != 1 || items[0] != "Boot Complete" {
		t.Fatalf("BuildItems()=%v, want [Boot Complete]", items)
	}
	if !source.ReachedMultiUser() {
		t.Fatal("ReachedMultiUser()=false, want true")
	}
}

func TestBuildItemsDesiredFallbackWhenNoLoading(t *testing.T) {
	systemd.ResetStateForTest()
	systemd.SetProbesForTest(
		func() string { return "graphical.target" },
		func() string { return "" },
		func() bool { return false },
		func() (int, int) { return 1, 5 },
	)
	items := systemd.BuildItems()
	if len(items) < 2 || items[1] != "Loading: graphical.target" {
		t.Fatalf("BuildItems()=%v", items)
	}
}

func TestSanitizeTarget(t *testing.T) {
	cases := map[string]string{
		"multi-user.target":               "multi-user.target",
		"multi-user.target start running": "multi-user.target",
		"   graphical.target   ":          "graphical.target",
		"not-a-target.service":            "",
		"":                                "",
	}
	for in, want := range cases {
		if got := systemd.SanitizeTarget(in); got != want {
			t.Fatalf("sanitizeTarget(%q)=%q, want %q", in, got, want)
		}
	}
}

func TestSignatureReflectsState(t *testing.T) {
	systemd.ResetStateForTest()
	systemd.SetProbesForTest(
		func() string { return "multi-user.target" },
		sequence([]string{"basic.target", "network.target"}),
		func() bool { return false },
		func() (int, int) { return 1, 5 },
	)
	s1 := systemd.Signature()
	s2 := systemd.Signature()
	if s1 == s2 {
		t.Fatalf("Signature should change across loading transition, got %q", s1)
	}
}

func TestSignatureIncludesPolicyFingerprint(t *testing.T) {
	systemd.ResetStateForTest()
	systemd.SetProbesForTest(
		func() string { return "multi-user.target" },
		func() string { return "basic.target" },
		func() bool { return false },
		func() (int, int) { return 2, 8 },
	)

	systemd.SetPolicy(systemd.Policy{ColorAccent: "amber"})
	s1 := systemd.Signature()

	systemd.SetPolicy(systemd.Policy{ColorAccent: "cyan"})
	s2 := systemd.Signature()
	systemd.SetPolicy(systemd.DefaultPolicy())

	if s1 == s2 {
		t.Fatalf("Signature should differ when the accent changes: %q vs %q", s1, s2)
	}
}

func TestHandleCommandUseCmdutil(t *testing.T) {
	// Query returns OK with current state.
	resp := systemd.HandleCommand(nil)
	if !strings.HasPrefix(resp, "OK systemd") {
		t.Fatalf("HandleCommand(nil)=%q, want OK prefix", resp)
	}

	// Set the accent.
	resp = systemd.HandleCommand([]string{"color_accent=cyan"})
	if !strings.Contains(resp, "color_accent=cyan") {
		t.Fatalf("HandleCommand(color_accent=cyan)=%q, want color_accent=cyan in response", resp)
	}

	// systemd has one look: there is no style or substyle key.
	for _, key := range []string{"style=mono-fast-128x64", "substyle=compact"} {
		if resp = systemd.HandleCommand([]string{key}); !strings.HasPrefix(resp, "ERR") {
			t.Fatalf("HandleCommand(%s)=%q, want ERR prefix", key, resp)
		}
	}

	// Invalid key.
	resp = systemd.HandleCommand([]string{"bogus=x"})
	if !strings.HasPrefix(resp, "ERR") {
		t.Fatalf("HandleCommand(bogus=x)=%q, want ERR prefix", resp)
	}

	// Invalid accent value.
	resp = systemd.HandleCommand([]string{"color_accent=nonexistent"})
	if !strings.HasPrefix(resp, "ERR") {
		t.Fatalf("HandleCommand(color_accent=nonexistent)=%q, want ERR prefix", resp)
	}

	// Reset.
	systemd.SetPolicy(systemd.DefaultPolicy())
}

func TestEffectSwitchesThroughCommandAndSnapshot(t *testing.T) {
	t.Cleanup(func() { systemd.SetPolicy(systemd.DefaultPolicy()) })
	systemd.SetPolicy(systemd.DefaultPolicy())

	// Every effect is on by default and in the query line.
	resp := systemd.HandleCommand(nil)
	for _, k := range source.EffectKeys {
		if !strings.Contains(resp, k.Key()+"=true") {
			t.Errorf("query %q missing %s=true", resp, k.Key())
		}
	}

	for _, k := range source.EffectKeys {
		resp = systemd.HandleCommand([]string{k.Key() + "=false"})
		if !strings.Contains(resp, k.Key()+"=false") {
			t.Fatalf("%s=false: response %q", k.Key(), resp)
		}
		if k.Get(systemd.GetPolicy().Effects) {
			t.Fatalf("%s=false did not switch the effect off", k.Key())
		}
	}
	if resp = systemd.HandleCommand([]string{"grid=maybe"}); !strings.HasPrefix(resp, "ERR") {
		t.Fatalf("grid=maybe: %q, want ERR", resp)
	}

	// The policy snapshot round-trips every switch.
	snap := systemd.GetPolicy().ToMap()
	for _, k := range source.EffectKeys {
		if v, ok := snap[k.Key()].(bool); !ok || v {
			t.Fatalf("snapshot %s = %v, want false", k.Key(), snap[k.Key()])
		}
	}
	systemd.SetPolicy(systemd.DefaultPolicy())
	if err := systemd.RestorePolicyForTest(snap); err != nil {
		t.Fatal(err)
	}
	for _, k := range source.EffectKeys {
		if k.Get(systemd.GetPolicy().Effects) {
			t.Fatalf("restored %s is on, want off", k.Key())
		}
	}
}

func TestEffectSwitchesAreCatalogOptions(t *testing.T) {
	opts := map[string]string{}
	for _, o := range systemd.DefaultPolicy().Options() {
		opts[o.Key] = o.Type + "/" + o.Default
	}
	for _, k := range source.EffectKeys {
		if opts[k.Key()] != "bool/true" {
			t.Errorf("option %s = %q, want bool/true", k.Key(), opts[k.Key()])
		}
	}
}

func TestEffectSwitchesHideDecoration(t *testing.T) {
	t.Cleanup(func() { systemd.SetPolicy(systemd.DefaultPolicy()) })
	pendingProbes()
	hints := textlayout.DefaultTextHints(image.Rect(0, 0, 320, 240))
	hints.Capability = textlayout.CapColorFast // a panel whose style draws brackets
	p := systemd.DefaultPolicy()
	k, _ := source.LookupEffect("brackets")
	k.Set(&p.Effects, false)
	systemd.SetPolicy(p)
	labels := spriteLabels(systemd.BuildView(hints).Sprites)
	if labels["greeble-brackets"] {
		t.Fatalf("brackets=false still drew them: %v", labels)
	}
	// The moving floor is the framework's wallpaper now, never the mode's own.
	if labels["backdrop-grid"] || labels["backdrop-shimmer"] {
		t.Fatalf("systemd drew its own backdrop: %v", labels)
	}
}

func TestBuildViewDefaultStyle(t *testing.T) {
	systemd.ResetStateForTest()
	systemd.SetProbesForTest(
		func() string { return "multi-user.target" },
		func() string { return "basic.target" },
		func() bool { return false },
		func() (int, int) { return 3, 8 },
	)
	systemd.SetPolicy(systemd.DefaultPolicy())

	hints := textlayout.DefaultTextHints(image.Rect(0, 0, 240, 240))
	hints.Capability = textlayout.CapColorFast
	view := systemd.BuildView(hints)

	if len(view.Items) == 0 && len(view.Sprites) == 0 {
		t.Fatal("BuildView color-fast-240x240: no items and no sprites")
	}
}

// pendingProbes is a boot that has not reached anything yet; with no stage
// probe every rung reads pending.
func pendingProbes() {
	systemd.ResetStateForTest()
	systemd.SetProbesForTest(
		func() string { return "multi-user.target" },
		func() string { return "network.target" },
		func() bool { return false },
		func() (int, int) { return 2, 6 },
	)
}

func hasItemPrefix(items []string, prefix string) bool {
	for _, it := range items {
		if strings.HasPrefix(it, prefix) {
			return true
		}
	}
	return false
}

func spriteLabels(sprites []widgets.Sprite) map[string]bool {
	out := map[string]bool{}
	for _, s := range sprites {
		out[s.Label] = true
	}
	return out
}

func TestBuildViewMonoStyle(t *testing.T) {
	pendingProbes()
	systemd.SetPolicy(systemd.DefaultPolicy())

	view := systemd.BuildView(textlayout.DefaultTextHints(image.Rect(0, 0, 128, 64)))
	if !hasItemPrefix(view.Items, "[ ] ") {
		t.Fatalf("mono-fast-128x64 should show the ladder with pending markers, items=%q", view.Items)
	}
}

func TestBuildViewLargeColorHasWallpaperAndChrome(t *testing.T) {
	pendingProbes()
	systemd.SetPolicy(systemd.DefaultPolicy())

	hints := textlayout.DefaultTextHints(image.Rect(0, 0, 320, 240))
	hints.Capability = textlayout.CapColorFast // DefaultTextHints is a mono panel
	view := systemd.BuildView(hints)
	if labels := spriteLabels(view.Sprites); !labels["greeble-brackets"] {
		t.Errorf("color-fast-320x240 missing the brackets; have %v", labels)
	}
	if !hasItemPrefix(view.Items, "[ ] local-fs") {
		t.Errorf("color-fast-320x240 should show the full ladder, items=%q", view.Items)
	}
	// The floor is the framework's wallpaper, drawn by the renderer from the
	// mode's default, in the accent the view reports.
	w := wallpaper.Resolve("systemd", view.Decor.For(wallpaper.Name), decorations.PanelFor(hints))
	if w.Type != "grid-shimmer" || w.Color != decorations.Accent {
		t.Errorf("systemd wallpaper = %+v, want grid-shimmer in the accent", w)
	}
	if view.Accent.A == 0 {
		t.Error("the view should report its accent for the wallpaper")
	}
}

func TestWallpaperDefaultFollowsThePanel(t *testing.T) {
	for _, tc := range []struct {
		panel decorations.Panel
		want  wallpaper.Type
	}{
		{decorations.Panel{Width: 320, Height: 240, Fast: true}, "grid-shimmer"},
		{decorations.Panel{Width: 128, Height: 64, Mono: true, Fast: true}, "grid"},
		{decorations.Panel{Width: 160, Height: 40, Fast: true}, wallpaper.None},
	} {
		if got := wallpaper.Resolve("systemd", nil, tc.panel).Type; got != tc.want {
			t.Errorf("%+v: wallpaper %q, want %q", tc.panel, got, tc.want)
		}
	}
}

func TestBuildViewSmallColorStyle(t *testing.T) {
	pendingProbes()
	systemd.SetPolicy(systemd.DefaultPolicy())

	hints := textlayout.DefaultTextHints(image.Rect(0, 0, 128, 128))
	hints.Capability = textlayout.CapColorFast
	view := systemd.BuildView(hints)
	if !hasItemPrefix(view.Items, "[ ] ") {
		t.Fatalf("color-fast-128x128 should show the ladder, items=%q", view.Items)
	}
}

func TestBuildViewTinyPanelShowsPipsOnly(t *testing.T) {
	pendingProbes()
	systemd.SetPolicy(systemd.DefaultPolicy())

	hints := textlayout.DefaultTextHints(image.Rect(0, 0, 13, 9))
	hints.Capability = textlayout.CapColorFast
	view := systemd.BuildView(hints)
	if !spriteLabels(view.Sprites)["greeble-pips"] {
		t.Fatal("a 13x9 panel should show the stage pips")
	}
	for _, it := range view.Items {
		if it != "" {
			t.Fatalf("a 13x9 panel has no room for text, items=%q", view.Items)
		}
	}
}

func TestBuildViewIsDeterministic(t *testing.T) {
	pendingProbes()
	hints := textlayout.DefaultTextHints(image.Rect(0, 0, 240, 240))
	systemd.SetPolicy(systemd.DefaultPolicy())
	a := systemd.BuildView(hints)
	b := systemd.BuildView(hints)
	if len(a.LineOffsets) != len(b.LineOffsets) || a.OffsetY != b.OffsetY {
		t.Fatal("two builds of the same state laid out differently")
	}
	for i := range a.LineOffsets {
		if a.LineOffsets[i] != b.LineOffsets[i] {
			t.Fatal("two builds of the same state laid out differently")
		}
	}
}

func sequence(values []string) func() string {
	idx := 0
	return func() string {
		if len(values) == 0 {
			return ""
		}
		if idx >= len(values) {
			return values[len(values)-1]
		}
		v := values[idx]
		idx++
		return v
	}
}
