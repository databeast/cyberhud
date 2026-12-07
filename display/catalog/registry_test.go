package catalog_test

import (
	"encoding/json"
	"reflect"
	"strings"
	"sync"
	"testing"

	"github.com/databeast/cyberhud/display/catalog"
	"github.com/databeast/cyberhud/display/catalog/cmdutil"
)

// Tests share process-wide registries, so every ID used here carries a prefix
// no real mode uses and assertions filter on it.

func ownIDs(ids []string, prefix string) []string {
	var out []string
	for _, id := range ids {
		if strings.HasPrefix(id, prefix) {
			out = append(out, id)
		}
	}
	return out
}

func TestRegisterNormalizesAndDefaultsFields(t *testing.T) {
	catalog.Register(catalog.Definition{
		ID:       "  Cat-Norm-A \t",
		Title:    "  A Title ",
		Scope:    " scope ",
		Category: "  Data ",
		Summary:  "  summary\n",
	})
	catalog.Register(catalog.Definition{ID: "cat-norm-b"})

	a, ok := catalog.Describe("CAT-NORM-A")
	if !ok {
		t.Fatal("definition not found by a differently-cased ID")
	}
	want := catalog.Definition{ID: "cat-norm-a", Title: "A Title", Scope: "scope", Category: "Data", Summary: "summary"}
	if !reflect.DeepEqual(a, want) {
		t.Fatalf("stored %+v, want %+v", a, want)
	}

	b, _ := catalog.Describe(" cat-norm-b ")
	if b.Title != "CAT-NORM-B" {
		t.Errorf("default Title = %q, want the upper-cased ID", b.Title)
	}
	if b.Category != "General" {
		t.Errorf("default Category = %q, want General", b.Category)
	}
}

func TestRegisterIgnoresBlankIDAndReplacesSameID(t *testing.T) {
	before := len(catalog.Definitions())
	catalog.Register(catalog.Definition{ID: "   ", Title: "ghost"})
	catalog.Register(catalog.Definition{ID: "", Title: "ghost"})
	if got := len(catalog.Definitions()); got != before {
		t.Fatalf("a blank ID changed the registry size: %d -> %d", before, got)
	}

	catalog.Register(catalog.Definition{ID: "cat-replace", Title: "First"})
	catalog.Register(catalog.Definition{ID: "CAT-REPLACE", Title: "Second"})
	if d, _ := catalog.Describe("cat-replace"); d.Title != "Second" {
		t.Fatalf("Title = %q, want the later registration to win", d.Title)
	}
	if n := len(ownIDs(catalog.IDs(), "cat-replace")); n != 1 {
		t.Fatalf("%d entries for one ID", n)
	}
}

func TestDescribeUnknownMode(t *testing.T) {
	if _, ok := catalog.Describe("cat-never-registered"); ok {
		t.Fatal("unknown mode described")
	}
	if _, ok := catalog.Describe(""); ok {
		t.Fatal("empty mode described")
	}
}

func TestDefinitionsOrderByOrderThenID(t *testing.T) {
	for _, d := range []catalog.Definition{
		{ID: "cat-ord-c", Order: 1},
		{ID: "cat-ord-b", Order: 1},
		{ID: "cat-ord-z", Order: -5},
		{ID: "cat-ord-a", Order: 2},
	} {
		catalog.Register(d)
	}
	got := ownIDs(catalog.IDs(), "cat-ord-")
	if want := []string{"cat-ord-z", "cat-ord-b", "cat-ord-c", "cat-ord-a"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("order = %v, want %v", got, want)
	}

	var viaDefs []string
	for _, d := range catalog.Definitions() {
		if strings.HasPrefix(d.ID, "cat-ord-") {
			viaDefs = append(viaDefs, d.ID)
		}
	}
	if !reflect.DeepEqual(viaDefs, got) {
		t.Fatalf("Definitions order %v differs from IDs order %v", viaDefs, got)
	}
}

