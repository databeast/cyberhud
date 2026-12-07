package source

import (
	"strings"
	"testing"
)

func scriptedHost() Host {
	return Host{
		Hostname: func() string { return "deck" },
		IP:       func() string { return "192.168.1.20" },
		SSID:     func() string { return "CyberNet" },
		User:     func() string { return "pi" },
	}
}

func TestKindPayloads(t *testing.T) {
	defer SetHostForTest(scriptedHost())()
	tests := []struct {
		name   string
		kind   Kind
		fields map[string]string
		want   string
	}{
		{"text", KindText, map[string]string{"text": "hello"}, "hello"},
		{"url adds scheme", KindURL, map[string]string{"url": "example.com/a"}, "https://example.com/a"},
		{"url keeps scheme", KindURL, map[string]string{"url": "http://example.com"}, "http://example.com"},
		{"wifi secured", KindWiFi, map[string]string{"ssid": "Guest", "password": "pw"}, "WIFI:T:WPA;S:Guest;P:pw;;"},
		{"wifi open", KindWiFi, map[string]string{"ssid": "Cafe"}, "WIFI:T:nopass;S:Cafe;;"},
		{"wifi escapes", KindWiFi, map[string]string{"ssid": "a;b", "password": `p:"q`}, `WIFI:T:WPA;S:a\;b;P:p\:\"q;;`},
		{"wifi hidden", KindWiFi, map[string]string{"ssid": "H", "password": "x", "hidden": "true"}, "WIFI:T:WPA;S:H;P:x;H:true;;"},
		{"totp", KindTOTP, map[string]string{"secret": "jbsw y3dp-ehpk3pxp", "account": "me@x.com", "issuer": "Acme Co"},
			"otpauth://totp/Acme%20Co:me@x.com?issuer=Acme+Co&secret=JBSWY3DPEHPK3PXP"},
		{"host-url", KindHostURL, map[string]string{"port": "8080", "path": "ui"}, "http://192.168.1.20:8080/ui"},
		{"host-url bare", KindHostURL, nil, "http://192.168.1.20"},
		{"host-wifi", KindHostWiFi, map[string]string{"password": "pw"}, "WIFI:T:WPA;S:CyberNet;P:pw;;"},
		{"host-wifi ssid override", KindHostWiFi, map[string]string{"ssid": "Other"}, "WIFI:T:nopass;S:Other;;"},
		{"host-ssh", KindHostSSH, map[string]string{"port": "2222"}, "ssh://pi@192.168.1.20:2222"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			spec, ok := LookupKind(tc.kind)
			if !ok {
				t.Fatalf("no kind %s", tc.kind)
			}
			got, err := spec.Build(tc.fields)
			if err != nil {
				t.Fatalf("Build: %v", err)
			}
			if string(got) != tc.want {
				t.Fatalf("payload = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestVCardPayload(t *testing.T) {
	spec, _ := LookupKind(KindVCard)
	got, err := spec.Build(map[string]string{"name": "Ada Lovelace", "email": "ada@x.org"})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"BEGIN:VCARD", "N:Lovelace;Ada;;;", "FN:Ada Lovelace", "EMAIL:ada@x.org", "END:VCARD"} {
		if !strings.Contains(string(got), want) {
			t.Errorf("vcard missing %q:\n%s", want, got)
		}
	}
}

func TestKindErrors(t *testing.T) {
	defer SetHostForTest(Host{
		Hostname: func() string { return "unknown" },
		IP:       func() string { return "" },
		SSID:     func() string { return "" },
		User:     func() string { return "pi" },
	})()
	tests := []struct {
		name   string
		kind   Kind
		fields map[string]string
		want   string
	}{
		{"missing required", KindWiFi, nil, "needs ssid"},
		{"unknown field", KindText, map[string]string{"text": "x", "bogus": "1"}, "unknown field bogus"},
		{"bad url", KindURL, map[string]string{"url": "https://"}, "not a valid url"},
		{"bad secret", KindTOTP, map[string]string{"secret": "not base32!", "account": "a"}, "not base32"},
		{"bad security", KindWiFi, map[string]string{"ssid": "x", "security": "WPA3"}, "security must be"},
		{"host-wifi off wifi", KindHostWiFi, nil, "not on wifi"},
		{"host-url no address", KindHostURL, nil, "no network address"},
		{"host-url bad port", KindHostURL, map[string]string{"port": "99999"}, "port must be"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			spec, _ := LookupKind(tc.kind)
			_, err := spec.Build(tc.fields)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("err = %v, want containing %q", err, tc.want)
			}
		})
	}
}

func TestEncodeSizes(t *testing.T) {
	m, err := Encode("hi", ECMedium)
	if err != nil || m.N != 21 {
		t.Fatalf("short payload: N=%d err=%v, want version 1 (21)", m.N, err)
	}
	// The three finder patterns are always dark at their corners.
	if !m.Dark(0, 0) || !m.Dark(m.N-1, 0) || !m.Dark(0, m.N-1) {
		t.Fatal("finder pattern corners are not dark")
	}
	if _, err := Encode(Payload(strings.Repeat("x", 4000)), ECHigh); err == nil {
		t.Fatal("expected an over-capacity payload to fail")
	}
}

func TestPolicyRoundTrip(t *testing.T) {
	p := DefaultPolicy()
	p.Codes = []Code{{Label: "Guest WiFi", Kind: KindWiFi, Fields: map[string]string{"ssid": "G", "password": "p"}}}
	got := ParseCodes(p.ToMap()["codes"])
	if len(got) != 1 || got[0].Label != "Guest WiFi" || got[0].Fields["password"] != "p" {
		t.Fatalf("round trip lost the code: %+v", got)
	}
}
