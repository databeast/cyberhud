// Package source owns the qrcode mode's data: the configured codes, the
// payload each kind builds, the host facts the auto-generated kinds read, and
// the QR matrix encoding. It knows nothing about panels or placement.
package source

// Kind names how a code's payload is produced. Fixed kinds build it from
// fields the user supplied; host kinds read the device itself.
type Kind string

const (
	KindText     Kind = "text"
	KindURL      Kind = "url"
	KindWiFi     Kind = "wifi"
	KindVCard    Kind = "vcard"
	KindTOTP     Kind = "totp"
	KindHostURL  Kind = "host-url"
	KindHostWiFi Kind = "host-wifi"
	KindHostSSH  Kind = "host-ssh"
)

// Label is the short name shown with a code so the user knows what it is.
type Label string

// Payload is the exact string a code encodes.
type Payload string

// Code is one configured code: a label, a kind, and the kind's fields.
type Code struct {
	Label  Label             `json:"label"`
	Kind   Kind              `json:"kind"`
	Fields map[string]string `json:"fields,omitempty"`
}

// Snapshot is one resolved frame: the code currently on show, already encoded.
// A style only places it.
type Snapshot struct {
	Label  Label
	Kind   Kind
	Matrix Matrix // zero when Notice is set

	// Index is the 0-based position of the code on show and Count how many are
	// configured. Count is zero when nothing is configured.
	Index, Count int

	// Notice, when non-empty, replaces the code: nothing is configured, or the
	// code on show could not be built. Each entry is one row of text.
	Notice []string

	// Signature changes exactly when the visible frame would: it keys the
	// render cache.
	Signature string
}
