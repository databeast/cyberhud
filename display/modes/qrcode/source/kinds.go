package source

import (
	"fmt"
	"net"
	"net/url"
	"sort"
	"strconv"
	"strings"
)

// FieldSpec describes one field of a kind, for validation, the `kinds`
// console reply and the docs.
type FieldSpec struct {
	Name     string
	Summary  string
	Default  string // used when the field is absent; empty means no default
	Required bool
}

// KindSpec describes a kind: what it is for, the fields it takes, and how it
// builds its payload. Auto kinds read the device and need no payload fields.
type KindSpec struct {
	Kind    Kind
	Summary string
	Auto    bool
	Fields  []FieldSpec
	build   func(f fieldReader) (Payload, error)
}

// fieldReader reads a code's fields with the kind's defaults applied.
type fieldReader struct {
	fields map[string]string
	spec   KindSpec
}

func (r fieldReader) get(name string) string {
	if v := strings.TrimSpace(r.fields[name]); v != "" {
		return v
	}
	for _, f := range r.spec.Fields {
		if f.Name == name {
			return f.Default
		}
	}
	return ""
}

// Kinds lists every kind, fixed kinds first, then the auto-generated host
// kinds.
var Kinds = []KindSpec{
	{Kind: KindText, Summary: "Any text.", Fields: []FieldSpec{
		{Name: "text", Summary: "The text to encode.", Required: true},
	}, build: buildText},
	{Kind: KindURL, Summary: "A web address.", Fields: []FieldSpec{
		{Name: "url", Summary: "The address. https:// is assumed when no scheme is given.", Required: true},
	}, build: buildURL},
	{Kind: KindWiFi, Summary: "Join a WiFi network.", Fields: []FieldSpec{
		{Name: "ssid", Summary: "Network name.", Required: true},
		{Name: "password", Summary: "Network password. Leave out for an open network."},
		{Name: "security", Summary: "WPA, WEP or nopass. Defaults to WPA with a password, nopass without.", Default: ""},
		{Name: "hidden", Summary: "true when the network does not broadcast its name.", Default: "false"},
	}, build: buildWiFi},
	{Kind: KindVCard, Summary: "A contact card.", Fields: []FieldSpec{
		{Name: "name", Summary: "Full name.", Required: true},
		{Name: "phone", Summary: "Phone number."},
		{Name: "email", Summary: "Email address."},
		{Name: "org", Summary: "Organisation."},
		{Name: "url", Summary: "Web address."},
	}, build: buildVCard},
	{Kind: KindTOTP, Summary: "Enrol an authenticator app.", Fields: []FieldSpec{
		{Name: "secret", Summary: "Base32 secret.", Required: true},
		{Name: "account", Summary: "Account name shown in the app.", Required: true},
		{Name: "issuer", Summary: "Service name shown in the app."},
	}, build: buildTOTP},
	{Kind: KindHostURL, Auto: true, Summary: "This device's address, for its web UI.", Fields: []FieldSpec{
		{Name: "scheme", Summary: "http or https.", Default: "http"},
		{Name: "port", Summary: "Port. Omitted from the address when empty."},
		{Name: "path", Summary: "Path after the address."},
	}, build: buildHostURL},
	{Kind: KindHostWiFi, Auto: true, Summary: "Join the WiFi network this device is on.", Fields: []FieldSpec{
		{Name: "ssid", Summary: "Network name. Read from the device when empty."},
		{Name: "password", Summary: "Network password. The device cannot read it, so supply it here for a secured network."},
		{Name: "security", Summary: "WPA, WEP or nopass. Defaults to WPA with a password, nopass without."},
		{Name: "hidden", Summary: "true when the network does not broadcast its name.", Default: "false"},
	}, build: buildHostWiFi},
	{Kind: KindHostSSH, Auto: true, Summary: "SSH to this device.", Fields: []FieldSpec{
		{Name: "user", Summary: "Login name. The account cyberhud runs as when empty."},
		{Name: "port", Summary: "Port. Omitted from the address when empty."},
	}, build: buildHostSSH},
}