// Register copies the options it is given. The same isolation has to hold on
// the way out, or one caller editing a result corrupts what every later caller
// (and the web UI) sees.
func TestRegistryIsIsolatedFromCallersOnTheWayInAndOut(t *testing.T) {
	in := []catalog.OptionDefinition{{Key: "speed", Allowed: []string{"slow", "fast"}}, {Key: "mode"}}
	catalog.Register(catalog.Definition{ID: "cat-iso", Options: in})

	in[0].Key = "edited-after-register"
	in[0].Allowed[0] = "edited-after-register"

	d, _ := catalog.Describe("cat-iso")
	if d.Options[0].Key != "speed" || d.Options[0].Allowed[0] != "slow" {
		t.Fatalf("registry changed through the registrant's slices: %+v", d.Options[0])
	}

	d.Options[0].Key = "edited-via-describe"
	d.Options[0].Allowed[1] = "edited-via-describe"
	again, _ := catalog.Describe("cat-iso")
	if again.Options[0].Key != "speed" || again.Options[0].Allowed[1] != "fast" {
		t.Fatalf("registry changed through a Describe result: %+v", again.Options[0])
	}

	for _, def := range catalog.Definitions() {
		if def.ID == "cat-iso" {
			def.Options[1].Key = "edited-via-definitions"
		}
	}
	for _, def := range catalog.DescribeMany([]string{"cat-iso"}) {
		def.Options[1].Key = "edited-via-describe-many"
	}
	final, _ := catalog.Describe("cat-iso")
	if final.Options[1].Key != "mode" {
		t.Fatalf("registry changed through Definitions/DescribeMany: %+v", final.Options)
	}
}

func TestOptionNilVersusEmptyIsPreserved(t *testing.T) {
	catalog.Register(catalog.Definition{ID: "cat-nil-opts"})
	catalog.Register(catalog.Definition{ID: "cat-empty-allowed", Options: []catalog.OptionDefinition{{Key: "k", Allowed: []string{}}, {Key: "j"}}})

	if d, _ := catalog.Describe("cat-nil-opts"); d.Options != nil {
		t.Errorf("Options = %#v, want nil", d.Options)
	}
	d, _ := catalog.Describe("cat-empty-allowed")
	if d.Options[0].Allowed == nil || len(d.Options[0].Allowed) != 0 {
		t.Errorf("empty Allowed became %#v", d.Options[0].Allowed)
	}
	if d.Options[1].Allowed != nil {
		t.Errorf("nil Allowed became %#v", d.Options[1].Allowed)
	}
}

func TestDescribeManyKeepsOrderAndSynthesizesUnknownModes(t *testing.T) {
	catalog.Register(catalog.Definition{ID: "cat-many-known", Title: "Known", Scope: "built in"})

	got := catalog.DescribeMany([]string{"  CAT-MANY-UNKNOWN ", "", "   ", "cat-many-known", "cat-many-known"})
	if len(got) != 3 {
		t.Fatalf("%d results, want 3 (blank entries dropped, duplicates kept): %+v", len(got), got)
	}
	u := got[0]
	if u.ID != "cat-many-unknown" || u.Title != "CAT-MANY-UNKNOWN" || u.Scope != "display mode" || u.Category != "General" || u.Summary == "" {
		t.Errorf("synthesized definition = %+v", u)
	}
	if got[1].Title != "Known" || got[1].Scope != "built in" || got[2].ID != "cat-many-known" {
		t.Errorf("known definitions = %+v / %+v", got[1], got[2])
	}
	if out := catalog.DescribeMany(nil); out == nil || len(out) != 0 {
		t.Errorf("DescribeMany(nil) = %#v, want empty non-nil", out)
	}
}

