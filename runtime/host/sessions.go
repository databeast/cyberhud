package host

import (
	"errors"
	"sort"
	"time"
)

// SessionID names a login session: logind's session id such as "12" or "c1",
// or the TTY line when the host has no logind.
type SessionID string

// UserName is the account a session belongs to.
type UserName string

// TTYName is a session's terminal without the "/dev/" prefix, such as "pts/0"
// or "tty1". It is empty for a session with no terminal.
type TTYName string

// RemoteHost is where a remote session came from: the host name or address
// the login arrived from, such as "192.168.1.20".
type RemoteHost string

// ErrNoSessions is the error of Sessions and WatchSessions when the host has
// no source of login sessions to read or watch.
var ErrNoSessions = errors.New("host: no login session source")

// Session is one logged-in user session, as the `w` command lists it.
type Session struct {
	ID   SessionID
	User UserName
	TTY  TTYName
	// Remote is true for a session that arrived over the network (ssh), and
	// false for one at the machine's own console.
	Remote bool
	// From is the host a remote session came from; empty when it is not known,
	// and for a local session.
	From RemoteHost
	// Since is when the session began.
	Since time.Time
	// LastInput is when the session's terminal was last used, which is what
	// `w` reports as idle time. It is zero when the host cannot tell.
	LastInput time.Time
}

// Idle returns how long the session's terminal has gone unused as of now, and
// false when that is not known.
func (s Session) Idle(now time.Time) (time.Duration, bool) {
	if s.LastInput.IsZero() {
		return 0, false
	}
	return max(now.Sub(s.LastInput), 0), true
}

// Age returns how long the session has been logged in as of now, and false
// when its start is not known.
func (s Session) Age(now time.Time) (time.Duration, bool) {
	if s.Since.IsZero() {
		return 0, false
	}
	return max(now.Sub(s.Since), 0), true
}

// sortSessions orders sessions oldest first, then by id, so a list read twice
// from an unchanged host is identical.
func sortSessions(s []Session) {
	sort.SliceStable(s, func(i, j int) bool {
		if !s[i].Since.Equal(s[j].Since) {
			return s[i].Since.Before(s[j].Since)
		}
		return s[i].ID < s[j].ID
	})
}