// LookupKind returns the spec for k.
func LookupKind(k Kind) (KindSpec, bool) {
	for _, s := range Kinds {
		if s.Kind == k {
			return s, true
		}
	}
	return KindSpec{}, false
}

// KindNames lists every kind name, in declaration order.
func KindNames() []string {
	names := make([]string, len(Kinds))
	for i, s := range Kinds {
		names[i] = string(s.Kind)
	}
	return names
}

// Validate checks fields against the spec without reading the host: no unknown
// fields, every required field present.
func (s KindSpec) Validate(fields map[string]string) error {
	known := map[string]bool{}
	for _, f := range s.Fields {
		known[f.Name] = true
	}
	var unknown []string
	for name := range fields {
		if !known[name] {
			unknown = append(unknown, name)
		}
	}
	if len(unknown) > 0 {
		sort.Strings(unknown)
		return fmt.Errorf("unknown field %s for kind %s", strings.Join(unknown, ", "), s.Kind)
	}
	for _, f := range s.Fields {
		if f.Required && strings.TrimSpace(fields[f.Name]) == "" {
			return fmt.Errorf("kind %s needs %s", s.Kind, f.Name)
		}
	}
	return nil
}

// Build produces the payload for fields. Auto kinds read the host here, so the
// result can change between calls.
func (s KindSpec) Build(fields map[string]string) (Payload, error) {
	if err := s.Validate(fields); err != nil {
		return "", err
	}
	return s.build(fieldReader{fields: fields, spec: s})
}

func buildText(f fieldReader) (Payload, error) { return Payload(f.get("text")), nil }

func buildURL(f fieldReader) (Payload, error) {
	raw := f.get("url")
	if !strings.Contains(raw, "://") {
		raw = "https://" + raw
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return "", fmt.Errorf("not a valid url")
	}
	return Payload(raw), nil
}

