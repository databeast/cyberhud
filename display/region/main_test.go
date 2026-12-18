package region

import (
	"flag"
	"io"
	"log"
	"os"
	"testing"
)

// TestMain silences the standard logger unless the run is verbose. Tests here
// deliberately trigger render errors, panics and unfittable text regions, and
// the resulting log lines and stack traces are noise on a passing run.
func TestMain(m *testing.M) {
	flag.Parse()
	if !testing.Verbose() {
		log.SetOutput(io.Discard)
	}
	os.Exit(m.Run())
}
