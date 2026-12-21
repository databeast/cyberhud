package inputbindings_test

import (
	"errors"
	"reflect"
	"slices"
	"testing"

	"github.com/databeast/cyberhud/display/action"
	"github.com/databeast/cyberhud/display/catalog"
	"github.com/databeast/cyberhud/hardware/input"
	"github.com/databeast/cyberhud/runtime/inputbindings"
)

const testMode = "bindtest"

func init() {
	catalog.Register(catalog.Definition{ID: testMode, Title: "Bind Test", Actions: []action.Def{{ID: "go", Label: "Go"}}})
}

var panelInputs = []input.Input{
	{ID: input.Up, Pin: "GPIO1"},
	{ID: input.Down, Pin: "GPIO2"},
	{ID: input.OK, Pin: "GPIO3"},
	{ID: input.But1, Pin: "GPIO4"},
}

func TestTargetTextRoundTrip(t *testing.T) {
	for _, tc := range []struct {
		text string
		want inputbindings.Target
	}{
		{"global:next", inputbindings.GlobalTarget(inputbindings.ActionNext)},
		{"global:switch:clock", inputbindings.GlobalTarget(inputbindings.SwitchAction("clock"))},
		{"bindtest:go", inputbindings.ModeTarget(testMode, "go")},
		{"active:go", inputbindings.ActiveTarget("go")},
		{"modeAction[3]", inputbindings.SlotTarget(3)},
	} {
		got, err := inputbindings.ParseTarget(tc.text)
		if err != nil {
			t.Fatalf("ParseTarget(%q): %v", tc.text, err)
		}
		if got != tc.want {
			t.Fatalf("ParseTarget(%q) = %+v, want %+v", tc.text, got, tc.want)
		}
		if got.String() != tc.text {
			t.Fatalf("%+v.String() = %q, want %q", got, got.String(), tc.text)
		}
	}
}

func TestParseTargetRejectsMalformedText(t *testing.T) {
	for _, text := range []string{"", "global:", "active:", "modeAction[-1]", "modeAction[x]", "nocolon", ":go", "mode:"} {
		if _, err := inputbindings.ParseTarget(text); err == nil {
			t.Errorf("ParseTarget(%q) accepted", text)
		}
	}
}

// part is the part a BindError names, or "" for another error.
func part(err error) string {
	var be *inputbindings.BindError
	if errors.As(err, &be) {
		return be.Part
	}
	return ""
}

func TestValidateNamesTheBadPart(t *testing.T) {
	ok := inputbindings.Key{Input: input.OK, Gesture: input.Press}
	for _, tc := range []struct {
		name string
		key  inputbindings.Key
		t    inputbindings.Target
		want string
	}{
		{"input the panel lacks", inputbindings.Key{Input: input.But4, Gesture: input.Press}, inputbindings.SlotTarget(0), inputbindings.PartInput},
		{"unknown gesture", inputbindings.Key{Input: input.OK, Gesture: "triple"}, inputbindings.SlotTarget(0), inputbindings.PartGesture},
		{"unknown global", ok, inputbindings.GlobalTarget("explode"), inputbindings.PartAction},
		{"switch to unknown mode", ok, inputbindings.GlobalTarget(inputbindings.SwitchAction("nosuchmode")), inputbindings.PartMode},
		{"unknown mode", ok, inputbindings.ModeTarget("nosuchmode", "go"), inputbindings.PartMode},
		{"unknown mode action", ok, inputbindings.ModeTarget(testMode, "stop"), inputbindings.PartAction},
		{"negative slot", ok, inputbindings.Target{Kind: inputbindings.Slot, Index: -1}, inputbindings.PartSlot},
		{"active action no mode has", ok, inputbindings.ActiveTarget("stop"), inputbindings.PartAction},
		{"no target", ok, inputbindings.Target{}, inputbindings.PartTarget},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := part(inputbindings.Validate(panelInputs, tc.key, tc.t)); got != tc.want {
				t.Fatalf("Validate part = %q, want %q", got, tc.want)
			}
		})
	}
	for _, valid := range []inputbindings.Target{
		inputbindings.GlobalTarget(inputbindings.ActionPause),
		inputbindings.GlobalTarget(inputbindings.SwitchAction(testMode)),
		inputbindings.ModeTarget(testMode, "go"),
		inputbindings.ActiveTarget("go"),
		inputbindings.SlotTarget(99), // resolved against whichever mode is active
	} {
		if err := inputbindings.Validate(panelInputs, ok, valid); err != nil {
			t.Errorf("Validate(%s) = %v", valid, err)
		}
	}
}

