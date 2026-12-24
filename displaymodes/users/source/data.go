package source

import (
	"fmt"
	"time"

	"github.com/databeast/cyberhud/display/surface/texteffect"
	"github.com/databeast/cyberhud/runtime/host"
)

// Tint is the event a row is flagging, which a style turns into a color on
// the panels that have one.
type Tint int

const (
	// TintNone is a settled row.
	TintNone Tint = iota
	// TintLogin is a session that has just logged in.
	TintLogin
	// TintLogout is a session that has just logged out and is on its way off
	// the list.
	TintLogout
)

// Row is one session as a style places it: every cell already formatted, and
// scrambled while it resolves, so a style only decides which cells fit and
// where they go. A cell with nothing to say is "-".
type Row struct {
	User string
	// From is the host a remote session came from, or the terminal of a
	// local one.
	From string
	// Idle is how long the session's terminal has gone unused, and Age how
	// long the session has been logged in, each as FormatSpan writes it.
	Idle string
	Age  string
	// Local is a session at the machine's own console. Styles dim it where the
	// panel has a level to dim to.
	Local bool
	Tint  Tint
	// Fade is the row's own fade: in as it logs in, out as it logs out.
	Fade texteffect.Fade
}

// View is everything a users style needs to place one frame: the sessions,
// the page of them to show, and what to say when there are none. A style never
// reads the host, the clock or the policy.
type View struct {
	// Rows are every session, oldest first. The style decides how many fit a
	// page.
	Rows []Row
	// Page is the page to show, counting from zero. A style clamps it to the
	// pages its own row count makes.
	Page int
	// PageFade fades the whole page, for the change from one page to the next.
	PageFade texteffect.Fade
	// Empty is what to say when there are no sessions, longest wording first;
	// a style uses the first that fits.
	Empty []string
}

// Wording of the empty list, longest first.
var (
	EmptyNoSessions = []string{"no sessions", "none", "0"}
	EmptyNoSource   = []string{"no session data", "no data", "n/a"}
)

// PageFooter is the page counter, such as "2/3".
func PageFooter(page, pages int) string { return fmt.Sprintf("%d/%d", page+1, pages) }

// Unknown is the cell for a value the host cannot tell.
const Unknown = "-"

// FormatSpan writes a duration compactly for a narrow column: "<1m", "42m",
// "5h", "12d". Minutes are the finest unit, so a slow panel is not redrawn
// every second.
func FormatSpan(d time.Duration) string {
	switch {
	case d < time.Minute:
		return "<1m"
	case d < time.Hour:
		return fmt.Sprintf("%dm", int(d/time.Minute))
	case d < 48*time.Hour:
		return fmt.Sprintf("%dh", int(d/time.Hour))
	default:
		return fmt.Sprintf("%dd", int(d/(24*time.Hour)))
	}
}

// RowFor is the row for session s as of now, before any animation: the cells
// as they settle.
func RowFor(s host.Session, now time.Time) Row {
	r := Row{User: string(s.User), From: Unknown, Idle: Unknown, Age: Unknown, Local: !s.Remote}
	if r.User == "" {
		r.User = Unknown
	}
	switch {
	case s.From != "":
		r.From = string(s.From)
	case s.TTY != "":
		r.From = string(s.TTY)
	}
	if d, ok := s.Idle(now); ok {
		r.Idle = FormatSpan(d)
	}
	if d, ok := s.Age(now); ok {
		r.Age = FormatSpan(d)
	}
	return r
}
