package systemd_test

import (
	"image"
	"reflect"
	"strings"
	"testing"

	"github.com/databeast/cyberhud/display/catalog"
	"github.com/databeast/cyberhud/display/decorations"
	"github.com/databeast/cyberhud/display/modes/systemd"
	"github.com/databeast/cyberhud/display/modes/systemd/source"
	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
	"github.com/databeast/cyberhud/display/wallpaper"
	"github.com/databeast/cyberhud/display/widgets"
	"github.com/databeast/cyberhud/hardware/panelcap"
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

	systemd.SetPolicy(systemd.Policy{ColorAccent: "red"})
	s2 := systemd.Signature()
	systemd.SetPolicy(systemd.DefaultPolicy())

	if s1 == s2 {
		t.Fatalf("Signature should differ when the accent changes: %q vs %q", s1, s2)
	}
}

// command runs the systemd console verb the way the console does.
func command(t *testing.T, args ...string) string {
	t.Helper()
	cmd, ok := catalog.Command("systemd")
	if !ok {
		t.Fatal("systemd command not registered")
	}
	return cmd.Handle(args)
}

func TestHandleCommand(t *testing.T) {
	t.Cleanup(func() { systemd.SetPolicy(systemd.DefaultPolicy()) })

	if resp := command(t); !strings.HasPrefix(resp, "OK systemd") {
		t.Fatalf("query = %q, want OK prefix", resp)
	}
	if resp := command(t, "color_accent=red"); !strings.Contains(resp, "color_accent=red") {
		t.Fatalf("color_accent=red: %q", resp)
	}
	// systemd has one look: there is no style or substyle key.
	for _, key := range []string{"style=mono-fast-128x64", "substyle=compact", "bogus=x", "color_accent=nonexistent"} {
		if resp := command(t, key); !strings.HasPrefix(resp, "ERR") {
			t.Fatalf("%s = %q, want ERR prefix", key, resp)
		}
	}
}

func TestEffectSwitchesThroughCommandAndSnapshot(t *testing.T) {
	t.Cleanup(func() { systemd.SetPolicy(systemd.DefaultPolicy()) })
	systemd.SetPolicy(systemd.DefaultPolicy())

	// Every effect is on by default and in the query line.
	resp := command(t)
	for _, k := range source.EffectKeys {
		if !strings.Contains(resp, k.Key()+"=true") {
			t.Errorf("query %q missing %s=true", resp, k.Key())
		}
	}

	for _, k := range source.EffectKeys {
		resp = command(t, k.Key()+"=false")
		if !strings.Contains(resp, k.Key()+"=false") {
			t.Fatalf("%s=false: response %q", k.Key(), resp)
		}
		if k.Get(systemd.GetPolicy().Effects) {
			t.Fatalf("%s=false did not switch the effect off", k.Key())
		}
	}
	if resp = command(t, "grid=maybe"); !strings.HasPrefix(resp, "ERR") {
		t.Fatalf("grid=maybe: %q, want ERR", resp)
	}

	// The policy snapshot round-trips every switch.
	snap := catalog.Snapshotter("systemd").SnapshotPolicy()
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
	def, ok := catalog.Describe("systemd")
	if !ok {
		t.Fatal("systemd not in the catalog")
	}
	opts := map[string]string{}
	for _, o := range def.Options {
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
	hints.Capability = panelcap.ColorFast // a panel whose style draws brackets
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
	hints.Capability = panelcap.ColorFast
	view := systemd.BuildView(hints)

	if len(view.Text.Rows) == 0 && len(view.Sprites) == 0 {
		t.Fatal("BuildView color-fast-240x240: no rows and no sprites")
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

func rowTexts(v style.ViewData) []string {
	out := make([]string, len(v.Text.Rows))
	for i, r := range v.Text.Rows {
		out[i] = r.Text
	}
	return out
}

func hasRowPrefix(v style.ViewData, prefix string) bool {
	for _, r := range v.Text.Rows {
		if strings.HasPrefix(r.Text, prefix) {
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
	if !hasRowPrefix(view, "[ ] ") {
		t.Fatalf("mono-fast-128x64 should show the ladder with pending markers, rows=%q", rowTexts(view))
	}
}

func TestBuildViewLargeColorHasWallpaperAndChrome(t *testing.T) {
	pendingProbes()
	systemd.SetPolicy(systemd.DefaultPolicy())

	hints := textlayout.DefaultTextHints(image.Rect(0, 0, 320, 240))
	hints.Capability = panelcap.ColorFast // DefaultTextHints is a mono panel
	view := systemd.BuildView(hints)
	if labels := spriteLabels(view.Sprites); !labels["greeble-brackets"] {
		t.Errorf("color-fast-320x240 missing the brackets; have %v", labels)
	}
	if !hasRowPrefix(view, "[ ] local-fs") {
		t.Errorf("color-fast-320x240 should show the full ladder, rows=%q", rowTexts(view))
	}
	// The floor is the framework's wallpaper, drawn by the renderer from the
	// mode's default, in the accent the view reports.
	if view.Decor == nil {
		t.Fatal("the view carries no resolved decorations")
	}
	if w := view.Decor.Wallpaper; w.Type != "grid-shimmer" || w.Color != decorations.Accent {
		t.Errorf("systemd wallpaper = %+v, want grid-shimmer in the accent", w)
	}
	if _, ok := view.Accent.Get(); !ok {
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
	hints.Capability = panelcap.ColorFast
	view := systemd.BuildView(hints)
	if !hasRowPrefix(view, "[ ] ") {
		t.Fatalf("color-fast-128x128 should show the ladder, rows=%q", rowTexts(view))
	}
}

func TestBuildViewTinyPanelShowsPipsOnly(t *testing.T) {
	pendingProbes()
	systemd.SetPolicy(systemd.DefaultPolicy())

	hints := textlayout.DefaultTextHints(image.Rect(0, 0, 13, 9))
	hints.Capability = panelcap.ColorFast
	view := systemd.BuildView(hints)
	if !spriteLabels(view.Sprites)["greeble-pips"] {
		t.Fatal("a 13x9 panel should show the stage pips")
	}
	for _, r := range view.Text.Rows {
		if r.Text != "" {
			t.Fatalf("a 13x9 panel has no room for text, rows=%q", rowTexts(view))
		}
	}
}

func TestBuildViewIsDeterministic(t *testing.T) {
	pendingProbes()
	hints := textlayout.DefaultTextHints(image.Rect(0, 0, 240, 240))
	systemd.SetPolicy(systemd.DefaultPolicy())
	a := systemd.BuildView(hints)
	b := systemd.BuildView(hints)
	if !reflect.DeepEqual(a.Text, b.Text) {
		t.Fatal("two builds of the same state laid out differently")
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
