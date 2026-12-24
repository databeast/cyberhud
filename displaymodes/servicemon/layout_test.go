package servicemon

import (
	"fmt"
	"net/netip"
	"strconv"
	"strings"
	"testing"

	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
	"github.com/databeast/cyberhud/displaymodes/servicemon/source"
	"github.com/databeast/cyberhud/runtime/host"
)

// withPorts sets the policy to watch n ports, every other one down, the first
// labelled, and returns the reading that makes the rest so.
func withPorts(t *testing.T, n int) source.Reading {
	t.Helper()
	var list []string
	var ls []host.Listener
	for i := 0; i < n; i++ {
		port := 1000 + i*7
		entry := fmt.Sprintf("tcp/%d", port)
		if i == 0 {
			entry = "gateway-1=" + entry
		}
		list = append(list, entry)
		if i%2 == 0 {
			ls = append(ls, host.Listener{Proto: host.ProtoTCP, Addr: netip.IPv4Unspecified(), Port: host.Port(port), Process: "some-daemon"})
		}
	}
	pol := source.DefaultPolicy()
	if n > 0 {
		pol.Ports = strings.Join(list, ",")
	}
	SetPolicy(pol)
	t.Cleanup(ResetPolicy)
	return source.Reading{Listeners: ls, Web: 8080}
}

// hintsFor is the hints of a panel the size and capability a style declares.
func hintsFor(s style.Style[source.View]) textlayout.TextHints {
	req := s.Requirements()
	base := textlayout.DefaultBase()
	base.Capability = req.Capability
	return textlayout.Resolve(textlayout.HintSpec{Width: req.MinWidth, Height: req.MinHeight, Base: base})
}

func TestEveryStyleKeepsEveryRowInsideItsPanel(t *testing.T) {
	for _, n := range []int{1, 3, 12, 40} {
		reading := withPorts(t, n)
		for _, s := range servicemonRegistry.Enumerate() {
			hints := hintsFor(s)
			vd := buildViewAt(hints, reading, t0, &animator{})
			res := style.ResolveStyle(servicemonRegistry, hints, modeID, "")
			width := res.Context(hints).Layout(0).AvailableContentWidth()
			for _, r := range vd.Text.Rows {
				text := strings.TrimRight(r.Text, " ")
				if text == "" || !r.Font.Usable() {
					continue
				}
				// The bare port number is the last resort and may clip.
				if w := r.Font.TextWidth(text); w > width && !isBareNumber(text) && !isPageCounter(text) {
					t.Errorf("%s with %d ports: row %q is %dpx wide on a %dpx panel", s.ID().Name(), n, text, w, width)
				}
			}
		}
	}
}

// isBareNumber reports whether a row is a port number and nothing else.
func isBareNumber(text string) bool {
	_, err := strconv.Atoi(strings.TrimSpace(text))
	return err == nil
}

// isPageCounter reports whether a row is a page counter such as "1/4". In the
// bare-number form it is as wide as the rows above it.
func isPageCounter(text string) bool {
	a, b, ok := strings.Cut(strings.TrimSpace(text), "/")
	if !ok {
		return false
	}
	_, ea := strconv.Atoi(a)
	_, eb := strconv.Atoi(b)
	return ea == nil && eb == nil
}

func TestListPagesWhenPortsOutnumberRows(t *testing.T) {
	reading := withPorts(t, 12)
	hints := textlayout.Resolve(textlayout.HintSpec{Width: 128, Height: 64, Base: textlayout.DefaultBase()})
	vd := buildViewAt(hints, reading, t0, &animator{})
	if len(vd.Text.Rows) == 0 || !strings.Contains(vd.Text.Rows[len(vd.Text.Rows)-1].Text, "1/") {
		t.Fatalf("a list longer than the panel should end in a page counter, got rows %+v", vd.Text.Rows)
	}
}

func TestListShowsEveryPortWhenTheyFit(t *testing.T) {
	reading := withPorts(t, 3)
	hints := textlayout.Resolve(textlayout.HintSpec{Width: 480, Height: 320, Base: textlayout.DefaultBase()})
	vd := buildViewAt(hints, reading, t0, &animator{})
	if len(vd.Text.Rows) != 3 {
		t.Fatalf("rows = %d, want 3 and no page counter: %+v", len(vd.Text.Rows), vd.Text.Rows)
	}
}

func TestRowsCarryPortStateAndNames(t *testing.T) {
	reading := withPorts(t, 2)
	hints := textlayout.Resolve(textlayout.HintSpec{Width: 480, Height: 320, Base: textlayout.DefaultBase()})
	vd := buildViewAt(hints, reading, t0, &animator{})
	if len(vd.Text.Rows) != 2 {
		t.Fatalf("rows = %+v", vd.Text.Rows)
	}
	up, down := vd.Text.Rows[0].Text, vd.Text.Rows[1].Text
	for _, want := range []string{"1000/tcp", "gateway-1"} {
		if !strings.Contains(up, want) {
			t.Errorf("up row %q lacks %q", up, want)
		}
	}
	if !strings.Contains(down, "1007/tcp") {
		t.Errorf("down row %q lacks its port", down)
	}
	// The state is the LED's alone: no mark or state word in the text.
	for _, row := range []string{up, down} {
		if strings.ContainsAny(row, "+") || strings.Contains(row, "UP") || strings.Contains(row, "DOWN") {
			t.Errorf("row %q repeats the state in text", row)
		}
	}
	if len(vd.Sprites) < 2 {
		t.Errorf("sprites = %d, want an LED for each of the 2 rows", len(vd.Sprites))
	}
}

func TestUnreadHostSaysSo(t *testing.T) {
	hints := textlayout.Resolve(textlayout.HintSpec{Width: 240, Height: 240, Base: textlayout.DefaultBase()})
	vd := buildViewAt(hints, source.Reading{Err: host.ErrNoSockets}, t0, &animator{})
	if len(vd.Text.Rows) != 1 || vd.Text.Rows[0].Text != "no socket data" {
		t.Fatalf("unreadable host rows = %+v, want one saying \"no socket data\"", vd.Text.Rows)
	}
}
