package mqtt

import (
	"strings"
	"testing"

	"github.com/databeast/cyberhud/displaymodes/mqtt/content"
)

func TestConsolePasswordIsMaskedInResponses(t *testing.T) {
	t.Cleanup(resetState)

	resp := policy.Handle([]string{"username=bob", "password=hunter2"})
	if strings.Contains(resp, "hunter2") {
		t.Fatalf("set response leaks the password: %q", resp)
	}
	if got := GetPolicy(); got.Username != "bob" || got.Password != "hunter2" {
		t.Fatalf("policy = %+v, want the typed username and password stored", got)
	}

	if q := policy.Handle(nil); strings.Contains(q, "hunter2") || !strings.Contains(q, "password=********") {
		t.Fatalf("query response = %q, want the password masked", q)
	}

	if saved := policy.ToMap(GetPolicy()); saved["password"] != "hunter2" {
		t.Fatalf("saved password = %v, want the real value", saved["password"])
	}
}

func TestConsoleRejectsBadBrokerAndQoS(t *testing.T) {
	t.Cleanup(resetState)

	for _, arg := range []string{"broker=localhost:1883", "broker=http://h", "qos=3", "qos=-1"} {
		if resp := policy.Handle([]string{arg}); !strings.HasPrefix(resp, "ERR") {
			t.Errorf("%s: response %q, want an ERR", arg, resp)
		}
	}
	if got := GetPolicy(); got.Broker != "" || got.QoS != 0 {
		t.Fatalf("a rejected command changed the policy: %+v", got)
	}
}

func TestConsoleAcceptsTLSBroker(t *testing.T) {
	t.Cleanup(resetState)

	if resp := policy.Handle([]string{"broker=mqtts://broker.example.com:8883", "topic=#", "qos=1"}); !strings.HasPrefix(resp, "OK") {
		t.Fatalf("response %q, want OK", resp)
	}
	got := GetPolicy()
	if got.Broker != "mqtts://broker.example.com:8883" || got.Topic != "#" || got.QoS != 1 {
		t.Fatalf("policy = %+v", got)
	}
}

func TestClearSubcommandEmptiesFeed(t *testing.T) {
	t.Cleanup(resetState)

	content.PushMessage("hello")
	if len(content.SnapshotLines()) != 1 {
		t.Fatal("seed message missing")
	}
	policy.Handle([]string{"clear"})
	if n := len(content.SnapshotLines()); n != 0 {
		t.Fatalf("feed holds %d lines after clear", n)
	}
}

func TestEmptyText(t *testing.T) {
	for _, tc := range []struct {
		p    content.Policy
		want string
	}{
		{content.Policy{}, "no broker set"},
		{content.Policy{Broker: "mqtt://h:1883"}, "no topic set"},
		{content.Policy{Broker: "mqtt://h:1883", Topic: "#"}, "waiting for messages"},
	} {
		if got := emptyText(tc.p); got != tc.want {
			t.Errorf("emptyText(%+v) = %q, want %q", tc.p, got, tc.want)
		}
	}
}