func TestRegisterCommandNormalizesAndValidates(t *testing.T) {
	var got []string
	h := func(args []string) string { got = args; return "ok" }

	catalog.RegisterCommand(catalog.CommandDefinition{Verb: "  Cat-Verb-A ", Summary: " sum ", Usage: "\tusage ", Handle: h})
	catalog.RegisterCommand(catalog.CommandDefinition{Verb: "  ", Handle: h})
	catalog.RegisterCommand(catalog.CommandDefinition{Verb: "cat-verb-nohandler"})

	def, ok := catalog.Command("CAT-VERB-A")
	if !ok {
		t.Fatal("command not found by a differently-cased verb")
	}
	if def.Verb != "cat-verb-a" || def.Summary != "sum" || def.Usage != "usage" {
		t.Errorf("stored %+v", def)
	}
	if out := def.Handle([]string{"x", "y"}); out != "ok" || !reflect.DeepEqual(got, []string{"x", "y"}) {
		t.Errorf("handler not invoked with its arguments: %q %v", out, got)
	}
	if _, ok := catalog.Command("cat-verb-nohandler"); ok {
		t.Error("a command without a handler was registered")
	}
	if _, ok := catalog.Command(""); ok {
		t.Error("empty verb resolved")
	}
	if _, ok := catalog.Command("cat-verb-missing"); ok {
		t.Error("unknown verb resolved")
	}
}

func TestRegisterCommandReplacesAndCommandsAreSortedByVerb(t *testing.T) {
	first := func([]string) string { return "first" }
	second := func([]string) string { return "second" }
	for _, v := range []string{"cat-cmd-c", "cat-cmd-a", "cat-cmd-b"} {
		catalog.RegisterCommand(catalog.CommandDefinition{Verb: v, Handle: first})
	}
	catalog.RegisterCommand(catalog.CommandDefinition{Verb: "CAT-CMD-A", Handle: second})

	var verbs []string
	for _, c := range catalog.Commands() {
		if strings.HasPrefix(c.Verb, "cat-cmd-") {
			verbs = append(verbs, c.Verb)
		}
	}
	if !reflect.DeepEqual(verbs, []string{"cat-cmd-a", "cat-cmd-b", "cat-cmd-c"}) {
		t.Fatalf("Commands order = %v", verbs)
	}
	def, _ := catalog.Command("cat-cmd-a")
	if def.Handle(nil) != "second" {
		t.Error("re-registering a verb did not replace its handler")
	}
}

type mapSnapshotter struct {
	snap     map[string]interface{}
	restored map[string]interface{}
	err      error
}

func (m *mapSnapshotter) SnapshotPolicy() map[string]interface{} { return m.snap }
func (m *mapSnapshotter) RestorePolicy(d map[string]interface{}) error {
	m.restored = d
	return m.err
}

func TestSnapshotterRegistry(t *testing.T) {
	s := &mapSnapshotter{}
	catalog.RegisterSnapshotter("", s)
	catalog.RegisterSnapshotter("   ", s)
	catalog.RegisterSnapshotter("cat-snap-nil", nil)
	if catalog.Snapshotter("cat-snap-nil") != nil {
		t.Error("a nil snapshotter was registered")
	}
	if catalog.Snapshotter("") != nil {
		t.Error("a blank ID was registered")
	}

	catalog.RegisterSnapshotter("cat-snap-x", s)
	if catalog.Snapshotter("cat-snap-x") != catalog.PolicySnapshotter(s) {
		t.Fatal("registered snapshotter not returned")
	}
	if catalog.Snapshotter("cat-snap-missing") != nil {
		t.Error("unknown mode returned a snapshotter")
	}
}

// Register and Command ignore case and surrounding whitespace in the mode ID.
// A snapshotter registered as "Clock" must be found as "clock", otherwise the
// policy of that mode is silently never captured.
func TestSnapshotterLookupNormalizesLikeTheRestOfTheCatalog(t *testing.T) {
	s := &mapSnapshotter{}
	catalog.RegisterSnapshotter("  Cat-Snap-Case ", s)
	for _, id := range []string{"cat-snap-case", "CAT-SNAP-CASE", " cat-snap-case "} {
		if catalog.Snapshotter(id) != catalog.PolicySnapshotter(s) {
			t.Errorf("Snapshotter(%q) not found", id)
		}
	}
}