func TestBaselineSwitchesModesOnUpDownAndSlotsTheRest(t *testing.T) {
	got := inputbindings.Baseline(panelInputs)
	want := inputbindings.Table{
		{Input: input.Up, Gesture: input.Press}:   inputbindings.GlobalTarget(inputbindings.ActionPrev),
		{Input: input.Down, Gesture: input.Press}: inputbindings.GlobalTarget(inputbindings.ActionNext),
		{Input: input.OK, Gesture: input.Press}:   inputbindings.SlotTarget(0),
		{Input: input.But1, Gesture: input.Press}: inputbindings.SlotTarget(1),
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Baseline = %v, want %v", got, want)
	}
}

func TestBaselineWithoutUpDownSlotsEveryInput(t *testing.T) {
	got := inputbindings.Baseline([]input.Input{{ID: input.But1, Pin: "GPIO1"}, {ID: input.But2, Pin: "GPIO2"}})
	if got[inputbindings.Key{Input: input.But1, Gesture: input.Press}] != inputbindings.SlotTarget(0) ||
		got[inputbindings.Key{Input: input.But2, Gesture: input.Press}] != inputbindings.SlotTarget(1) || len(got) != 2 {
		t.Fatalf("Baseline = %v", got)
	}
}

func TestFromFileSkipsInvalidEntriesAndRoundTrips(t *testing.T) {
	ft := inputbindings.FileTable{
		"ok":   {"press": "modeAction[0]", "long": "global:pause"},
		"BUT1": {"press": "nosuchmode:go"},
		"BUT4": {"press": "global:next"},
	}
	table, errs := inputbindings.FromFile(panelInputs, ft)
	if len(errs) != 2 {
		t.Fatalf("errors = %v, want two (unknown mode, missing input)", errs)
	}
	want := inputbindings.Table{
		{Input: input.OK, Gesture: input.Press}:     inputbindings.SlotTarget(0),
		{Input: input.OK, Gesture: input.LongPress}: inputbindings.GlobalTarget(inputbindings.ActionPause),
	}
	if !reflect.DeepEqual(table, want) {
		t.Fatalf("FromFile = %v, want %v", table, want)
	}
	back, errs := inputbindings.FromFile(panelInputs, table.File())
	if len(errs) != 0 || !reflect.DeepEqual(back, table) {
		t.Fatalf("File round trip = %v (%v), want %v", back, errs, table)
	}
}

func TestStoreValidatesAndRearmsOnEveryChange(t *testing.T) {
	var armed []input.Armed
	s := inputbindings.NewStore("p", panelInputs, inputbindings.Baseline(panelInputs), func(a input.Armed) { armed = append(armed, a) })
	if len(armed) != 1 {
		t.Fatalf("arm calls after NewStore = %d, want 1", len(armed))
	}
	long := inputbindings.Key{Input: input.OK, Gesture: input.LongPress}
	if err := s.Set(long, inputbindings.GlobalTarget(inputbindings.ActionPause)); err != nil {
		t.Fatal(err)
	}
	if got := armed[len(armed)-1][input.OK]; !slices.Contains(got, input.LongPress) || !slices.Contains(got, input.Press) {
		t.Fatalf("armed OK after Set = %v, want press and long", got)
	}
	if err := s.Set(inputbindings.Key{Input: input.But4, Gesture: input.Press}, inputbindings.SlotTarget(0)); err == nil {
		t.Fatal("Set accepted an input the panel lacks")
	}
	if !s.Unset(long) || s.Unset(long) {
		t.Fatal("Unset should report the binding once")
	}
	if tg, ok := s.Lookup(input.Gesture{Input: input.Up, Kind: input.Press}); !ok || tg != inputbindings.GlobalTarget(inputbindings.ActionPrev) {
		t.Fatalf("Lookup(UP press) = %v, %v", tg, ok)
	}
	s.Replace(inputbindings.Table{})
	if len(s.Table()) != 0 || len(armed[len(armed)-1]) != 0 {
		t.Fatal("Replace with an empty table left bindings armed")
	}
}

func TestGlobalActionsIncludeASwitchPerMode(t *testing.T) {
	ids := map[action.ID]bool{}
	for _, d := range inputbindings.GlobalActions() {
		ids[d.ID] = true
	}
	for _, want := range []action.ID{inputbindings.ActionNext, inputbindings.ActionPrev, inputbindings.ActionPause, inputbindings.SwitchAction(testMode)} {
		if !ids[want] {
			t.Errorf("GlobalActions lacks %q", want)
		}
	}
}
