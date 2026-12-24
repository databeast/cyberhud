package content

import (
	"strings"
	"testing"
)

func TestBrokerCodecParse(t *testing.T) {
	c := brokerCodec()
	for _, tc := range []struct {
		in      string
		wantErr bool
	}{
		// An empty broker unsets it.
		{"", false},
		{"mqtt://localhost:1883", false},
		{"tcp://10.0.0.5:1883", false},
		{"mqtts://broker.example.com:8883", false},
		{"ssl://broker.example.com:8883", false},
		{"wss://broker.example.com/mqtt", false},
		{"MQTTS://Broker.Example.com:8883", false},
		// Credentials have their own keys.
		{"mqtt://user:pw@localhost:1883", true},
		// No scheme: parses as scheme "localhost".
		{"localhost:1883", true},
		// Not an MQTT transport.
		{"http://localhost:1883", true},
		// No host.
		{"mqtt://", true},
		{"mqtt://:1883", true},
		{"not a url", true},
		{"mqtt://" + strings.Repeat("a", maxBroker), true},
	} {
		_, err := c.Parse(tc.in)
		if (err != nil) != tc.wantErr {
			t.Errorf("Parse(%q) error = %v, wantErr %v", tc.in, err, tc.wantErr)
		}
	}
}

func TestBrokerCodecNormalizeDropsInvalidStoredValue(t *testing.T) {
	c := brokerCodec()
	if got := c.Normalize("  mqtts://h:8883 ", ""); got != "mqtts://h:8883" {
		t.Errorf("Normalize(valid) = %q", got)
	}
	if got := c.Normalize("garbage", ""); got != "" {
		t.Errorf("Normalize(invalid) = %q, want empty", got)
	}
}

func TestPasswordCodecMasksConsoleTextButKeepsSavedValue(t *testing.T) {
	c := passwordCodec()
	if got := c.Format("hunter2"); got != maskedPassword {
		t.Errorf("Format(set) = %q, want %q", got, maskedPassword)
	}
	if got := c.Format(""); got != "" {
		t.Errorf("Format(unset) = %q, want empty", got)
	}
	if got := c.Encode("hunter2"); got != "hunter2" {
		t.Errorf("Encode = %v, want the real password", got)
	}
	if got, ok := c.Decode("hunter2"); !ok || got != "hunter2" {
		t.Errorf("Decode = %q, %v", got, ok)
	}
}

func TestMaxLinesCodecClampsToBufferRange(t *testing.T) {
	c := maxLinesCodec()
	if _, err := c.Parse("0"); err == nil {
		t.Error("Parse(0) accepted")
	}
	if got := c.Normalize(5000, 24); got != 1000 {
		t.Errorf("Normalize(5000) = %d, want 1000", got)
	}
	if got := c.Normalize(-3, 24); got != 1 {
		t.Errorf("Normalize(-3) = %d, want 1", got)
	}
}

func TestConnectionFieldsChanged(t *testing.T) {
	base := DefaultPolicy()
	base.Broker, base.Topic = "mqtt://h:1883", "a/#"

	for name, change := range map[string]func(*Policy){
		"broker":    func(p *Policy) { p.Broker = "mqtts://h:8883" },
		"topic":     func(p *Policy) { p.Topic = "b/#" },
		"qos":       func(p *Policy) { p.QoS = 1 },
		"username":  func(p *Policy) { p.Username = "u" },
		"password":  func(p *Policy) { p.Password = "p" },
		"client_id": func(p *Policy) { p.ClientID = "c" },
	} {
		next := base
		change(&next)
		if !connectionFieldsChanged(base, next) {
			t.Errorf("%s change did not reconnect", name)
		}
	}

	for name, change := range map[string]func(*Policy){
		"max_lines":   func(p *Policy) { p.MaxLines = 99 },
		"json_fields": func(p *Policy) { p.JSONFields = "temp" },
	} {
		next := base
		change(&next)
		if connectionFieldsChanged(base, next) {
			t.Errorf("%s change reconnected, but it is read live", name)
		}
	}
}

func TestReceiverStaysIdleWithoutBrokerOrTopic(t *testing.T) {
	defer defaultReceiver.Stop()

	for _, p := range []Policy{
		DefaultPolicy(),
		{Broker: "mqtt://localhost:1883"},
		{Topic: "#"},
		{Broker: "  ", Topic: "  "},
	} {
		startReceiver(p, msgBuffer)
		if defaultReceiver.Active() {
			t.Errorf("receiver started for %+v", p)
			defaultReceiver.Stop()
		}
	}
}
