package baseline

import (
	"encoding/json"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/databeast/cyberhud/display/border"
	"github.com/databeast/cyberhud/display/catalog"
	"github.com/databeast/cyberhud/display/modeid"
	"github.com/databeast/cyberhud/display/wallpaper"
	"github.com/databeast/cyberhud/internal/golden"
)

// policyGolden is everything a user can observe about one mode's policy
// through the console and the saved-policy store.
type policyGolden struct {
	Verb      string
	Summary   string
	Usage     string
	Query     string
	Options   []catalog.OptionDefinition
	Defaults  map[string]any
	RoundTrip bool // Snapshot -> Restore -> Snapshot gives the same map
	Inputs    []policyInput
}

// policyInput is one key=value edit sent to the mode's command, the response,
// and the saved policy right after it.
type policyInput struct {
	Args     []string
	Response string
	After    map[string]any
}

// bogusValue is a value no option accepts as meaningful.
const bogusValue = "__bogus__"

// TestPolicyGoldens records, for every mode command, the query output, the
// published options, the usage line, the default saved policy, and the
// response to a valid, an invalid and an unknown key=value edit. It guards the
// policy kit migration (Requirements 38, 43, 44).
func TestPolicyGoldens(t *testing.T) {
	for _, cmd := range catalog.Commands() {
		cmd := cmd
		t.Run(cmd.Verb, func(t *testing.T) {
			snap := catalog.Snapshotter(cmd.Verb)
			var defaults map[string]any
			if snap != nil {
				defaults = normalizeJSON(t, snap.SnapshotPolicy())
			}
			reset := func() {
				if snap != nil {
					_ = snap.RestorePolicy(cloneMap(defaults))
				}
				border.Decoration.Clear(modeid.ID(cmd.Verb))
				wallpaper.Decoration.Clear(modeid.ID(cmd.Verb))
			}
			t.Cleanup(reset)

			g := policyGolden{
				Verb:     cmd.Verb,
				Summary:  cmd.Summary,
				Usage:    cmd.Usage,
				Query:    cmd.Handle(nil),
				Defaults: defaults,
			}
			if def, ok := catalog.Describe(cmd.Verb); ok {
				g.Options = def.Options
			}

			if snap != nil {
				_ = snap.RestorePolicy(cloneMap(defaults))
				again := normalizeJSON(t, snap.SnapshotPolicy())
				g.RoundTrip = reflect.DeepEqual(defaults, again)
			}

			var edits [][]string
			for _, opt := range g.Options {
				edits = append(edits,
					[]string{opt.Key + "=" + opt.Default},
					[]string{opt.Key + "=" + bogusValue},
				)
			}
			edits = append(edits, []string{"__no_such_key__=1"})

			for _, args := range edits {
				reset()
				in := policyInput{Args: args, Response: cmd.Handle(args)}
				if snap != nil {
					in.After = normalizeJSON(t, snap.SnapshotPolicy())
				}
				g.Inputs = append(g.Inputs, in)
			}

			golden.AssertJSON(t, filepath.Join("testdata", "policy", cmd.Verb+".json"), g)
		})
	}
}

// normalizeJSON round-trips v through JSON so values compare the way they are
// saved: numbers become float64 and typed strings become plain strings.
func normalizeJSON(t *testing.T, v map[string]any) map[string]any {
	t.Helper()
	if v == nil {
		return nil
	}
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("marshal policy: %v", err)
	}
	var out map[string]any
	if err := json.Unmarshal(b, &out); err != nil {
		t.Fatalf("unmarshal policy: %v", err)
	}
	return out
}

func cloneMap(m map[string]any) map[string]any {
	if m == nil {
		return nil
	}
	out := make(map[string]any, len(m))
	for k, v := range m {
		out[k] = v
	}
	return out
}
