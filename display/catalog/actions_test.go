package catalog

import (
	"strings"
	"testing"

	"github.com/databeast/cyberhud/display/action"
)

func TestValidateActionsRejectsBadLists(t *testing.T) {
	for _, tc := range []struct {
		name string
		defs []action.Def
		want string
	}{
		{"empty id", []action.Def{{Label: "x"}}, "empty ID"},
		{"empty label", []action.Def{{ID: "go"}}, "empty label"},
		{"colon in id", []action.Def{{ID: "a:b", Label: "x"}}, "must not contain"},
		{"bracket in id", []action.Def{{ID: "a[0]", Label: "x"}}, "must not contain"},
		{"duplicate id", []action.Def{{ID: "go", Label: "x"}, {ID: "go", Label: "y"}}, "used twice"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := validateActions(tc.defs)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("validateActions = %v, want an error containing %q", err, tc.want)
			}
		})
	}
	if err := validateActions([]action.Def{{ID: "next_style", Label: "Next style"}, {ID: "clear", Label: "Clear"}}); err != nil {
		t.Fatalf("valid list rejected: %v", err)
	}
}

func TestRegisterPanicsOnABadActionList(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("Register accepted a duplicate action ID")
		}
	}()
	Register(Definition{ID: "badactions-test", Actions: []action.Def{{ID: "go", Label: "a"}, {ID: "go", Label: "b"}}})
}

func TestRegisterPanicsWhenASharedActionIDHasAnotherLabel(t *testing.T) {
	Register(Definition{ID: "labels-a-test", Actions: []action.Def{{ID: "labels_shared", Label: "Shared"}}})
	// Re-registering the same mode with a new label replaces it: no conflict.
	Register(Definition{ID: "labels-a-test", Actions: []action.Def{{ID: "labels_shared", Label: "Shared"}}})
	defer func() {
		if recover() == nil {
			t.Fatal("Register accepted a second label for a shared action ID")
		}
	}()
	Register(Definition{ID: "labels-b-test", Actions: []action.Def{{ID: "labels_shared", Label: "Different"}}})
}

func TestAllActionsListsEachIDOnce(t *testing.T) {
	Register(Definition{ID: "all-a-test", Actions: []action.Def{{ID: "all_one", Label: "One"}, {ID: "all_two", Label: "Two"}}})
	Register(Definition{ID: "all-b-test", Actions: []action.Def{{ID: "all_two", Label: "Two"}}})
	count := map[action.ID]int{}
	for _, d := range AllActions() {
		count[d.ID]++
	}
	if count["all_one"] != 1 || count["all_two"] != 1 {
		t.Fatalf("AllActions counts = %v, want each ID once", count)
	}
}

func TestSharedActionsListsOnlyActionsTwoModesOffer(t *testing.T) {
	Register(Definition{ID: "shared-a-test", Actions: []action.Def{{ID: "shared_both", Label: "Both"}, {ID: "shared_a_only", Label: "A only"}}})
	Register(Definition{ID: "shared-b-test", Actions: []action.Def{{ID: "shared_both", Label: "Both"}}})
	ids := map[action.ID]int{}
	for _, d := range SharedActions() {
		ids[d.ID]++
	}
	if ids["shared_both"] != 1 {
		t.Errorf("shared_both listed %d times, want once", ids["shared_both"])
	}
	if ids["shared_a_only"] != 0 {
		t.Error("an action only one mode offers is listed as shared")
	}
}

func TestActionsReturnsACopyInOrder(t *testing.T) {
	Register(Definition{ID: "actions-test", Actions: []action.Def{{ID: "first", Label: "First"}, {ID: "second", Label: "Second"}}})
	got := Actions("Actions-Test")
	if len(got) != 2 || got[0].ID != "first" || got[1].ID != "second" {
		t.Fatalf("Actions = %+v", got)
	}
	got[0].ID = "changed"
	if Actions("actions-test")[0].ID != "first" {
		t.Fatal("Actions handed out the registry's own slice")
	}
	if Actions("no-such-mode") != nil {
		t.Fatal("Actions of an unknown mode is not nil")
	}
}
