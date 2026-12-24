package host

import (
	"net/netip"
	"os"
	"strconv"
	"strings"
)

// DefaultWebPort is the port cyberhudweb listens on when nothing says
// otherwise. Its default address is loopback only.
const DefaultWebPort Port = 8080

// webDefaultsPath is the file the package writes cyberhudweb's address to
// (CYBERHUDWEB_ADDR, see systemd/cyberhudweb.service). Tests point it
// elsewhere.
var webDefaultsPath = "/etc/default/cyberhudweb"

// WebAddr is where cyberhudweb is set to listen: its port, and whether its
// address is reachable beyond this machine.
func WebAddr() (port Port, lan bool) {
	b, err := os.ReadFile(webDefaultsPath)
	if err != nil {
		return DefaultWebPort, false
	}
	if p, l, ok := webAddrFrom(string(b)); ok {
		return p, l
	}
	return DefaultWebPort, false
}

// webAddrFrom reads the address out of the text of the settings file: the
// CYBERHUDWEB_ADDR=host:port line, whose value may be quoted. The last valid
// such line wins, as it does when a shell reads the file.
func webAddrFrom(text string) (port Port, lan, found bool) {
	for _, line := range strings.Split(text, "\n") {
		value, ok := strings.CutPrefix(strings.TrimSpace(line), "CYBERHUDWEB_ADDR=")
		if !ok {
			continue
		}
		value = strings.Trim(strings.TrimSpace(value), `"'`)
		i := strings.LastIndex(value, ":")
		if i < 0 {
			continue
		}
		n, err := strconv.ParseUint(value[i+1:], 10, 16)
		if err != nil || n == 0 {
			continue
		}
		port, lan, found = Port(n), !loopbackHost(value[:i]), true
	}
	return port, lan, found
}

// loopbackHost reports whether the host part of a listen address names this
// machine alone. An empty host listens on every interface.
func loopbackHost(h string) bool {
	h = strings.Trim(h, "[]")
	if strings.EqualFold(h, "localhost") {
		return true
	}
	addr, err := netip.ParseAddr(h)
	return err == nil && addr.IsLoopback()
}
