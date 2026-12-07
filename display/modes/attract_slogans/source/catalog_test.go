package source

import (
	"strings"
	"testing"
)

func TestNormalizeTypography(t *testing.T) {
	cases := map[string]string{
		"Good. Bad. I\u2019m the guy with the gun.": "Good. Bad. I'm the guy with the gun.",
		"Say \u201cwhat\u201d again.":               `Say "what" again.`,
		"Would you kindly\u2026":                    "Would you kindly...",
		"High Tech \u2014 Low Life":                 "High Tech - Low Life",
		"  spaced   out  ":                          "spaced out",
		"64K RAM SYSTEM\nREADY >":                   "64K RAM SYSTEM\nREADY >",
		"tofu \u2603 gone":                          "tofu gone",
	}
	for in, want := range cases {
		if got := Normalize(in); got != want {
			t.Errorf("Normalize(%q) = %q, want %q", in, got, want)
		}
	}
}

// Every slogan the mode can show is drawable: printable ASCII plus line breaks.
func TestSlogansAreASCII(t *testing.T) {
	list := Slogans()
	if len(list) == 0 {
		t.Fatal("no slogans")
	}
	for _, s := range list {
		for _, r := range s {
			if r != '\n' && (r < ' ' || r >= 0x7f) {
				t.Fatalf("slogan %q holds undrawable rune %U", s, r)
			}
		}
	}
}

// The list carries no slogan twice. Case and spacing differences count as the
// same slogan; punctuation differences do not (DVD+RW and DVD-RW are distinct).
func TestSlogansUnique(t *testing.T) {
	seen := map[string]string{}
	for _, s := range Slogans() {
		key := strings.ToLower(strings.Join(strings.Fields(s), " "))
		if prev, ok := seen[key]; ok {
			t.Errorf("duplicate slogan %q (also %q)", s, prev)
		}
		seen[key] = s
	}
}
