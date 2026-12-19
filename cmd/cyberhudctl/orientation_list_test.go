package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/databeast/cyberhud/hardware/panels"
)

func TestOrientationHelpAndUsageNameEveryValue(t *testing.T) {
	var help bytes.Buffer
	printUsage(&help)
	_, _, err := protocolCommand([]string{"display", "orientation"})
	if err == nil {
		t.Fatal("expected a usage error")
	}
	for _, v := range panels.ValidOrientations() {
		if !strings.Contains(help.String(), v) {
			t.Errorf("help does not name %q", v)
		}
		if !strings.Contains(err.Error(), v) {
			t.Errorf("usage error %q does not name %q", err, v)
		}
	}
}
