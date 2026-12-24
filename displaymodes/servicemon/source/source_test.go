package source

import (
	"fmt"
	"net/netip"
	"strings"
	"testing"

	"github.com/databeast/cyberhud/runtime/host"
)

func TestParsePorts(t *testing.T) {
	got, err := ParsePorts("ssh=tcp/22, 443 ,udp/53,dns2=UDP/5353,cyberhudweb=tcp/cyberhudweb")
	if err != nil {
		t.Fatal(err)
	}
	want := []Spec{
		{Label: "ssh", Proto: host.ProtoTCP, Port: 22},
		{Proto: host.ProtoTCP, Port: 443},
		{Proto: host.ProtoUDP, Port: 53},
		{Label: "dns2", Proto: host.ProtoUDP, Port: 5353},
		{Label: "cyberhudweb", Proto: host.ProtoTCP, Web: true},
	}
	if len(got) != len(want) {
		t.Fatalf("got %d entries, want %d: %+v", len(got), len(want), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("entry %d = %+v, want %+v", i, got[i], want[i])
		}
	}
}

func TestParsePortsRejects(t *testing.T) {
	long := strings.Repeat("a", MaxLabel+1)
	var many []string
	for i := 1; i <= MaxPorts+1; i++ {
		many = append(many, fmt.Sprintf("tcp/%d", i))
	}
	for _, text := range []string{
		"", " , ", "tcp/0", "tcp/65536", "tcp/x", "sctp/22", "=tcp/22", "a b=tcp/22", "caf\u00e9=tcp/22",
		long + "=tcp/22", "tcp/22,22", "udp/cyberhudweb", "tcp/cyberhudweb,x=cyberhudweb", strings.Join(many, ","),
	} {
		if _, err := ParsePorts(text); err == nil {
			t.Errorf("ParsePorts(%q) accepted", text)
		}
	}
}

func TestDefaultPortsParse(t *testing.T) {
	if _, err := ParsePorts(DefaultPorts); err != nil {
		t.Fatalf("the default list does not parse: %v", err)
	}
}

func listener(proto host.Proto, addr string, port host.Port, process host.ProcessName) host.Listener {
	return host.Listener{Proto: proto, Addr: netip.MustParseAddr(addr), Port: port, Process: process, User: "root"}
}

func TestEvaluate(t *testing.T) {
	specs, _ := ParsePorts("tcp/22,tcp/8080,udp/53,tcp/cyberhudweb,tcp/9000")
	ls := []host.Listener{
		listener(host.ProtoTCP, "0.0.0.0", 22, "sshd"),
		listener(host.ProtoTCP, "127.0.0.1", 8080, "cyberhudweb"),
		listener(host.ProtoUDP, "::", 53, ""),
		listener(host.ProtoTCP, "127.0.0.1", 9000, "dev"),
		listener(host.ProtoTCP, "192.168.1.5", 9000, ""),
		listener(host.ProtoTCP, "192.168.1.5", 9000, "app"),
	}
	got := Evaluate(specs, ls, Web{Port: 8080}, false)
	wantUp := []bool{true, false, true, false, true}
	for i, st := range got {
		if st.Up != wantUp[i] {
			t.Errorf("%s: up = %v, want %v", st.Spec.Key(), st.Up, wantUp[i])
		}
	}
	if got[0].Process != "sshd" {
		t.Errorf("port 22 process = %q, want sshd", got[0].Process)
	}
	if got[2].Process != "" || got[2].User != "root" {
		t.Errorf("udp 53 = %+v, want no process and owner root", got[2])
	}
	if got[4].Process != "app" {
		t.Errorf("port 9000 process = %q, want the listener whose process is known", got[4].Process)
	}
	if got[3].Spec.Port != 8080 {
		t.Errorf("the web entry resolved to port %d, want 8080", got[3].Spec.Port)
	}

	loop := Evaluate(specs, ls, Web{Port: 8080}, true)
	if !loop[1].Up || !loop[3].Up {
		t.Errorf("with loopback counting, 8080 should be up: %+v", loop)
	}
}

