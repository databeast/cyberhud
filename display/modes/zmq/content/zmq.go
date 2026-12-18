// Package zmq implements the ZMQ display mode for cyberHUD.
// It connects to a ZeroMQ socket (SUB or PULL) and renders incoming
// messages on TFT panels, supporting optional JSON field filtering.
package content

import (
	"strings"
	"sync"

	"github.com/databeast/cyberhud/display/catalog/policykit"
)

// SocketType is the ZMQ socket kind.
type SocketType string

const (
	SocketSub  SocketType = "sub"
	SocketPull SocketType = "pull"
)

// maxEndpoint is the longest endpoint kept.
const maxEndpoint = 256

// Policy captures all runtime-configurable parameters for the ZMQ display mode.
type Policy struct {
	Endpoint   string     // ZMQ connection string, e.g. "tcp://localhost:5556" (max 256 chars)
	SocketType SocketType // SocketSub or SocketPull
	Topic      string     // SUB topic filter (ignored for PULL)
	MaxLines   int        // Ring buffer capacity [1, 1000]
	Font       string     // Font ID or "auto"
	JSONFields string     // Comma-separated field names for JSON extraction
}

// DefaultPolicy returns baseline ZMQ mode behavior with sensible defaults.
func DefaultPolicy() Policy {
	return Policy{
		Endpoint:   "",
		SocketType: SocketSub,
		Topic:      "",
		MaxLines:   24,
		Font:       "auto",
		JSONFields: "",
	}
}

// text is free text with surrounding space dropped, at most limit bytes
// (0 for no limit).
func text(usage string, limit int) policykit.Codec[string] {
	c := policykit.String(nil)
	c.Usage = usage
	c.Normalize = func(v, _ string) string {
		v = strings.TrimSpace(v)
		if limit > 0 && len(v) > limit {
			v = v[:limit]
		}
		return v
	}
	return c
}

// maxLinesCodec is max_lines: at least 1; stored values are clamped to 1..1000.
func maxLinesCodec() policykit.Codec[int] {
	c := policykit.IntMin(1)
	c.Normalize = func(v, _ int) int { return min(max(v, 1), 1000) }
	return c
}

// Keys is the policy's declaration.
var Keys = []policykit.Key[Policy]{
	policykit.Field("endpoint", text("endpoint", maxEndpoint), func(p *Policy) *string { return &p.Endpoint },
		"ZMQ connection endpoint (e.g. tcp://localhost:5556)."),
	policykit.Field("socket_type", policykit.Enum(SocketSub, SocketPull), func(p *Policy) *SocketType { return &p.SocketType },
		"ZMQ socket type."),
	policykit.Field("topic", text("topic", 0), func(p *Policy) *string { return &p.Topic },
		"SUB topic filter (ignored for PULL)."),
	policykit.Field("max_lines", maxLinesCodec(), func(p *Policy) *int { return &p.MaxLines },
		"Ring buffer capacity (message lines to retain)."),
	policykit.Field("json_fields", text("fields", 0), func(p *Policy) *string { return &p.JSONFields },
		"Comma-separated JSON field names to extract and display."),
	policykit.Field("font", policykit.Font(), func(p *Policy) *string { return &p.Font },
		"Font selection (auto or a registered font ID)."),
}

// policyState holds the receiver's copy of the policy. The mode owns the
// policy and hands every normalized change to SetPolicy.
var policyState = struct {
	sync.RWMutex
	policy Policy
}{
	policy: DefaultPolicy(),
}

// GetPolicy returns the current ZMQ policy (thread-safe read under RWMutex).
func GetPolicy() Policy {
	policyState.RLock()
	defer policyState.RUnlock()
	return policyState.policy
}

// SetPolicy applies a policy, which the mode has already normalized. If
// connection-relevant fields (Endpoint, SocketType, Topic) change while the
// receiver is active, the receiver is deactivated and reactivated with the new policy.
func SetPolicy(newPolicy Policy) {
	policyState.Lock()
	oldPolicy := policyState.policy
	policyState.policy = newPolicy
	policyState.Unlock()
	msgBuffer.SetMaxLines(newPolicy.MaxLines)

	// Detect connection-relevant changes and trigger reconnection if needed.
	if defaultReceiver.IsActive() && connectionFieldsChanged(oldPolicy, newPolicy) {
		defaultReceiver.Deactivate()
		defaultReceiver.Activate(newPolicy, msgBuffer)
	}
}

// connectionFieldsChanged reports whether any connection-relevant policy fields
// (Endpoint, SocketType, Topic) differ between old and new. Both policies should
// already be normalized before comparison.
func connectionFieldsChanged(old, new Policy) bool {
	return old.Endpoint != new.Endpoint ||
		old.SocketType != new.SocketType ||
		old.Topic != new.Topic
}
