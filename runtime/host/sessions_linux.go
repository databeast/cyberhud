//go:build linux

package host

import (
	"context"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/godbus/dbus/v5"
)

// The logind D-Bus names this file uses.
const (
	logindService  = "org.freedesktop.login1"
	logindPath     = "/org/freedesktop/login1"
	logindManager  = "org.freedesktop.login1.Manager"
	logindSession  = "org.freedesktop.login1.Session"
	dbusGetAll     = "org.freedesktop.DBus.Properties.GetAll"
	dbusNameOwned  = "org.freedesktop.DBus.NameHasOwner"
	logindTimeout  = 2 * time.Second
	logindRetry    = 5 * time.Second
	logindClassOK  = "user"
	logindClosing  = "closing"
	utmpPath       = "/run/utmp"
	devRoot        = "/dev"
	utmpUserProc   = 7 // ut_type USER_PROCESS
	utmpRecordSize = 384
)

// Sessions lists the login sessions on the host, oldest first. It asks
// logind over the system bus, which knows the remote host and start of every
// session, and falls back to the utmp file on a host without logind. It
// returns ErrNoSessions, wrapped with the cause, when neither can be read.
//
// The daemon runs as the unprivileged cyberhud account. logind's default bus
// policy lets any account list sessions and read their properties.
func Sessions() ([]Session, error) {
	list, err := logindSessions()
	if err == nil {
		return list, nil
	}
	list, uerr := utmpSessions(utmpPath, devRoot)
	if uerr != nil {
		return nil, fmt.Errorf("%w: logind: %v; utmp: %v", ErrNoSessions, err, uerr)
	}
	return list, nil
}

// logindEntry is one row of logind's ListSessions reply, (susso).
type logindEntry struct {
	ID   string
	UID  uint32
	User string
	Seat string
	Path dbus.ObjectPath
}

// logindSessions reads every user session from logind.
func logindSessions() ([]Session, error) {
	conn, err := dbus.SystemBus()
	if err != nil {
		return nil, fmt.Errorf("system bus: %w", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), logindTimeout)
	defer cancel()
	var entries []logindEntry
	if err := conn.Object(logindService, logindPath).CallWithContext(ctx, logindManager+".ListSessions", 0).Store(&entries); err != nil {
		return nil, fmt.Errorf("list sessions: %w", err)
	}
	var out []Session
	for _, e := range entries {
		var props map[string]dbus.Variant
		if err := conn.Object(logindService, e.Path).CallWithContext(ctx, dbusGetAll, 0, logindSession).Store(&props); err != nil {
			// The session ended between the list and the read.
			continue
		}
		if s, ok := sessionFromProps(props, devRoot); ok {
			out = append(out, s)
		}
	}
	sortSessions(out)
	return out, nil
}

// sessionFromProps builds a Session from logind's properties of one session.
// It returns false for a session that is not a person's: a login greeter, a
// lock screen, or a session already closing.
func sessionFromProps(props map[string]dbus.Variant, dev string) (Session, bool) {
	if stringProp(props, "Class") != logindClassOK || stringProp(props, "State") == logindClosing {
		return Session{}, false
	}
	s := Session{
		ID:     SessionID(stringProp(props, "Id")),
		User:   UserName(stringProp(props, "Name")),
		TTY:    TTYName(strings.TrimPrefix(stringProp(props, "TTY"), "/dev/")),
		Remote: boolProp(props, "Remote"),
		From:   RemoteHost(stringProp(props, "RemoteHost")),
	}
	if usec, ok := props["Timestamp"].Value().(uint64); ok && usec > 0 {
		s.Since = time.UnixMicro(int64(usec))
	}
	s.LastInput = ttyLastInput(dev, s.TTY)
	return s, true
}

// ttyLastInput is when the terminal tty was last read from, which is the idle
// clock `w` uses, or the zero time when there is no such terminal.
func ttyLastInput(dev string, tty TTYName) time.Time {
	name := string(tty)
	if name == "" || strings.HasPrefix(name, "/") || strings.Contains(name, "..") {
		return time.Time{}
	}
	info, err := os.Stat(filepath.Join(dev, name))
	if err != nil {
		return time.Time{}
	}
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return time.Time{}
	}
	return time.Unix(int64(st.Atim.Sec), int64(st.Atim.Nsec))
}

