package zmq

import "github.com/databeast/cyberhud/display/modes/zmq/content"

var ZMQRegistryExported = zmqRegistry

func SeedTestMessages() {
	content.ClearMessages()
	for _, msg := range []string{
		`{"temp":42,"status":"ok"}`,
		"alerts: link up",
		"metrics: cpu=17 mem=42",
	} {
		content.PushMessage(msg)
	}
}

func ResetTestState() {
	content.ClearMessages()
	content.SetPolicy(content.DefaultPolicy())
}
