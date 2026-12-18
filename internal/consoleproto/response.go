package consoleproto

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"net"
	"strings"
	"time"
)

// Greeting is the first line the daemon sends on every connection.
const Greeting = "OK cyberhud daemon ready"

// Bye is the daemon's answer to quit and exit, which ends a response.
const Bye = "OK bye"

const (
	okWord  = "OK"
	errWord = "ERR"
)

// ErrEmptyResponse is returned when the daemon closes a response without
// sending any line.
var ErrEmptyResponse = errors.New("empty response")

// Response is one daemon response. The first line is "OK [head]" or
// "ERR <message>"; Body is the lines after it, as sent (indentation kept),
// without blank lines.
type Response struct {
	OK   bool
	Head string
	Body []string
}

// Err returns the daemon's error message as an error, or nil for an OK
// response.
func (r Response) Err() error {
	if r.OK {
		return nil
	}
	return &DaemonError{Message: r.Head}
}

// Lines returns the response as the lines the daemon sent.
func (r Response) Lines() []string {
	first := errWord + " " + r.Head
	if r.OK {
		first = okWord
		if r.Head != "" {
			first += " " + r.Head
		}
	}
	return append([]string{first}, r.Body...)
}

// String returns the response text as the daemon sent it, without Bye.
func (r Response) String() string { return strings.Join(r.Lines(), "\n") }

// DaemonError is an ERR response.
type DaemonError struct{ Message string }

func (e *DaemonError) Error() string { return e.Message }

// ParseFirstLine splits a response's first line into its outcome and head.
func ParseFirstLine(line string) (ok bool, head string, err error) {
	switch {
	case line == okWord:
		return true, "", nil
	case strings.HasPrefix(line, okWord+" "):
		return true, line[len(okWord)+1:], nil
	case line == errWord:
		return false, "", nil
	case strings.HasPrefix(line, errWord+" "):
		return false, line[len(errWord)+1:], nil
	default:
		return false, "", fmt.Errorf("malformed response line %q", line)
	}
}

// ReadResponse reads one response, after the greeting, up to Bye or the end
// of the connection. It takes no verb: every request is sent as <cmd> then
// quit, so the response is everything before Bye.
func ReadResponse(r *bufio.Reader) (Response, error) {
	var lines []string
	for {
		line, err := r.ReadString('\n')
		line = strings.TrimRight(line, "\r\n")
		if strings.TrimSpace(line) == Bye {
			break
		}
		if strings.TrimSpace(line) != "" {
			lines = append(lines, line)
		}
		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			var ne net.Error
			if errors.As(err, &ne) && ne.Timeout() {
				return Response{}, fmt.Errorf("timeout reading response: %w", err)
			}
			return Response{}, fmt.Errorf("read response: %w", err)
		}
	}
	if len(lines) == 0 {
		return Response{}, ErrEmptyResponse
	}
	ok, head, err := ParseFirstLine(strings.TrimSpace(lines[0]))
	if err != nil {
		return Response{}, err
	}
	return Response{OK: ok, Head: head, Body: lines[1:]}, nil
}

// DefaultTimeout is the per-request timeout Roundtrip uses for a zero timeout.
const DefaultTimeout = 2 * time.Second

// Roundtrip sends one command on its own connection to the daemon listening
// on socket, followed by quit, and returns its response. The whole exchange
// must finish within timeout (DefaultTimeout when zero).
func Roundtrip(socket, cmd string, timeout time.Duration) (Response, error) {
	if timeout <= 0 {
		timeout = DefaultTimeout
	}
	conn, err := net.DialTimeout("unix", socket, timeout)
	if err != nil {
		return Response{}, fmt.Errorf("connect to daemon socket %q: %w", socket, err)
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(timeout))

	r := bufio.NewReader(conn)
	greeting, err := r.ReadString('\n')
	if err != nil {
		return Response{}, fmt.Errorf("read greeting: %w", err)
	}
	if g := strings.TrimSpace(greeting); g != Greeting {
		return Response{}, fmt.Errorf("unexpected greeting %q", g)
	}
	if _, err := io.WriteString(conn, cmd+"\n"+string(Quit)+"\n"); err != nil {
		return Response{}, fmt.Errorf("write command: %w", err)
	}
	resp, err := ReadResponse(r)
	if err != nil {
		return Response{}, fmt.Errorf("%q: %w", cmd, err)
	}
	return resp, nil
}