// wifiEscape escapes the characters the WIFI: format reserves.
func wifiEscape(s string) string {
	return strings.NewReplacer(`\`, `\\`, `;`, `\;`, `,`, `\,`, `:`, `\:`, `"`, `\"`).Replace(s)
}

func wifiPayload(ssid, password, security, hidden string) (Payload, error) {
	if ssid == "" {
		return "", fmt.Errorf("no network name")
	}
	security = strings.ToUpper(strings.TrimSpace(security))
	switch security {
	case "":
		security = "WPA"
		if password == "" {
			security = "nopass"
		}
	case "NOPASS":
		security = "nopass"
	case "WPA", "WEP":
	default:
		return "", fmt.Errorf("security must be WPA, WEP or nopass")
	}
	hid, ok := parseBool(hidden)
	if !ok {
		return "", fmt.Errorf("hidden must be true or false")
	}
	var b strings.Builder
	b.WriteString("WIFI:T:" + security + ";S:" + wifiEscape(ssid) + ";")
	if security != "nopass" {
		b.WriteString("P:" + wifiEscape(password) + ";")
	}
	if hid {
		b.WriteString("H:true;")
	}
	b.WriteString(";")
	return Payload(b.String()), nil
}

func buildWiFi(f fieldReader) (Payload, error) {
	return wifiPayload(f.get("ssid"), f.get("password"), f.get("security"), f.get("hidden"))
}

func buildHostWiFi(f fieldReader) (Payload, error) {
	ssid := f.get("ssid")
	if ssid == "" {
		ssid = strings.TrimSpace(hostFacts.SSID())
	}
	if ssid == "" {
		return "", fmt.Errorf("not on wifi")
	}
	return wifiPayload(ssid, f.get("password"), f.get("security"), f.get("hidden"))
}

// vcardEscape escapes the characters vCard text values reserve.
func vcardEscape(s string) string {
	return strings.NewReplacer(`\`, `\\`, `;`, `\;`, `,`, `\,`, "\n", `\n`).Replace(s)
}

func buildVCard(f fieldReader) (Payload, error) {
	name := f.get("name")
	family, given := "", name
	if i := strings.LastIndex(name, " "); i > 0 {
		given, family = name[:i], name[i+1:]
	}
	lines := []string{
		"BEGIN:VCARD",
		"VERSION:3.0",
		"N:" + vcardEscape(family) + ";" + vcardEscape(given) + ";;;",
		"FN:" + vcardEscape(name),
	}
	if v := f.get("org"); v != "" {
		lines = append(lines, "ORG:"+vcardEscape(v))
	}
	if v := f.get("phone"); v != "" {
		lines = append(lines, "TEL:"+vcardEscape(v))
	}
	if v := f.get("email"); v != "" {
		lines = append(lines, "EMAIL:"+vcardEscape(v))
	}
	if v := f.get("url"); v != "" {
		lines = append(lines, "URL:"+vcardEscape(v))
	}
	lines = append(lines, "END:VCARD")
	return Payload(strings.Join(lines, "\n")), nil
}

func buildTOTP(f fieldReader) (Payload, error) {
	secret := strings.ToUpper(strings.NewReplacer(" ", "", "-", "").Replace(f.get("secret")))
	secret = strings.TrimRight(secret, "=")
	if secret == "" {
		return "", fmt.Errorf("secret is empty")
	}
	for _, r := range secret {
		if !(r >= 'A' && r <= 'Z') && !(r >= '2' && r <= '7') {
			return "", fmt.Errorf("secret is not base32")
		}
	}
	account, issuer := f.get("account"), f.get("issuer")
	label := url.PathEscape(account)
	q := url.Values{"secret": {secret}}
	if issuer != "" {
		label = url.PathEscape(issuer) + ":" + label
		q.Set("issuer", issuer)
	}
	return Payload("otpauth://totp/" + label + "?" + q.Encode()), nil
}

// hostAddress is the address other devices reach this one by: the primary IP,
// or the hostname when the device has none.
func hostAddress() (string, error) {
	if ip := strings.TrimSpace(hostFacts.IP()); ip != "" {
		return ip, nil
	}
	if h := strings.TrimSpace(hostFacts.Hostname()); h != "" && h != "unknown" {
		return h, nil
	}
	return "", fmt.Errorf("no network address")
}

func checkPort(port string) error {
	if port == "" {
		return nil
	}
	n, err := strconv.Atoi(port)
	if err != nil || n < 1 || n > 65535 {
		return fmt.Errorf("port must be 1-65535")
	}
	return nil
}

func buildHostURL(f fieldReader) (Payload, error) {
	scheme := strings.ToLower(f.get("scheme"))
	if scheme != "http" && scheme != "https" {
		return "", fmt.Errorf("scheme must be http or https")
	}
	if err := checkPort(f.get("port")); err != nil {
		return "", err
	}
	addr, err := hostAddress()
	if err != nil {
		return "", err
	}
	hostport := addr
	if p := f.get("port"); p != "" {
		hostport = net.JoinHostPort(addr, p)
	} else if strings.Contains(addr, ":") {
		hostport = "[" + addr + "]"
	}
	path := f.get("path")
	if path != "" && !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	return Payload(scheme + "://" + hostport + path), nil
}

func buildHostSSH(f fieldReader) (Payload, error) {
	if err := checkPort(f.get("port")); err != nil {
		return "", err
	}
	user := f.get("user")
	if user == "" {
		user = strings.TrimSpace(hostFacts.User())
	}
	if user == "" {
		return "", fmt.Errorf("no login name")
	}
	addr, err := hostAddress()
	if err != nil {
		return "", err
	}
	hostport := addr
	if p := f.get("port"); p != "" {
		hostport = net.JoinHostPort(addr, p)
	} else if strings.Contains(addr, ":") {
		hostport = "[" + addr + "]"
	}
	return Payload("ssh://" + url.PathEscape(user) + "@" + hostport), nil
}

func parseBool(s string) (value, ok bool) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "", "false", "no", "off", "0":
		return false, true
	case "true", "yes", "on", "1":
		return true, true
	}
	return false, false
}
