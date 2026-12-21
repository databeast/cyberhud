package cmdutil

import (
	"strings"
	"testing"
)

// boolValidator accepts true or false only; enough to exercise validation.
func boolValidator(v string) string {
	if v == "true" || v == "false" {
		return ""
	}
	return "must be true or false"
}

// allowedValidator accepts only the listed values.
func allowedValidator(allowed ...string) KeyValidator {
	return func(v string) string {
		for _, a := range allowed {
			if a == v {
				return ""
			}
		}
		return "must be one of [" + strings.Join(allowed, ", ") + "]"
	}
}

// withKeySet installs a universal key set for one test, storing values per verb.
func withKeySet(t *testing.T) map[string]string {
	t.Helper()
	prev := universalKeySets
	t.Cleanup(func() { universalKeySets = prev })
	universalKeySets = nil

	store := map[string]string{}
	RegisterKeySet(KeySet{
		Keys: func() []KeyDef {
			return []KeyDef{{Name: "frame", Validate: boolValidator}}
		},
		Get:   func(verb, key string) string { return store[verb+"/"+key] },
		Apply: func(verb, key, value string) { store[verb+"/"+key] = value },
	})
	return store
}

func TestUniversalKeysAppearOnEveryHandler(t *testing.T) {
	store := withKeySet(t)
	store["clock/frame"] = "true"

	h := &CmdHandler{Verb: "clock", Keys: []KeyDef{{Name: "style"}}, Get: func(string) string { return "x" }}
	if got := h.Handle(nil); got != "OK clock style=x frame=true" {
		t.Errorf("query = %q", got)
	}

	// A handler with no keys or callbacks of its own (a generated command).
	bare := &CmdHandler{Verb: "testwidgets"}
	if got := bare.Handle([]string{"frame=true"}); got != "OK testwidgets frame=true" {
		t.Errorf("bare handler = %q", got)
	}
	if store["testwidgets/frame"] != "true" {
		t.Error("universal value should be stored for the handler's verb")
	}
}

func TestUniversalAndModeKeysApplyAtomically(t *testing.T) {
	store := withKeySet(t)
	var applied []string
	h := &CmdHandler{
		Verb:  "clock",
		Keys:  []KeyDef{{Name: "style", Validate: allowedValidator("a", "b")}},
		Get:   func(string) string { return "" },
		Apply: func(k, v string) { applied = append(applied, k+"="+v) },
	}

	// One invalid value rejects the whole edit: nothing is applied.
	if resp := h.Handle([]string{"frame=true", "style=zzz"}); !strings.HasPrefix(resp, "ERR style") {
		t.Fatalf("want ERR for style, got %q", resp)
	}
	if len(applied) != 0 || store["clock/frame"] != "" {
		t.Fatalf("nothing should apply on error: applied=%v store=%v", applied, store)
	}
	if resp := h.Handle([]string{"FRAME=maybe"}); !strings.HasPrefix(resp, "ERR FRAME") {
		t.Fatalf("universal keys are validated too, got %q", resp)
	}

	// Both valid: both apply, each to its owner.
	if resp := h.Handle([]string{"frame=true", "style=a"}); strings.HasPrefix(resp, "ERR") {
		t.Fatalf("unexpected error %q", resp)
	}
	if store["clock/frame"] != "true" || len(applied) != 1 || applied[0] != "style=a" {
		t.Errorf("applied=%v store=%v", applied, store)
	}
}

func TestModeKeysCannotShadowUniversalKeys(t *testing.T) {
	store := withKeySet(t)
	modeApplied := false
	h := &CmdHandler{
		Verb:  "clock",
		Keys:  []KeyDef{{Name: "frame"}},
		Get:   func(string) string { return "" },
		Apply: func(string, string) { modeApplied = true },
	}
	h.Handle([]string{"frame=true"})
	if modeApplied || store["clock/frame"] != "true" {
		t.Error("a universal key must route to its owner, not the mode")
	}
}