func TestOrder(t *testing.T) {
	specs, _ := ParsePorts("udp/53,tcp/443,tcp/22,tcp/53")
	sts := Evaluate(specs, []host.Listener{listener(host.ProtoTCP, "::", 443, "nginx")}, Web{Port: 8080}, false)
	keys := func(o SortOrder) string {
		var k []string
		for _, st := range Order(sts, o) {
			k = append(k, st.Spec.Key())
		}
		return strings.Join(k, " ")
	}
	if got, want := keys(SortPort), "tcp/22 tcp/53 udp/53 tcp/443"; got != want {
		t.Errorf("port order = %q, want %q", got, want)
	}
	if got, want := keys(SortConfig), "udp/53 tcp/443 tcp/22 tcp/53"; got != want {
		t.Errorf("config order = %q, want %q", got, want)
	}
	if got, want := keys(SortDownFirst), "tcp/22 tcp/53 udp/53 tcp/443"; got != want {
		t.Errorf("down-first order = %q, want %q", got, want)
	}
	if sts[0].Spec.Key() != "udp/53" {
		t.Error("Order reordered its input")
	}
}

func TestRowFor(t *testing.T) {
	up := Status{Spec: Spec{Proto: host.ProtoTCP, Port: 22}, Up: true, Process: "sshd"}
	r := RowFor(up, RowOpts{Proto: true, Process: true})
	if r.Port != "22/tcp" || r.Num != "22" || r.Name != "sshd" || !r.Up {
		t.Errorf("up row = %+v", r)
	}
	if r := RowFor(up, RowOpts{}); r.Port != "22" || r.Name != "" {
		t.Errorf("row without proto or process = %+v, want bare port and no name", r)
	}
	labelled := up
	labelled.Spec.Label = "ssh"
	if r := RowFor(labelled, RowOpts{Process: true}); r.Name != "ssh" {
		t.Errorf("a label should replace the process name, got %q", r.Name)
	}
	hidden := Status{Spec: Spec{Proto: host.ProtoTCP, Port: 80}, Up: true, User: "www-data"}
	if r := RowFor(hidden, RowOpts{Process: true}); r.Name != "(www-data)" {
		t.Errorf("a process out of sight should show its owner, got %q", r.Name)
	}
	if r := RowFor(Status{Spec: Spec{Proto: host.ProtoTCP, Port: 80}, Up: true}, RowOpts{Process: true}); r.Name != UnknownProcess {
		t.Errorf("an unknown holder should show %q, got %q", UnknownProcess, r.Name)
	}
	down := Status{Spec: Spec{Proto: host.ProtoTCP, Port: 25}}
	if r := RowFor(down, RowOpts{Process: true}); r.Name != "" || r.Up {
		t.Errorf("down row = %+v", r)
	}
	down.Spec.Label = "mail"
	if r := RowFor(down, RowOpts{}); r.Name != "mail" {
		t.Errorf("a down port keeps its label, got %q", r.Name)
	}
}

func TestWebLANEntryIsListedOnlyWhileTheWebUIListensBeyondLoopback(t *testing.T) {
	specs, err := ParsePorts("ssh=tcp/22,cyberhudweb=tcp/cyberhudweb-lan")
	if err != nil {
		t.Fatal(err)
	}
	if !specs[1].Web || !specs[1].WebLAN {
		t.Fatalf("weblan entry = %+v", specs[1])
	}
	if got := Evaluate(specs, nil, Web{Port: 8080}, false); len(got) != 1 {
		t.Errorf("web UI on loopback: %d entries, want only ssh", len(got))
	}
	got := Evaluate(specs, nil, Web{Port: 9000, LAN: true}, false)
	if len(got) != 2 || got[1].Spec.Port != 9000 {
		t.Errorf("web UI on the LAN: %+v, want ssh and port 9000", got)
	}
	plain, _ := ParsePorts("tcp/cyberhudweb")
	if got := Evaluate(plain, nil, Web{Port: 8080}, false); len(got) != 1 {
		t.Errorf("the plain web entry is always listed, got %d entries", len(got))
	}
	if _, err := ParsePorts("tcp/cyberhudweb,tcp/cyberhudweb-lan"); err == nil {
		t.Error("cyberhudweb and cyberhudweb-lan name the same port and should not both be accepted")
	}
}

func TestPolicyDefaultsAreValid(t *testing.T) {
	p := DefaultPolicy()
	if got := len(p.Specs()); got != 2 {
		t.Errorf("default policy lists %d ports, want 2", got)
	}
	p.Ports = "not a list"
	if got := len(p.Specs()); got != 2 {
		t.Errorf("an invalid stored list should read as the default, got %d entries", got)
	}
	if got := p.PageFor(false); got != SlowPageFloor {
		t.Errorf("slow page = %v, want %v", got, SlowPageFloor)
	}
}
