package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/databeast/cyberhud/hardware/panels"
)

// list-panels answers locally: the socket path points nowhere, and the output
// is every registered panel name, one per line.
func TestListPanelsRunsWithoutTheDaemon(t *testing.T) {
	var out, errOut bytes.Buffer
	if exit := run([]string{"-socket", "/nonexistent/console.sock", "list-panels"}, &out, &errOut); exit != 0 {
		t.Fatalf("exit %d, stderr %q", exit, errOut.String())
	}
	want := strings.Join(panels.Names(), "\n") + "\n"
	if len(panels.Names()) == 0 || out.String() != want {
		t.Fatalf("output:\n%s\nwant:\n%s", out.String(), want)
	}
}

func TestListPanelsTakesNoArguments(t *testing.T) {
	var out, errOut bytes.Buffer
	if exit := run([]string{"list-panels", "extra"}, &out, &errOut); exit != 2 {
		t.Fatalf("exit %d, want 2", exit)
	}
}
