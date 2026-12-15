package source

import (
	"fmt"
	"os"
	"strings"
	"sync"
)

// asciiFor maps typographic runes to the ASCII the panel bitmap fonts carry.
// Anything else outside printable ASCII is dropped: the fonts have no glyph
// for it and would draw a missing-glyph box.
var asciiFor = map[rune]string{
	'\u2018': "'", '\u2019': "'", '\u201A': "'", '\u2032': "'",
	'\u201C': `"`, '\u201D': `"`, '\u201E': `"`, '\u2033': `"`,
	'\u2026': "...",
	'\u2013': "-", '\u2014': "-", '\u2212': "-",
	'\u00A0': " ",
}

// Normalize returns s with typographic punctuation replaced by ASCII
// equivalents, other non-ASCII runes and control characters dropped, runs of
// spaces collapsed, and each line trimmed. Explicit "\n" line breaks are kept:
// they are part of the slogan (a two-line boot prompt).
func Normalize(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch {
		case r == '\n' || (r >= ' ' && r < 0x7f):
			b.WriteRune(r)
		case asciiFor[r] != "":
			b.WriteString(asciiFor[r])
		}
	}
	lines := strings.Split(b.String(), "\n")
	kept := lines[:0]
	for _, l := range lines {
		if l = strings.Join(strings.Fields(l), " "); l != "" {
			kept = append(kept, l)
		}
	}
	return strings.Join(kept, "\n")
}

var (
	normalizedOnce sync.Once
	normalized     []string

	overrideMu sync.RWMutex
	override   []string
)

// Slogans returns every slogan, normalized, in list order. Empty entries are
// left out. The result is shared; do not modify it.
func Slogans() []string {
	overrideMu.RLock()
	o := override
	overrideMu.RUnlock()
	if o != nil {
		return o
	}
	normalizedOnce.Do(func() {
		for _, s := range AllSlogans {
			if n := Normalize(s); n != "" {
				normalized = append(normalized, n)
			}
		}
	})
	return normalized
}

// SloganFile is the path of a slogan list that replaces the built-in one: one
// slogan per line, blank lines skipped, and a literal `\n` in a line breaks
// the slogan there (a two-line boot prompt). Empty means the built-in list.
type SloganFile string

// Load reads the file's slogans, normalized like the built-in list. A file
// with no slogans is an error.
func (f SloganFile) Load() ([]string, error) {
	data, err := os.ReadFile(string(f))
	if err != nil {
		return nil, err
	}
	var list []string
	for _, line := range strings.Split(string(data), "\n") {
		if n := Normalize(strings.ReplaceAll(line, `\n`, "\n")); n != "" {
			list = append(list, n)
		}
	}
	if len(list) == 0 {
		return nil, fmt.Errorf("%s: no slogans", f)
	}
	return list, nil
}

// SetSlogansForTest replaces the slogan list (normalized) until called again
// with nil, so snapshots can show chosen slogans.
func SetSlogansForTest(list []string) {
	overrideMu.Lock()
	defer overrideMu.Unlock()
	if list == nil {
		override = nil
		return
	}
	override = make([]string, 0, len(list))
	for _, s := range list {
		if n := Normalize(s); n != "" {
			override = append(override, n)
		}
	}
}
