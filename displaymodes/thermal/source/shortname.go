package source

import (
	"strconv"
	"strings"
	"unicode"
)

// shortNameMax is the longest short zone name, in characters.
const shortNameMax = 4

// knownShortNames maps common Linux thermal-zone types (after the -thermal /
// -temp suffix is stripped) to a short name. Keys ending in "*" match by prefix.
var knownShortNames = []struct{ key, name string }{
	{"x86_pkg", "PKG"},
	{"acpitz", "ACPI"},
	{"iwlwifi*", "WIFI"},
	{"pch_*", "PCH"},
	{"nvme*", "NVME"},
	{"soc", "SOC"},
	{"ddr", "DRAM"},
	{"dram", "DRAM"},
}

// ShortNames returns a short display name for each zone, in order: at most
// four characters, uppercase, unique within the set (CPU, CPU1 ... when two
// zones would otherwise share a name). Styles read zone names from here rather
// than deriving their own.
func ShortNames(zones []ZoneReading) []string {
	names := make([]string, len(zones))
	count := map[string]int{}
	for i, z := range zones {
		names[i] = shortName(z.Label)
		count[names[i]]++
	}
	// Number the names that collide, keeping within the length limit.
	next := map[string]int{}
	for i, n := range names {
		if count[n] < 2 {
			continue
		}
		idx := strconv.Itoa(next[n])
		next[n]++
		base := strings.TrimRightFunc(n, unicode.IsDigit)
		if len(base)+len(idx) > shortNameMax {
			base = base[:shortNameMax-len(idx)]
		}
		names[i] = base + idx
	}
	return names
}

// FanNames returns a short display name for each of n fans, in order: "FAN"
// for a lone fan, else FAN0, FAN1 ... by position.
func FanNames(n int) []string {
	names := make([]string, n)
	for i := range names {
		if n == 1 {
			names[i] = "FAN"
		} else {
			names[i] = "FAN" + strconv.Itoa(i)
		}
	}
	return names
}

// shortName derives the short name for one thermal-zone type label.
func shortName(label string) string {
	s := strings.ToLower(strings.TrimSpace(label))
	for _, suffix := range []string{"-thermal", "_thermal", "-temp", "_temp"} {
		s = strings.TrimSuffix(s, suffix)
	}
	for _, k := range knownShortNames {
		if strings.HasSuffix(k.key, "*") {
			if strings.HasPrefix(s, strings.TrimSuffix(k.key, "*")) {
				return k.name
			}
		} else if s == k.key {
			return k.name
		}
	}

	// Keep letters and digits only; a trailing number survives the cut by
	// trimming letters first.
	var letters, digits strings.Builder
	for _, r := range s {
		switch {
		case unicode.IsLetter(r) && r < unicode.MaxASCII:
			if digits.Len() > 0 { // letters after digits: restart the number
				letters.WriteString(digits.String())
				digits.Reset()
			}
			letters.WriteRune(unicode.ToUpper(r))
		case unicode.IsDigit(r):
			digits.WriteRune(r)
		}
	}
	l, d := letters.String(), digits.String()
	if len(d) > shortNameMax-1 {
		d = d[len(d)-(shortNameMax-1):]
	}
	if len(l)+len(d) > shortNameMax {
		l = l[:shortNameMax-len(d)]
	}
	if l+d == "" {
		return "ZONE"
	}
	return l + d
}
