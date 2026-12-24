package users

import (
	"strings"
	"testing"
	"time"

	"github.com/databeast/cyberhud/display/style"
	"github.com/databeast/cyberhud/display/surface/textlayout"
	"github.com/databeast/cyberhud/displaymodes/users/source"
	"github.com/databeast/cyberhud/runtime/host"
)

// manySessions is n sessions, the first at the console and the rest remote
// from hosts of varying length.
func manySessions(n int) []host.Session {
	hosts := []string{"192.168.1.20", "10.0.0.5", "build.example.net", "2001:db8::1c2"}
	out := make([]host.Session, 0, n)
	for i := 0; i < n; i++ {
		s := host.Session{
			ID: host.SessionID(string(rune('a' + i))), User: host.UserName("user" + string(rune('a'+i))), TTY: "pts/0",
			Remote: i > 0, Since: t0.Add(-time.Duration(i+1) * time.Hour), LastInput: t0.Add(-time.Duration(i) * time.Minute),
		}
		if s.Remote {
			s.From = host.RemoteHost(hosts[i%len(hosts)])
		} else {
			s.TTY = "tty1"
		}
		out = append(out, s)
	}
	return out
}

// hintsFor is the hints of a panel the size and capability a style declares.
func hintsFor(s style.Style[source.View]) textlayout.TextHints {
	req := s.Requirements()
	base := textlayout.DefaultBase()
	base.Capability = req.Capability
	return textlayout.Resolve(textlayout.HintSpec{Width: req.MinWidth, Height: req.MinHeight, Base: base})
}

func TestEveryStyleKeepsEveryRowInsideItsPanel(t *testing.T) {
	for _, n := range []int{0, 1, 3, 12} {
		for _, s := range usersRegistry.Enumerate() {
			hints := hintsFor(s)
			vd := buildViewAt(hints, source.Reading{Sessions: manySessions(n)}, t0, &animator{})
			res := style.ResolveStyle(usersRegistry, hints, modeID, "")
			width := res.Context(hints).Layout(0).AvailableContentWidth()
			for _, r := range vd.Text.Rows {
				text := strings.TrimRight(r.Text, " ")
				if text == "" || !r.Font.Usable() {
					continue
				}
				if w := r.Font.TextWidth(text); w > width && !singleUserColumn(text) {
					t.Errorf("%s with %d sessions: row %q is %dpx wide on a %dpx panel", s.ID().Name(), n, text, w, width)
				}
			}
		}
	}
}

// singleUserColumn reports whether a row is one word: the user-only form,
// which is the last resort and may clip a name longer than the panel.
func singleUserColumn(text string) bool { return !strings.Contains(text, " ") }

func TestListPagesWhenSessionsOutnumberRows(t *testing.T) {
	hints := textlayout.Resolve(textlayout.HintSpec{Width: 128, Height: 64, Base: textlayout.DefaultBase()})
	vd := buildViewAt(hints, source.Reading{Sessions: manySessions(12)}, t0, &animator{})
	if len(vd.Text.Rows) == 0 || !strings.Contains(vd.Text.Rows[len(vd.Text.Rows)-1].Text, "1/") {
		t.Fatalf("a list longer than the panel should end in a page counter, got rows %+v", vd.Text.Rows)
	}
}

func TestListShowsEverySessionWhenTheyFit(t *testing.T) {
	hints := textlayout.Resolve(textlayout.HintSpec{Width: 480, Height: 320, Base: textlayout.DefaultBase()})
	vd := buildViewAt(hints, source.Reading{Sessions: manySessions(3)}, t0, &animator{})
	if len(vd.Text.Rows) != 3 {
		t.Fatalf("rows = %d, want 3 and no page counter: %+v", len(vd.Text.Rows), vd.Text.Rows)
	}
}

func TestEmptyListSays(t *testing.T) {
	hints := textlayout.Resolve(textlayout.HintSpec{Width: 240, Height: 240, Base: textlayout.DefaultBase()})
	vd := buildViewAt(hints, source.Reading{}, t0, &animator{})
	if len(vd.Text.Rows) != 1 || vd.Text.Rows[0].Text != "no sessions" {
		t.Fatalf("empty list rows = %+v, want one saying \"no sessions\"", vd.Text.Rows)
	}
	vd = buildViewAt(hints, source.Reading{Err: host.ErrNoSessions}, t0, &animator{})
	if len(vd.Text.Rows) != 1 || vd.Text.Rows[0].Text != "no session data" {
		t.Fatalf("unreadable host rows = %+v, want one saying \"no session data\"", vd.Text.Rows)
	}
}
