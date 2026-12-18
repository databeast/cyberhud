package source

import (
	"strings"
	"time"

	"github.com/databeast/cyberhud/display/catalog/policykit"
	"github.com/databeast/cyberhud/display/surface/textfmt"
)

// Policy captures all runtime-configurable parameters for the storage mode.
type Policy struct {
	Substyle string           // "" (automatic) or one of the registry's sub-styles: "bars", "focus"
	Font     string           // "auto" or a registered font ID
	Refresh  time.Duration    // sampling interval, MinRefresh..MaxRefresh
	Unit     textfmt.ByteUnit // capacity unit style
	ShowAll  bool             // include pseudo/overlay filesystems (tmpfs, overlay, ...)
	// FocusMount is the mountpoint the focus view shows; empty means the
	// first mount (see StorageSnapshot.Focus).
	FocusMount string
}

// Sampling interval bounds. Storage changes slowly, so the default is
// deliberately relaxed relative to CPU/thermal modes.
const (
	MinRefresh     = 500 * time.Millisecond
	MaxRefresh     = 120 * time.Second
	DefaultRefresh = 5 * time.Second
)

// DefaultPolicy returns the default storage policy.
func DefaultPolicy() Policy {
	return Policy{
		Substyle: "",
		Font:     "auto",
		Refresh:  DefaultRefresh,
		Unit:     textfmt.ByteUnitAuto,
		ShowAll:  false,
	}
}

// Units is the unit codec (see textfmt.ByteUnit).
var Units = policykit.Enum(textfmt.ByteUnitAuto, textfmt.ByteUnitSI, textfmt.ByteUnitIEC)

// refreshCodec is refresh_ms: whole milliseconds, MinRefresh..MaxRefresh; a
// stored zero or less is the default.
func refreshCodec() policykit.Codec[time.Duration] {
	c := policykit.DurationMS(MinRefresh, MaxRefresh)
	clamp := c.Normalize
	c.Normalize = func(d, def time.Duration) time.Duration {
		if d <= 0 {
			return def
		}
		return clamp(d, def)
	}
	return c
}

// focusMountCodec is focus_mount: empty (the first mount) or an absolute
// mountpoint. A stored value that is neither is dropped.
func focusMountCodec() policykit.Codec[string] {
	c := policykit.String(func(v string) string {
		if ValidFocusMount(v) {
			return ""
		}
		return "must be empty or an absolute mountpoint"
	})
	c.Usage = "mountpoint"
	c.Normalize = func(v, def string) string {
		if v = strings.TrimSpace(v); ValidFocusMount(v) {
			return v
		}
		return def
	}
	return c
}

// SourceKeys are the keys after substyle, which the mode declares from its
// registry.
var SourceKeys = []policykit.Key[Policy]{
	policykit.Field("font", policykit.Font(), func(p *Policy) *string { return &p.Font },
		"Font selection (auto or a registered font ID)."),
	policykit.Field("refresh_ms", refreshCodec(), func(p *Policy) *time.Duration { return &p.Refresh },
		"Sampling interval in milliseconds.", policykit.UsageHint("ms")),
	policykit.Field("unit", Units, func(p *Policy) *textfmt.ByteUnit { return &p.Unit }, "Capacity unit style."),
	policykit.Field("show_all", policykit.Bool(), func(p *Policy) *bool { return &p.ShowAll },
		"Include pseudo/virtual filesystems (tmpfs, overlay)."),
	policykit.Field("focus_mount", focusMountCodec(), func(p *Policy) *string { return &p.FocusMount },
		"Mountpoint shown by the focus view (empty for the first mount)."),
}

// ValidFocusMount reports whether v is usable as focus_mount: empty, or an
// absolute path.
func ValidFocusMount(v string) bool {
	return v == "" || strings.HasPrefix(v, "/")
}
