package qrcode

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/databeast/cyberhud/display/modes/qrcode/source"
)

func reset(t *testing.T) {
	t.Helper()
	SetPolicy(source.DefaultPolicy())
	t.Cleanup(func() { SetPolicy(source.DefaultPolicy()) })
}

func TestAddListRemove(t *testing.T) {
	reset(t)
	if got := HandleCommand([]string{"add", "wifi", "label=Guest", "WiFi", "ssid=Guest", "Net", "password=pw"}); got != "OK qrcode codes=1" {
		t.Fatalf("add = %q", got)
	}
	codes := GetPolicy().Codes
	if codes[0].Label != "Guest WiFi" || codes[0].Fields["ssid"] != "Guest Net" {
		t.Fatalf("multi-word values not joined: %+v", codes[0])
	}
	if got := HandleCommand([]string{"add", "url", "label=Site", "url=example.com"}); got != "OK qrcode codes=2" {
		t.Fatalf("add = %q", got)
	}
	if got := HandleCommand([]string{"list"}); !strings.Contains(got, "[1] Guest WiFi (wifi) [2] Site (url)") {
		t.Fatalf("list = %q", got)
	}
	if got := HandleCommand([]string{"remove", "guest", "wifi"}); got != "OK qrcode codes=1" {
		t.Fatalf("remove by label = %q", got)
	}
	if got := HandleCommand([]string{"remove", "1"}); got != "OK qrcode codes=0" {
		t.Fatalf("remove by number = %q", got)
	}
}

func TestAddRejects(t *testing.T) {
	reset(t)
	for _, args := range [][]string{
		{"add", "wifi", "label=x"},                       // missing ssid
		{"add", "bogus", "label=x"},                      // unknown kind
		{"add", "text", "text=hi"},                       // no label
		{"add", "text", "label=caf\u00e9", "text=hi"},    // non-ASCII label
		{"add", "url", "label=x", "url=https://"},        // payload does not build
		{"add", "text", "label=x", "text=hi", "nope=1"},  // unknown field
	} {
		if got := HandleCommand(args); !strings.HasPrefix(got, "ERR") {
			t.Errorf("%v = %q, want ERR", args, got)
		}
	}
	if n := len(GetPolicy().Codes); n != 0 {
		t.Fatalf("rejected adds left %d codes", n)
	}
}

func TestOptions(t *testing.T) {
	reset(t)
	if got := HandleCommand([]string{"dwell_ms=500"}); !strings.HasPrefix(got, "ERR") {
		t.Fatalf("dwell below minimum accepted: %q", got)
	}
	if got := HandleCommand([]string{"dwell_ms=5000", "ec_level=high"}); !strings.HasPrefix(got, "OK") {
		t.Fatalf("options = %q", got)
	}
	if p := GetPolicy(); p.Dwell.Milliseconds() != 5000 || p.ECLevel != source.ECHigh {
		t.Fatalf("policy = %+v", p)
	}
}

func TestPolicyPersistsThroughJSON(t *testing.T) {
	reset(t)
	HandleCommand([]string{"add", "host-url", "label=Web", "UI", "port=8080"})
	HandleCommand([]string{"dwell_ms=4000"})
	data, err := json.Marshal(qrSnapshotter{}.SnapshotPolicy())
	if err != nil {
		t.Fatal(err)
	}
	SetPolicy(source.DefaultPolicy())

	var parsed map[string]interface{}
	if err := json.Unmarshal(data, &parsed); err != nil {
		t.Fatal(err)
	}
	if err := RestorePolicyForTest(parsed); err != nil {
		t.Fatal(err)
	}
	p := GetPolicy()
	if len(p.Codes) != 1 || p.Codes[0].Label != "Web UI" || p.Codes[0].Fields["port"] != "8080" || p.Dwell.Milliseconds() != 4000 {
		t.Fatalf("restored policy = %+v", p)
	}
}
