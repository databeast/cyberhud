package source

import (
	"fmt"
	"sort"

	sharedcolor "github.com/databeast/cyberhud/display/style/color"
	"github.com/databeast/cyberhud/display/surface/texteffect"
	"github.com/databeast/cyberhud/runtime/host"
)

// SortOrder is how the list of ports is ordered on the panel.
type SortOrder string

// The orders of the list.
const (
	// SortPort orders by port number, TCP before UDP on the same number.
	SortPort SortOrder = "port"
	// SortConfig keeps the order the ports were listed in.
	SortConfig SortOrder = "config"
	// SortDownFirst puts the ports that are down first, each group by port.
	SortDownFirst SortOrder = "down-first"
)

// Status is what the host says about one watched port.
type Status struct {
	// Spec is the entry, its port resolved.
	Spec Spec
	// Up is whether a socket is bound to the port on a network interface.
	Up bool
	// Process is the process holding the socket, when the daemon may look.
	Process host.ProcessName
	// User owns the socket.
	User host.UserName
}

// Web is where cyberhudweb is set to listen.
type Web struct {
	Port host.Port
	// LAN is whether its address is reachable beyond this machine.
	LAN bool
}

// Evaluate is the status of each of specs against the sockets ls: up when a
// listener of the same protocol and port is bound to an address reachable from
// a network interface. A socket bound to loopback alone is down, unless
// loopbackUp. web resolves the web entry, and a weblan entry is left out while
// the web UI does not listen beyond loopback.
func Evaluate(specs []Spec, ls []host.Listener, web Web, loopbackUp bool) []Status {
	out := make([]Status, 0, len(specs))
	for _, spec := range specs {
		if spec.WebLAN && !web.LAN {
			continue
		}
		st := Status{Spec: spec.At(web.Port)}
		for _, l := range ls {
			if l.Proto != st.Spec.Proto || l.Port != st.Spec.Port {
				continue
			}
			if !l.Network() && !loopbackUp {
				continue
			}
			// With several sockets on the port, prefer one whose process is known.
			if !st.Up || (st.Process == "" && l.Process != "") {
				st.Up, st.Process, st.User = true, l.Process, l.User
			}
		}
		out = append(out, st)
	}
	return out
}

// Order sorts sts as o says. The input slice is left as it is.
func Order(sts []Status, o SortOrder) []Status {
	out := append([]Status(nil), sts...)
	if o == SortConfig {
		return out
	}
	downFirst := o == SortDownFirst
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if downFirst && a.Up != b.Up {
			return !a.Up
		}
		if a.Spec.Port != b.Spec.Port {
			return a.Spec.Port < b.Spec.Port
		}
		return a.Spec.Proto == host.ProtoTCP && b.Spec.Proto != host.ProtoTCP
	})
	return out
}

// Tint is the event a row is flagging, which a style turns into a color on
// the panels that have one.
type Tint int

const (
	// TintNone is a settled row.
	TintNone Tint = iota
	// TintUp is a port that has just come up.
	TintUp
	// TintDown is a port that has just gone down.
	TintDown
)

// Row is one port as a style places it: every cell already formatted, and
// scrambled while it resolves, so a style only decides which cells fit and
// where they go.
type Row struct {
	// Key identifies the port across frames.
	Key string
	// Port is the port number, with its protocol when the policy shows it.
	Port string
	// Num is the port number alone, for a panel too narrow for the protocol.
	Num string
	// Name is the label the user gave the port, else the process holding it.
	// It is empty when there is nothing to say.
	Name string
	// Up is whether the port is up, which a style shows as an LED.
	Up   bool
	Tint Tint
	// Fade is the row's own fade, for a change of state.
	Fade texteffect.Fade
	// Sweep is the scanline pass over the row after a change of state.
	Sweep texteffect.Progress
}

// RowOpts is the policy's say over what a row shows.
type RowOpts struct {
	Proto   bool
	Process bool
}

// UnknownProcess is the name of a port that is up whose holder the daemon may
// not look at, and whose owner is unknown too.
const UnknownProcess = "?"

// RowFor is the row for st, before any animation: the cells as they settle.
func RowFor(st Status, o RowOpts) Row {
	r := Row{
		Key:  st.Spec.Key(),
		Port: fmt.Sprintf("%d", st.Spec.Port),
		Num:  fmt.Sprintf("%d", st.Spec.Port),
		Up:   st.Up,
		Name: st.Spec.Label,
	}
	if o.Proto {
		r.Port = fmt.Sprintf("%d/%s", st.Spec.Port, st.Spec.Proto)
	}
	if r.Name == "" && st.Up && o.Process {
		r.Name = ProcessCell(st)
	}
	return r
}

// ProcessCell names what holds a port that is up: its process, else its owner
// in parentheses when the process is out of the daemon's sight, else "?".
func ProcessCell(st Status) string {
	switch {
	case st.Process != "":
		return string(st.Process)
	case st.User != "":
		return "(" + string(st.User) + ")"
	}
	return UnknownProcess
}

// View is everything a servicemon style needs to place one frame: the ports,
// the page of them to show, and what to say when there are none. A style never
// reads the host, the clock or the policy.
type View struct {
	// Rows are every watched port, in order. The style decides how many fit a
	// page.
	Rows []Row
	// Page is the page to show, counting from zero. A style clamps it to the
	// pages its own row count makes.
	Page int
	// PageFade fades the whole page, for the change from one page to the next.
	PageFade texteffect.Fade
	// Empty is what to say when there is nothing to list, longest wording
	// first; a style uses the first that fits.
	Empty []string
	// Accent colors the corner brackets.
	Accent sharedcolor.AccentName
	// Brackets draws the corner brackets.
	Brackets bool
}

// Wording of the empty list, longest first.
var (
	EmptyNoPorts  = []string{"no ports", "none", "0"}
	EmptyNoSource = []string{"no socket data", "no data", "n/a"}
)

// PageFooter is the page counter, such as "2/3".
func PageFooter(page, pages int) string { return fmt.Sprintf("%d/%d", page+1, pages) }
