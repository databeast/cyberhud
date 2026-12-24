package source

import "github.com/databeast/cyberhud/display/catalog/policykit"

// Policy is the load mode's configuration. The mode has no options: what it
// shows follows the processes and the panel.
type Policy struct{}

// DefaultPolicy returns the default load policy.
func DefaultPolicy() Policy {
	return Policy{}
}

// Keys is the policy's declaration: none.
var Keys []policykit.Key[Policy]
