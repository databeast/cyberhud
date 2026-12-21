package doccheck

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/databeast/cyberhud/hardware/driver"
)

// TestConfigPagesNameEveryOrientation fails unless the hand-written
// configuration pages name every value of driver.ValidOrientations() in
// backticks, as `value` or `"value"`.
func TestConfigPagesNameEveryOrientation(t *testing.T) {
	for _, page := range []string{"json-config.md", "schema.md"} {
		data, err := os.ReadFile(filepath.Join("..", "..", "ghpages", "docs", "configuration", page))
		if err != nil {
			t.Fatal(err)
		}
		text := string(data)
		for _, v := range driver.ValidOrientations() {
			if !strings.Contains(text, "`"+v+"`") && !strings.Contains(text, "`\""+v+"\"`") {
				t.Errorf("%s does not name orientation %q in backticks", page, v)
			}
		}
	}
}
