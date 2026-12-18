package source

import (
	"strings"
	"time"

	"github.com/databeast/cyberhud/display/catalog/policykit"
)

// Settings is the policy as a serial style uses it: whether to show the bytes
// alone, and the line rate and buffer depth its gauges measure against.
type Settings struct {
	Raw      bool
	Baud     int
	MaxLines int
}

// SettingsOf is p as the styles use it.
func SettingsOf(p Policy) Settings {
	return Settings{Raw: p.Raw, Baud: p.Baud, MaxLines: p.MaxLines}
}

// View is what a serial style places: the monitor's snapshot and the settings.
type View struct {
	Snapshot Snapshot
	Settings Settings
}

// Policy controls runtime behavior for the serial monitor.
type Policy struct {
	Port       string
	Font       string // "auto" or a specific font ID
	Baud       int
	MaxLines   int
	Scan       time.Duration // between reconnect attempts
	AutoSelect bool
	Raw        bool // true suppresses the instrument-panel chrome, showing data bytes only
}

const (
	DefaultBaud        = 115200
	DefaultMaxLines    = 24
	DefaultScan        = 500 * time.Millisecond
	DefaultReadTimeout = 500 * time.Millisecond
)

// DefaultPolicy returns baseline serial monitor behavior.
func DefaultPolicy() Policy {
	return Policy{Port: "", Baud: DefaultBaud, MaxLines: DefaultMaxLines, AutoSelect: true, Scan: DefaultScan, Font: "auto", Raw: false}
}

// portCodec is port: empty (auto-select) or a path without whitespace.
func portCodec() policykit.Codec[string] {
	c := policykit.String(func(v string) string {
		if strings.ContainsAny(v, " \t\n\r") {
			return "must be empty or a path without whitespace"
		}
		return ""
	})
	c.Usage = "path"
	c.Normalize = func(v, _ string) string { return strings.TrimSpace(v) }
	return c
}

// positive is a whole number of at least 1; a stored value below it is the
// default.
func positive() policykit.Codec[int] {
	c := policykit.IntMin(1)
	c.Normalize = func(v, def int) int {
		if v < 1 {
			return def
		}
		return v
	}
	return c
}

// Keys is the policy's declaration.
var Keys = []policykit.Key[Policy]{
	policykit.Field("port", portCodec(), func(p *Policy) *string { return &p.Port },
		"Manual serial device path (disables auto-select when set)."),
	policykit.Field("baud", positive(), func(p *Policy) *int { return &p.Baud }, "Serial baud rate."),
	policykit.Field("lines", positive(), func(p *Policy) *int { return &p.MaxLines }, "How many recent output lines to keep."),
	policykit.Field("autoselect", policykit.Bool(), func(p *Policy) *bool { return &p.AutoSelect },
		"Auto-pick the best available USB serial port."),
	policykit.Field("scan_ms", policykit.DurationMSAtLeast(time.Millisecond), func(p *Policy) *time.Duration { return &p.Scan },
		"Milliseconds between reconnect attempts."),
	policykit.Field("font", policykit.Font(), func(p *Policy) *string { return &p.Font },
		"Font selection (auto or a registered font ID)."),
	policykit.Field("raw", policykit.Bool(), func(p *Policy) *bool { return &p.Raw },
		"Show serial output bytes only, suppressing the connection/status chrome."),
}

// RepairAutoSelect turns auto-select back on for a policy that would
// otherwise watch nothing: no port, and every other connection field at its
// default.
func RepairAutoSelect(p Policy) Policy {
	d := DefaultPolicy()
	if !p.AutoSelect && p.Port == "" && p.Baud == d.Baud && p.MaxLines == d.MaxLines && p.Scan == d.Scan {
		p.AutoSelect = d.AutoSelect
	}
	return p
}
