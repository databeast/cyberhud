package source

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/databeast/cyberhud/runtime/host"
)

// Limits of the port list.
const (
	// MaxPorts is how many ports the list may name.
	MaxPorts = 64
	// MaxLabel is the longest label, in characters.
	MaxLabel = 12
)

// webKeyword stands for the port cyberhudweb listens on, in place of a number.
const webKeyword = "cyberhudweb"

// webLANKeyword stands for the same port, and lists it only while cyberhudweb
// is set to listen beyond loopback. A web UI bound to loopback is not meant to
// be reached from the network, so watching it there would only read as down.
const webLANKeyword = "cyberhudweb-lan"

// Spec is one entry of the port list: a protocol and port to watch, and the
// label the user gave it, if any.
type Spec struct {
	// Label replaces the process name on the panel. Empty when none was given.
	Label string
	Proto host.Proto
	// Port is the port to watch. It is zero for the web entry, whose port is
	// whatever cyberhudweb is set to listen on (see WebPort).
	Port host.Port
	// Web marks the entry that follows cyberhudweb's port.
	Web bool
	// WebLAN marks a Web entry that is listed only while cyberhudweb is set to
	// listen beyond loopback; while it is not, the entry is left off the panel.
	WebLAN bool
}

// Key identifies the entry among the others of its list. The two web
// keywords name the same port, so a list may have one of them.
func (s Spec) Key() string {
	if s.Web {
		return "tcp/" + webKeyword
	}
	return fmt.Sprintf("%s/%d", s.Proto, s.Port)
}

// At is the entry with its port resolved: the web entry takes web as its port.
func (s Spec) At(web host.Port) Spec {
	if s.Web {
		s.Port = web
	}
	return s
}

// ParsePorts reads a port list: comma-separated entries, each an optional
// label, an equals sign, and the port as proto/number (tcp/22, udp/53). A bare
// number is TCP. The word cyberhudweb stands for the port cyberhudweb listens
// on, as in tcp/cyberhudweb, and cyberhudweb-lan for the same port listed only
// while cyberhudweb listens beyond loopback. A label may use letters, digits and "_.-" and is
// shown in place of the process name.
func ParsePorts(text string) ([]Spec, error) {
	var out []Spec
	seen := map[string]bool{}
	for _, entry := range strings.Split(text, ",") {
		entry = strings.TrimSpace(entry)
		if entry == "" {
			continue
		}
		s, err := parseEntry(entry)
		if err != nil {
			return nil, err
		}
		if seen[s.Key()] {
			return nil, fmt.Errorf("%s is listed twice", s.Key())
		}
		seen[s.Key()] = true
		out = append(out, s)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("must list at least one port")
	}
	if len(out) > MaxPorts {
		return nil, fmt.Errorf("at most %d ports", MaxPorts)
	}
	return out, nil
}

// parseEntry reads one entry of the list.
func parseEntry(entry string) (Spec, error) {
	var s Spec
	rest := entry
	if label, after, ok := strings.Cut(entry, "="); ok {
		if err := checkLabel(label); err != nil {
			return Spec{}, fmt.Errorf("%q: %w", entry, err)
		}
		s.Label, rest = label, after
	}
	proto, num, hasProto := strings.Cut(rest, "/")
	if !hasProto {
		proto, num = string(host.ProtoTCP), rest
	}
	s.Proto = host.Proto(strings.ToLower(proto))
	if !s.Proto.Valid() {
		return Spec{}, fmt.Errorf("%q: protocol must be tcp or udp", entry)
	}
	if strings.EqualFold(num, webKeyword) || strings.EqualFold(num, webLANKeyword) {
		if s.Proto != host.ProtoTCP {
			return Spec{}, fmt.Errorf("%q: the web port is TCP", entry)
		}
		s.Web = true
		s.WebLAN = strings.EqualFold(num, webLANKeyword)
		return s, nil
	}
	n, err := strconv.ParseUint(num, 10, 16)
	if err != nil || n == 0 {
		return Spec{}, fmt.Errorf("%q: port must be 1-65535, %s or %s", entry, webKeyword, webLANKeyword)
	}
	s.Port = host.Port(n)
	return s, nil
}

// checkLabel reports why label cannot be a label, or nil.
func checkLabel(label string) error {
	if label == "" {
		return fmt.Errorf("label is empty")
	}
	if len(label) > MaxLabel {
		return fmt.Errorf("label is longer than %d characters", MaxLabel)
	}
	for _, r := range label {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '_', r == '.', r == '-':
		default:
			return fmt.Errorf("label may use only letters, digits and _.-")
		}
	}
	return nil
}
