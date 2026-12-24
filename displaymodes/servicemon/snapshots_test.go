package servicemon_test

import (
	"net/netip"
	"testing"
	"time"

	"github.com/databeast/cyberhud/displaymodes/servicemon"
	"github.com/databeast/cyberhud/displaymodes/servicemon/source"
	"github.com/databeast/cyberhud/internal/snapshot"
	"github.com/databeast/cyberhud/runtime/host"
)

// bound is a socket as the host lists it.
func bound(proto host.Proto, addr string, port host.Port, process host.ProcessName) host.Listener {
	return host.Listener{Proto: proto, Addr: netip.MustParseAddr(addr), Port: port, Process: process, User: "root"}
}

// The sockets of the story. Every port the policy lists but these do not cover
// is down; 3306 is bound to loopback alone, so it is down too.
var (
	sockSSH   = bound(host.ProtoTCP, "0.0.0.0", 22, "sshd")
	sockDNS   = bound(host.ProtoUDP, "::", 53, "dnsmasq")
	sockHTTP  = bound(host.ProtoTCP, "::", 80, "nginx")
	sockWeb   = bound(host.ProtoTCP, "0.0.0.0", 8080, "cyberhudweb")
	sockMQTT  = bound(host.ProtoTCP, "0.0.0.0", 1883, "mosquitto")
	sockMDNS  = bound(host.ProtoUDP, "0.0.0.0", 5353, "avahi-daemon")
	sockMySQL = bound(host.ProtoTCP, "127.0.0.1", 3306, "mysqld")
)

// snapshotPolicy watches a mix of ports: up, down, labelled and not, TCP and UDP.
func snapshotPolicy() source.Policy {
	p := source.DefaultPolicy()
	p.Ports = "ssh=tcp/22,cyberhudweb=tcp/cyberhudweb,http=tcp/80,tcp/443,dns=udp/53,tcp/3306,mqtt=tcp/1883,udp/5353"
	return p
}

// stillReading is the reading every style's PNG shows.
func stillReading() source.Reading {
	return source.Reading{
		Listeners: []host.Listener{sockSSH, sockDNS, sockHTTP, sockWeb, sockMQTT, sockMDNS, sockMySQL},
		Web:       8080,
	}
}

// The length of the story GIF, in frames of storyStep.
const (
	storyFrames = 140
	storyStep   = 100 * time.Millisecond
)

// storyReading is the reading at frame n of the story: mosquitto is down, comes
// up, and then nginx goes down.
func storyReading(n int) source.Reading {
	ls := []host.Listener{sockSSH, sockDNS, sockWeb, sockMDNS, sockMySQL}
	if n < 100 {
		ls = append(ls, sockHTTP)
	}
	if n >= 30 {
		ls = append(ls, sockMQTT)
	}
	return source.Reading{Listeners: ls, Web: 8080}
}

// snapshotMode is the servicemon snapshots: every style at its own panel size
// over the still reading, and the story on a color panel as a GIF.
func snapshotMode() snapshot.Mode {
	var frame int
	return snapshot.Mode{
		ID:     "servicemon",
		Styles: snapshot.FromStyles(servicemon.RegistryStyles()),
		Reset: func() {
			servicemon.SetScript(nil)
			servicemon.ResetPolicy()
		},
		Prepare: func(snapshot.StyleInfo) func() {
			return func() {
				servicemon.SetPolicy(snapshotPolicy())
				servicemon.SetScript(stillReading)
			}
		},
		GIFs: []snapshot.GIFSpec{{Style: "color-fast-240x240", Options: []snapshot.SnapshotOption{
			snapshot.WithFrameCount(storyFrames),
			snapshot.WithFrameInterval(storyStep),
			snapshot.WithPreRender(func() {
				frame = 0
				servicemon.SetPolicy(snapshotPolicy())
				servicemon.SetScript(func() source.Reading { return storyReading(frame) })
			}),
			snapshot.WithBeforeFrame(func(n int) { frame = n }),
		}}},
	}
}

func TestSnapshotsPNG(t *testing.T) { snapshot.Run(t, snapshotMode()) }

func TestSnapshotsGIF(t *testing.T) { snapshot.RunGIFs(t, snapshotMode()) }
