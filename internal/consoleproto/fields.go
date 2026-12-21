package consoleproto

import (
	"strconv"
	"strings"
)

// Fields is the one key=value tokenizer for response lines. Tokens are split
// on spaces and tabs, except inside double quotes, so name="a b" is one
// token. A quoted value is unquoted; a bare value (mode=clock, modes=a,b) is
// returned as it is. Tokens without '=' are skipped.
func Fields(line string) map[string]string {
	fields := make(map[string]string)
	for _, tok := range tokens(line) {
		eq := strings.IndexByte(tok, '=')
		if eq < 0 {
			continue
		}
		key, val := tok[:eq], tok[eq+1:]
		if len(val) > 0 && val[0] == '"' {
			if unq, err := strconv.Unquote(val); err == nil {
				val = unq
			}
		}
		fields[key] = val
	}
	return fields
}

// Quote quotes a value the way the daemon writes quoted fields. It is
// strconv.Quote, the same bytes as fmt's %q for a string.
func Quote(s string) string { return strconv.Quote(s) }

// List splits a comma-separated field value (modes=a,b,c), dropping empty
// entries.
func List(v string) []string {
	var out []string
	for _, s := range strings.Split(v, ",") {
		if s = strings.TrimSpace(s); s != "" {
			out = append(out, s)
		}
	}
	return out
}

// tokens splits a line on spaces and tabs outside double-quoted spans.
// Backslash escapes inside a span are kept for strconv.Unquote.
func tokens(line string) []string {
	var out []string
	var sb strings.Builder
	inQuote, escaped := false, false
	flush := func() {
		if sb.Len() > 0 {
			out = append(out, sb.String())
			sb.Reset()
		}
	}
	for _, r := range line {
		switch {
		case escaped:
			sb.WriteRune(r)
			escaped = false
		case r == '\\':
			sb.WriteRune(r)
			escaped = true
		case r == '"':
			sb.WriteRune(r)
			inQuote = !inQuote
		case (r == ' ' || r == '\t') && !inQuote:
			flush()
		default:
			sb.WriteRune(r)
		}
	}
	flush()
	return out
}

// atoi parses a decimal integer field, 0 when empty or malformed.
func atoi(s string) int {
	n, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil {
		return 0
	}
	return n
}
