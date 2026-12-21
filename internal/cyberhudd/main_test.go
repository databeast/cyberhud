package cyberhudd

import (
	"flag"
	"io"
	"log"
	"os"
	"testing"
)

// TestMain silences the standard logger unless the run is verbose: display
// init and daemon startup log every step, which is noise on a passing run.
// TestPanelSelection's child process keeps its log, because the parent reads
// it.
func TestMain(m *testing.M) {
	flag.Parse()
	if !testing.Verbose() && os.Getenv("CYBERHUD_TEST_PANEL_SELECTION") != "1" {
		log.SetOutput(io.Discard)
	}
	os.Exit(m.Run())
}
