package catalog

import (
	"errors"
	"strings"
	"testing"

	"github.com/databeast/cyberhud/display/catalog/cmdutil"
)

type fakeSnapshotter struct {
	restored map[string]interface{}
}

func (f *fakeSnapshotter) SnapshotPolicy() map[string]interface{} {
	return map[string]interface{}{"style": "x"}
}

func (f *fakeSnapshotter) RestorePolicy(data map[string]interface{}) error {
	f.restored = data
	return nil
}

// withExtension installs a policy extension owning keys prefixed "ext_".
func withExtension(t *testing.T) map[string]interface{} {
	t.Helper()
	extensionsMu.Lock()
	prev := extensions
	extensions = nil
	extensionsMu.Unlock()
	t.Cleanup(func() {
		extensionsMu.Lock()
		extensions = prev
		extensionsMu.Unlock()
	})

	restored := map[string]interface{}{}
	RegisterPolicyExtension(PolicyExtension{
		Group: "Ext",
		Options: func() []OptionDefinition {
			return []OptionDefinition{{Key: "ext_on", Type: "bool", Default: "auto"}}
		},
		Snapshot: func(string) map[string]interface{} { return map[string]interface{}{"ext_on": true} },
		Restore: func(_ string, data map[string]interface{}) (map[string]interface{}, error) {
			rest := map[string]interface{}{}
			for k, v := range data {
				if strings.HasPrefix(k, "ext_") {
					restored[k] = v
					continue
				}
				rest[k] = v
			}
			return rest, errors.New("ext: one bad value")
		},
	})
	return restored
}

func TestExtensionFoldsIntoOptionsSnapshotAndRestore(t *testing.T) {
	restored := withExtension(t)
	Register(Definition{ID: "ext-test-mode", Options: []OptionDefinition{{Key: "style"}}})
	inner := &fakeSnapshotter{}
	RegisterSnapshotter("ext-test-mode", inner)

	d, _ := Describe("ext-test-mode")
	if len(d.Options) != 2 || d.Options[1].Key != "ext_on" {
		t.Errorf("options should end with the extension's: %+v", d.Options)
	}
	if len(d.Options) == 2 && (d.Options[0].Group != "" || d.Options[1].Group != "Ext") {
		t.Errorf("groups = %q, %q; want the mode's own ungrouped and the extension's in its group", d.Options[0].Group, d.Options[1].Group)
	}

	snap := Snapshotter("ext-test-mode")
	got := snap.SnapshotPolicy()
	if got["style"] != "x" || got["ext_on"] != true {
		t.Errorf("snapshot should merge both: %v", got)
	}

	err := snap.RestorePolicy(map[string]interface{}{"style": "y", "ext_on": false})
	if err == nil {
		t.Error("an extension's restore error should be reported")
	}
	if _, leaked := inner.restored["ext_on"]; leaked || inner.restored["style"] != "y" {
		t.Errorf("mode restore should get only its own keys: %v", inner.restored)
	}
	if restored["ext_on"] != false {
		t.Errorf("extension should get its keys: %v", restored)
	}
}

func TestDefinedModeWithoutSnapshotterGetsOneForExtensions(t *testing.T) {
	withExtension(t)
	Register(Definition{ID: "ext-test-bare"})
	snap := Snapshotter("ext-test-bare")
	if snap == nil || snap.SnapshotPolicy()["ext_on"] != true {
		t.Fatal("a defined mode should snapshot the extension values")
	}
	if Snapshotter("ext-test-unknown-mode") != nil {
		t.Error("an unknown mode has no snapshotter")
	}
}

// With universal keys registered (the border package does so), a mode without
// a command gets a generated one; that path is covered end to end in
// display/modes/tests. Here no key set is registered, so none is generated.
func TestNoGeneratedCommandWithoutUniversalKeys(t *testing.T) {
	if len(cmdutil.UniversalKeys()) != 0 {
		t.Skip("a universal key set is registered in this binary")
	}
	Register(Definition{ID: "ext-test-nocmd"})
	if _, ok := Command("ext-test-nocmd"); ok {
		t.Error("with no universal keys there is nothing to generate a command for")
	}
}