// utmpSessions reads the login sessions out of a utmp file.
func utmpSessions(path, dev string) ([]Session, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	out := parseUtmp(data, dev)
	sortSessions(out)
	return out, nil
}

// parseUtmp reads the user-process records of a glibc utmp file: 384-byte
// records in the machine's byte order, as the C struct utmp lays them out.
func parseUtmp(data []byte, dev string) []Session {
	var out []Session
	for off := 0; off+utmpRecordSize <= len(data); off += utmpRecordSize {
		rec := data[off : off+utmpRecordSize]
		if int16(binary.NativeEndian.Uint16(rec[0:2])) != utmpUserProc {
			continue
		}
		line := utmpString(rec[8:40])
		user := utmpString(rec[44:76])
		host := utmpString(rec[76:332])
		if user == "" {
			continue
		}
		s := Session{
			ID:   SessionID(line),
			User: UserName(user),
			TTY:  TTYName(line),
			// An X display such as ":0" is the console, not a remote login.
			Remote: host != "" && !strings.HasPrefix(host, ":"),
		}
		if s.Remote {
			s.From = RemoteHost(host)
		}
		if sec := int32(binary.NativeEndian.Uint32(rec[340:344])); sec > 0 {
			s.Since = time.Unix(int64(sec), 0)
		}
		s.LastInput = ttyLastInput(dev, s.TTY)
		out = append(out, s)
	}
	return out
}

// utmpString is the NUL-terminated string at the start of b.
func utmpString(b []byte) string {
	for i, c := range b {
		if c == 0 {
			b = b[:i]
			break
		}
	}
	return strings.TrimSpace(string(b))
}

// WatchSessions calls notify whenever logind starts or ends a session, from a
// goroutine of its own, until the returned stop function is called. A
// notification means "read Sessions again"; it carries no data. It returns
// ErrNoSessions, wrapped with the cause, when logind is not reachable, in
// which case the caller polls Sessions instead.
//
// If the bus connection later drops, for example when logind restarts, the
// watch reconnects and notifies once it is back.
func WatchSessions(notify func()) (stop func(), err error) {
	w, err := openLogindWatch()
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrNoSessions, err)
	}
	done := make(chan struct{})
	go func() {
		for {
			w.run(notify, done)
			w.close()
			for {
				select {
				case <-done:
					return
				case <-time.After(logindRetry):
				}
				nw, err := openLogindWatch()
				if err != nil {
					continue
				}
				w = nw
				notify()
				break
			}
		}
	}()
	var once sync.Once
	return func() { once.Do(func() { close(done) }) }, nil
}

// logindWatch is a private bus connection subscribed to logind's session
// signals.
type logindWatch struct {
	conn    *dbus.Conn
	signals chan *dbus.Signal
}

// openLogindWatch connects to the system bus and subscribes to SessionNew and
// SessionRemoved, after checking that logind is there to send them.
func openLogindWatch() (*logindWatch, error) {
	conn, err := dbus.ConnectSystemBus()
	if err != nil {
		return nil, fmt.Errorf("system bus: %w", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), logindTimeout)
	defer cancel()
	var owned bool
	if err := conn.BusObject().CallWithContext(ctx, dbusNameOwned, 0, logindService).Store(&owned); err != nil || !owned {
		conn.Close()
		return nil, fmt.Errorf("logind is not running")
	}
	for _, member := range []string{"SessionNew", "SessionRemoved"} {
		err := conn.AddMatchSignalContext(ctx,
			dbus.WithMatchSender(logindService),
			dbus.WithMatchObjectPath(logindPath),
			dbus.WithMatchInterface(logindManager),
			dbus.WithMatchMember(member))
		if err != nil {
			conn.Close()
			return nil, fmt.Errorf("subscribe %s: %w", member, err)
		}
	}
	w := &logindWatch{conn: conn, signals: make(chan *dbus.Signal, 16)}
	conn.Signal(w.signals)
	return w, nil
}

// run calls notify for every signal until the connection drops or done
// closes.
func (w *logindWatch) run(notify func(), done <-chan struct{}) {
	for {
		select {
		case <-done:
			return
		case sig, ok := <-w.signals:
			if !ok {
				return
			}
			if sig != nil {
				notify()
			}
		}
	}
}

func (w *logindWatch) close() {
	w.conn.RemoveSignal(w.signals)
	w.conn.Close()
}
