//go:build linux

package host

import (
	"os"
	"os/user"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
)

// The socket tables Listeners reads, under /proc/net.
var socketTables = []struct {
	file  string
	proto Proto
	v6    bool
}{
	{"tcp", ProtoTCP, false},
	{"tcp6", ProtoTCP, true},
	{"udp", ProtoUDP, false},
	{"udp6", ProtoUDP, true},
}

// Listeners lists every TCP socket that is listening and every UDP socket that
// is bound and not connected, on every address family the host has, and names
// the process that holds each one where it may look.
//
// The socket tables are readable by any account. Finding the process of a
// socket means reading /proc/<pid>/fd, which the kernel allows for the
// account's own processes only, unless it holds CAP_SYS_PTRACE (the packaged
// cyberhudd.service grants it). Without it Process is empty for every socket
// of another account, and User still says whose it is.
func Listeners() ([]Listener, error) { return listenersAt("/proc") }

// listenersAt is Listeners against a /proc rooted at root, so tests can supply
// their own tree.
func listenersAt(root string) ([]Listener, error) {
	var out []Listener
	read := false
	for _, t := range socketTables {
		data, err := os.ReadFile(filepath.Join(root, "net", t.file))
		if err != nil {
			continue
		}
		read = true
		out = append(out, parseSocketTable(string(data), t.proto, t.v6)...)
	}
	if !read {
		return nil, ErrNoSockets
	}
	nameOwners(root, out)
	return out, nil
}

// nameOwners fills in the user and process of every listener it can.
func nameOwners(root string, ls []Listener) {
	byInode := map[uint64][]int{}
	for i := range ls {
		ls[i].User = lookupUser(ls[i].uid)
		byInode[ls[i].inode] = append(byInode[ls[i].inode], i)
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		return
	}
	for _, e := range entries {
		if len(byInode) == 0 {
			return
		}
		if _, err := strconv.Atoi(e.Name()); err != nil || !e.IsDir() {
			continue
		}
		pid := filepath.Join(root, e.Name())
		fds, err := os.ReadDir(filepath.Join(pid, "fd"))
		if err != nil {
			continue // another account's process, or one that just exited
		}
		name := ProcessName("")
		for _, fd := range fds {
			target, err := os.Readlink(filepath.Join(pid, "fd", fd.Name()))
			if err != nil {
				continue
			}
			inode, ok := socketInode(target)
			if !ok {
				continue
			}
			idx, found := byInode[inode]
			if !found {
				continue
			}
			if name == "" {
				name = processName(pid)
			}
			for _, i := range idx {
				ls[i].Process = name
			}
			delete(byInode, inode)
		}
	}
}

// socketInode reads the inode out of a descriptor's link target, which is
// "socket:[12345]" for a socket.
func socketInode(target string) (uint64, bool) {
	s, ok := strings.CutPrefix(target, "socket:[")
	if !ok {
		return 0, false
	}
	s, ok = strings.CutSuffix(s, "]")
	if !ok {
		return 0, false
	}
	n, err := strconv.ParseUint(s, 10, 64)
	return n, err == nil
}

// processName is the comm of the process whose /proc directory is dir.
func processName(dir string) ProcessName {
	b, err := os.ReadFile(filepath.Join(dir, "comm"))
	if err != nil {
		return ""
	}
	return ProcessName(strings.TrimSpace(string(b)))
}

// userNames caches account names by id: the same few accounts own every
// socket, and the lookup reads /etc/passwd.
var userNames sync.Map // uint32 -> UserName

// lookupUser is the name of account uid, or the empty name when it has none.
func lookupUser(uid uint32) UserName {
	if v, ok := userNames.Load(uid); ok {
		return v.(UserName)
	}
	name := UserName("")
	if u, err := user.LookupId(strconv.FormatUint(uint64(uid), 10)); err == nil {
		name = UserName(u.Username)
	}
	userNames.Store(uid, name)
	return name
}
