package version

import (
	"strings"
	"testing"
)

func TestString(t *testing.T) {
	saved := Version
	t.Cleanup(func() { Version = saved })

	for in, want := range map[string]string{
		"":                       "dev",
		"   ":                    "dev",
		" 1.2.3 ":                "1.2.3",
		strings.Repeat("x", 100): strings.Repeat("x", maxLen),
	} {
		Version = in
		if got := String(); got != want {
			t.Errorf("Version %q: String() = %q, want %q", in, got, want)
		}
	}
}
