// Package ansitext reads ANSI SGR colour codes out of text. A mode that shows
// text from the outside world (a serial console, a tailed log) passes each
// line through ParseLine and draws the plain text in the colours it carries.
//
// Only foreground colour is read: the 16 named colours (30-37, 90-97), the
// 256-colour palette (38;5;n), 24-bit colour (38;2;r;g;b), default (39) and
// reset (0). Every other SGR attribute (bold, underline, background) is
// dropped. Escape sequences that are not SGR pass through as ordinary text.
package ansitext

import (
	"image/color"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Segment is a coloured run of a line's plain text.
type Segment struct {
	Start  int         // byte offset in the plain text
	Length int         // byte length of the run
	Color  color.Color // nil means the default foreground
}

// SGRAt returns the byte length of the SGR sequence (ESC [ digits/semicolons m)
// at the start of s, or 0 when s does not start with one.
func SGRAt(s string) int {
	if len(s) < 3 || s[0] != 0x1b || s[1] != '[' {
		return 0
	}
	for j := 2; j < len(s); j++ {
		switch c := s[j]; {
		case c == 'm':
			return j + 1
		case c >= '0' && c <= '9', c == ';':
		default:
			return 0
		}
	}
	return 0
}

// IsReset reports whether the SGR sequence seq (as returned by SGRAt) returns
// the foreground to the default.
func IsReset(seq string) bool {
	return len(seq) >= 3 && colorOf(seq[2:len(seq)-1], color.RGBA{A: 1}) == nil
}

// IsPartialSGR reports whether s is the start of an SGR sequence that has not
// finished arriving, such as "ESC[3" at the end of a half-read line.
func IsPartialSGR(s string) bool {
	if s == "" || s[0] != 0x1b {
		return false
	}
	for j := 1; j < len(s); j++ {
		switch c := s[j]; {
		case j == 1 && c == '[', c >= '0' && c <= '9', c == ';':
		default:
			return false
		}
	}
	return true
}

// Len is the number of characters raw shows: its runes, less its SGR sequences.
func Len(raw string) int {
	n := 0
	for i := 0; i < len(raw); {
		if k := SGRAt(raw[i:]); k > 0 {
			i += k
			continue
		}
		_, size := utf8.DecodeRuneInString(raw[i:])
		n++
		i += size
	}
	return n
}

// Strip returns raw without its SGR sequences.
func Strip(raw string) string {
	text, _ := ParseLine(raw)
	return text
}

// ParseLine removes the SGR sequences from raw, returning the plain text and
// the coloured runs of it. Colour does not carry past the end of the line.
func ParseLine(raw string) (text string, segments []Segment) {
	if raw == "" {
		return "", nil
	}

	var plain strings.Builder
	plain.Grow(len(raw))

	var current color.Color
	segStart := 0
	closeRun := func() {
		if pos := plain.Len(); pos > segStart {
			segments = append(segments, Segment{Start: segStart, Length: pos - segStart, Color: current})
		}
		segStart = plain.Len()
	}

	for i := 0; i < len(raw); {
		if n := SGRAt(raw[i:]); n > 0 {
			closeRun()
			current = colorOf(raw[i+2:i+n-1], current)
			i += n
			continue
		}
		plain.WriteByte(raw[i])
		i++
	}
	closeRun()
	return plain.String(), segments
}

// colorOf applies the SGR parameter list params to the colour current and
// returns the result.
func colorOf(params string, current color.Color) color.Color {
	// ESC[m is ESC[0m.
	if params == "" {
		return nil
	}
	parts := strings.Split(params, ";")
	result := current
	for i := 0; i < len(parts); i++ {
		code, err := strconv.Atoi(parts[i])
		if err != nil {
			continue
		}
		switch {
		case code == 0, code == 39:
			result = nil
		case code >= 30 && code <= 37:
			result = named[code-30]
		case code >= 90 && code <= 97:
			result = named[code-90+8]
		case code == 38:
			c, used := extendedColor(parts[i+1:])
			if c != nil {
				result = c
			}
			i += used
		}
	}
	return result
}

// extendedColor reads the arguments after a 38: "5;n" or "2;r;g;b". It returns
// the colour (nil when malformed) and how many arguments it consumed.
func extendedColor(args []string) (color.Color, int) {
	if len(args) == 0 {
		return nil, 0
	}
	switch args[0] {
	case "5":
		if len(args) < 2 {
			return nil, len(args)
		}
		n, err := strconv.Atoi(args[1])
		if err != nil || n < 0 || n > 255 {
			return nil, 2
		}
		return palette256(n), 2
	case "2":
		if len(args) < 4 {
			return nil, len(args)
		}
		var rgb [3]uint8
		for k := range rgb {
			v, err := strconv.Atoi(args[1+k])
			if err != nil || v < 0 || v > 255 {
				return nil, 4
			}
			rgb[k] = uint8(v)
		}
		return color.RGBA{R: rgb[0], G: rgb[1], B: rgb[2], A: 255}, 4
	}
	return nil, 0
}

// named is the 16 named colours: the 8 standard ones, then the 8 bright ones.
var named = [16]color.Color{
	color.RGBA{R: 0, G: 0, B: 0, A: 255},       // black
	color.RGBA{R: 170, G: 0, B: 0, A: 255},     // red
	color.RGBA{R: 0, G: 170, B: 0, A: 255},     // green
	color.RGBA{R: 170, G: 170, B: 0, A: 255},   // yellow
	color.RGBA{R: 0, G: 0, B: 170, A: 255},     // blue
	color.RGBA{R: 170, G: 0, B: 170, A: 255},   // magenta
	color.RGBA{R: 0, G: 170, B: 170, A: 255},   // cyan
	color.RGBA{R: 170, G: 170, B: 170, A: 255}, // white
	color.RGBA{R: 85, G: 85, B: 85, A: 255},    // bright black
	color.RGBA{R: 255, G: 85, B: 85, A: 255},   // bright red
	color.RGBA{R: 85, G: 255, B: 85, A: 255},   // bright green
	color.RGBA{R: 255, G: 255, B: 85, A: 255},  // bright yellow
	color.RGBA{R: 85, G: 85, B: 255, A: 255},   // bright blue
	color.RGBA{R: 255, G: 85, B: 255, A: 255},  // bright magenta
	color.RGBA{R: 85, G: 255, B: 255, A: 255},  // bright cyan
	color.RGBA{R: 255, G: 255, B: 255, A: 255}, // bright white
}

// palette256 is entry n of the xterm 256-colour palette.
func palette256(n int) color.Color {
	switch {
	case n < 16:
		return named[n]
	case n < 232:
		n -= 16
		level := func(v int) uint8 {
			if v == 0 {
				return 0
			}
			return uint8(55 + 40*v)
		}
		return color.RGBA{R: level(n / 36), G: level(n / 6 % 6), B: level(n % 6), A: 255}
	default:
		g := uint8(8 + 10*(n-232))
		return color.RGBA{R: g, G: g, B: g, A: 255}
	}
}
