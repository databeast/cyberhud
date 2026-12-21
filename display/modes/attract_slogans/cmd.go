package attract_slogans

import (
	"github.com/databeast/cyberhud/display/catalog"
	"github.com/databeast/cyberhud/display/catalog/policykit"
	"github.com/databeast/cyberhud/display/modes/attract_slogans/source"
)

// policy is the slogans mode's live policy. Every change reloads the slogan
// file, so editing the file and setting it again picks up the edit.
var policy = policykit.New(policykit.Spec[source.Policy]{
	Verb:     modeID,
	Default:  source.DefaultPolicy,
	Keys:     source.Keys,
	OnChange: func(_, next source.Policy) { fileState.load(next.File) },
})

// slogansSnapshotter is the policy's snapshotter, with restore reporting a
// slogan file that failed to load.
type slogansSnapshotter struct{}

func (slogansSnapshotter) SnapshotPolicy() map[string]any {
	return policy.Snapshotter().SnapshotPolicy()
}

func (slogansSnapshotter) RestorePolicy(data map[string]any) error {
	policy.Restore(data)
	return fileState.err()
}

// registerCommand publishes the command and the snapshotter. It is
// policy.Register with the snapshotter above in place of the plain one.
func registerCommand() {
	catalog.RegisterCommand(catalog.CommandDefinition{
		Verb:       modeID,
		Summary:    "Query or set slogans display options.",
		Usage:      policy.Usage(),
		Handle:     policy.Handle,
		HandleWith: policy.HandleWith,
	})
	catalog.RegisterSnapshotter(modeID, slogansSnapshotter{})
}