func TestStubSnapshotterAndBuiltInStubs(t *testing.T) {
	var stub catalog.StubSnapshotter
	if m := stub.SnapshotPolicy(); m == nil || len(m) != 0 {
		t.Errorf("stub snapshot = %#v, want an empty non-nil map", m)
	}
	if err := stub.RestorePolicy(map[string]interface{}{"a": 1}); err != nil {
		t.Errorf("stub restore: %v", err)
	}
	for _, id := range []string{"testpattern", "testfonts", "testicons", "testwidgets"} {
		if _, ok := catalog.Snapshotter(id).(catalog.StubSnapshotter); !ok {
			t.Errorf("%s has no stub snapshotter", id)
		}
	}
}

// withPolicyListener installs a recording OnPolicyChange and restores the
// previous one afterwards.
func withPolicyListener(t *testing.T) *[]policyEvent {
	t.Helper()
	var mu sync.Mutex
	var events []policyEvent
	prev := catalog.OnPolicyChange
	catalog.OnPolicyChange = func(id string, data json.RawMessage) {
		mu.Lock()
		defer mu.Unlock()
		events = append(events, policyEvent{id, string(data)})
	}
	t.Cleanup(func() { catalog.OnPolicyChange = prev })
	return &events
}

type policyEvent struct{ id, data string }

func TestAppliedPolicyIsForwardedAsJSONSnapshot(t *testing.T) {
	events := withPolicyListener(t)
	catalog.RegisterSnapshotter("cat-applied", &mapSnapshotter{snap: map[string]interface{}{"speed": 2, "name": "x"}})

	cmdutil.OnApplied("cat-applied")

	if len(*events) != 1 || (*events)[0].id != "cat-applied" {
		t.Fatalf("events = %+v", *events)
	}
	var back map[string]interface{}
	if err := json.Unmarshal([]byte((*events)[0].data), &back); err != nil {
		t.Fatalf("payload is not JSON: %v", err)
	}
	if back["speed"] != float64(2) || back["name"] != "x" {
		t.Fatalf("payload = %v", back)
	}
}

func TestAppliedPolicyIsDroppedWhenNothingCanBeSnapshotted(t *testing.T) {
	events := withPolicyListener(t)
	catalog.RegisterSnapshotter("cat-unmarshalable", &mapSnapshotter{snap: map[string]interface{}{"c": make(chan int)}})

	cmdutil.OnApplied("cat-no-snapshotter")
	cmdutil.OnApplied("cat-unmarshalable")

	if len(*events) != 0 {
		t.Fatalf("listener called for %+v", *events)
	}

	catalog.OnPolicyChange = nil
	catalog.RegisterSnapshotter("cat-nil-listener", &mapSnapshotter{snap: map[string]interface{}{}})
	cmdutil.OnApplied("cat-nil-listener") // no listener: must not panic
}

func TestBootAndDefaultPoliciesEdgeCases(t *testing.T) {
	boot := catalog.SystemdBootPolicy{}
	for _, idx := range []int{-1, 1, 2} {
		if got := boot.BootMode(idx); got != "" {
			t.Errorf("BootMode(%d) = %q", idx, got)
		}
	}
	if got := boot.BootMode(0); got != "systemd" {
		t.Errorf("BootMode(0) = %q", got)
	}

	p := catalog.StandardPolicy{}
	if got := p.ResolveDefault([]string{"clock", "dashboard", "menu"}, true); got != "menu" {
		t.Errorf("input enabled = %q, want menu even when it is not first", got)
	}
	if got := p.ResolveDefault([]string{"clock", "dashboard", "menu"}, false); got != "dashboard" {
		t.Errorf("input disabled = %q, want dashboard", got)
	}
	if got := p.ResolveDefault([]string{"clock", "menu"}, false); got != "clock" {
		t.Errorf("no dashboard = %q, want the first mode", got)
	}
}
