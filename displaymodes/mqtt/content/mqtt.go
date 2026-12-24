// Package content is the data side of the MQTT display mode: the policy, the
// receiver that connects to a broker and subscribes to a topic filter, and the
// buffer of incoming messages, with optional JSON field filtering. The parent
// package mqtt draws them.
package content

import (
	"fmt"
	"net/url"
	"strings"
	"sync"

	"github.com/databeast/cyberhud/display/catalog/policykit"
	"github.com/databeast/cyberhud/display/feedkit"
)

// Limits on the free-text keys, in bytes.
const (
	maxBroker   = 256
	maxTopic    = 256
	maxUsername = 256
	maxPassword = 256
	maxClientID = 128
)

// maskedPassword is what the console shows for a password that is set.
const maskedPassword = "********"

// Policy captures all runtime-configurable parameters for the MQTT display mode.
type Policy struct {
	Broker     string // Broker URL; the scheme picks the transport, e.g. "mqtt://localhost:1883" or "mqtts://host:8883" (TLS)
	Topic      string // Topic filter to subscribe to; "#" is every topic
	QoS        int    // Subscription QoS [0, 2]
	Username   string // Optional broker username
	Password   string // Optional broker password
	ClientID   string // Optional client ID; empty lets the broker assign one
	MaxLines   int    // Ring buffer capacity [1, 1000]
	JSONFields string // Comma-separated field names for JSON extraction
}

// DefaultPolicy returns baseline MQTT mode behavior. The mode makes no
// connection until a broker and a topic are set.
func DefaultPolicy() Policy {
	return Policy{
		QoS:      0,
		MaxLines: 24,
	}
}

// brokerSchemes are the URL schemes a broker address may use. mqtts, ssl, tls
// and wss are encrypted.
var brokerSchemes = map[string]bool{
	"mqtt": true, "tcp": true, "mqtts": true, "ssl": true, "tls": true, "ws": true, "wss": true,
}

// validateBroker returns the ERR reason for a bad broker URL, or "". An empty
// broker is valid: it turns the mode idle.
func validateBroker(s string) string {
	if s == "" {
		return ""
	}
	if len(s) > maxBroker {
		return fmt.Sprintf("must be at most %d characters", maxBroker)
	}
	u, err := url.Parse(s)
	if err != nil || u.Host == "" || u.Hostname() == "" {
		return "must be a URL like mqtt://host:1883 or mqtts://host:8883"
	}
	if !brokerSchemes[strings.ToLower(u.Scheme)] {
		return "scheme must be one of mqtt, tcp, mqtts, ssl, tls, ws, wss"
	}
	if u.User != nil {
		return "set credentials with the username and password keys, not in the URL"
	}
	return ""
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

// brokerCodec is the broker URL.
func brokerCodec() policykit.Codec[string] {
	c := policykit.String(validateBroker)
	c.Usage = "url"
	c.Normalize = func(v, _ string) string {
		v = strings.TrimSpace(v)
		if validateBroker(v) != "" {
			return ""
		}
		return v
	}
	return c
}

// passwordCodec is the broker password. The console shows it masked; the saved
// policy holds it as typed.
func passwordCodec() policykit.Codec[string] {
	c := text("password", maxPassword)
	c.Format = func(s string) string {
		if s == "" {
			return ""
		}
		return maskedPassword
	}
	return c
}

// maxLinesCodec is max_lines: at least 1; stored values are clamped to the
// buffer's range.
func maxLinesCodec() policykit.Codec[int] {
	c := policykit.IntMin(feedkit.MinLines)
	c.Normalize = func(v, _ int) int { return feedkit.ClampMaxLines(v) }
	return c
}

// Keys is the policy's declaration.
var Keys = []policykit.Key[Policy]{
	policykit.Field("broker", brokerCodec(), func(p *Policy) *string { return &p.Broker },
		"MQTT broker URL (e.g. mqtt://localhost:1883). Use mqtts:// for TLS."),
	policykit.Field("topic", text("topic", maxTopic), func(p *Policy) *string { return &p.Topic },
		"Topic filter to subscribe to; # matches every topic, + one level."),
	policykit.Field("qos", policykit.Int(0, 2), func(p *Policy) *int { return &p.QoS },
		"Subscription QoS level."),
	policykit.Field("username", text("user", maxUsername), func(p *Policy) *string { return &p.Username },
		"Broker username (optional)."),
	policykit.Field("password", passwordCodec(), func(p *Policy) *string { return &p.Password },
		"Broker password (optional); shown masked."),
	policykit.Field("client_id", text("id", maxClientID), func(p *Policy) *string { return &p.ClientID },
		"MQTT client ID; empty lets the broker assign one."),
	policykit.Field("max_lines", maxLinesCodec(), func(p *Policy) *int { return &p.MaxLines },
		"Ring buffer capacity (message lines to retain)."),
	policykit.Field("json_fields", text("fields", 0), func(p *Policy) *string { return &p.JSONFields },
		"Comma-separated JSON field names to extract and display."),
}

// policyState holds the receiver's copy of the policy. The mode owns the
// policy and hands every normalized change to SetPolicy.
var policyState = struct {
	sync.RWMutex
	policy Policy
}{
	policy: DefaultPolicy(),
}

// GetPolicy returns the current MQTT policy (thread-safe read under RWMutex).
func GetPolicy() Policy {
	policyState.RLock()
	defer policyState.RUnlock()
	return policyState.policy
}

// SetPolicy applies a policy, which the mode has already normalized. If a
// connection-relevant field changes while the receiver is active, the receiver
// is restarted with the new policy.
func SetPolicy(newPolicy Policy) {
	policyState.Lock()
	oldPolicy := policyState.policy
	policyState.policy = newPolicy
	policyState.Unlock()
	msgBuffer.SetMaxLines(newPolicy.MaxLines)

	if defaultReceiver.Active() && connectionFieldsChanged(oldPolicy, newPolicy) {
		defaultReceiver.Stop()
		startReceiver(newPolicy, msgBuffer)
	}
}

// connectionFieldsChanged reports whether any field the connection is made
// from differs between old and new. The buffer size and the JSON fields are
// read live and need no reconnection.
func connectionFieldsChanged(old, next Policy) bool {
	return old.Broker != next.Broker ||
		old.Topic != next.Topic ||
		old.QoS != next.QoS ||
		old.Username != next.Username ||
		old.Password != next.Password ||
		old.ClientID != next.ClientID
}
