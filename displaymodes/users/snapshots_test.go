package users_test

import (
	"testing"
	"time"

	"github.com/databeast/cyberhud/displaymodes/users"
	"github.com/databeast/cyberhud/displaymodes/users/source"
	"github.com/databeast/cyberhud/internal/snapshot"
	"github.com/databeast/cyberhud/runtime/host"
)

// ago is the instant d before the snapshots' frame clock starts.
func ago(d time.Duration) time.Time { return snapshot.FrameClockStart.Add(-d) }

// remote and console are sessions as logind lists them.
func remote(id, user, tty, from string, since, idle time.Duration) host.Session {
	return host.Session{
		ID: host.SessionID(id), User: host.UserName(user), TTY: host.TTYName(tty),
		Remote: true, From: host.RemoteHost(from), Since: ago(since), LastInput: ago(idle),
	}
}

func console(id, user, tty string, since, idle time.Duration) host.Session {
	return host.Session{
		ID: host.SessionID(id), User: host.UserName(user), TTY: host.TTYName(tty),
		Since: ago(since), LastInput: ago(idle),
	}
}

// The sessions of the story, oldest first.
var (
	storyConsole = console("c1", "root", "tty1", 5*24*time.Hour, 2*24*time.Hour)
	storyPi      = remote("2", "pi", "pts/0", "192.168.1.20", 3*time.Hour, 4*time.Minute)
	storyPiTwo   = remote("3", "pi", "pts/1", "192.168.1.20", 26*time.Hour, 90*time.Minute)
	storyBuild   = remote("4", "ci", "pts/4", "build.example.net", 40*time.Minute, 40*time.Minute)
	storyDeploy  = remote("5", "deploy", "pts/2", "10.0.0.5", 12*time.Minute, 10*time.Second)
	storyAlice   = remote("6", "alice", "pts/3", "2001:db8::1c2", 7*time.Minute, 7*time.Minute)
)

// stillSessions is the list every style's PNG shows: more sessions than a small
// panel holds, local and remote, long and short hosts.
func stillSessions() []host.Session {
	return []host.Session{storyConsole, storyPiTwo, storyPi, storyBuild, storyAlice, storyDeploy}
}

// storyFrames is the length of the story GIF, in frames of storyStep.
const (
	storyFrames = 140
	storyStep   = 100 * time.Millisecond
)

// storySessions is the list at frame n of the story: two sessions up, a deploy
// logs in, a build logs in, then the first pi session ends.
func storySessions(n int) []host.Session {
	if n >= 100 {
		return []host.Session{storyConsole, storyBuild, storyDeploy}
	}
	list := []host.Session{storyConsole, storyPi}
	if n >= 25 {
		list = append(list, storyDeploy)
	}
	if n >= 60 {
		list = append(list, storyBuild)
	}
	return list
}

// snapshotMode is the users snapshots: every style at its own panel size over
// the still list, and the story on a color panel as a GIF.
func snapshotMode() snapshot.Mode {
	var frame int
	return snapshot.Mode{
		ID:     "users",
		Styles: snapshot.FromStyles(users.RegistryStyles()),
		Reset: func() {
			users.SetScript(nil)
			users.ResetPolicy()
		},
		Prepare: func(snapshot.StyleInfo) func() {
			return func() {
				users.SetScript(func() source.Reading { return source.Reading{Sessions: stillSessions()} })
			}
		},
		GIFs: []snapshot.GIFSpec{{Style: "color-fast-240x240", Options: []snapshot.SnapshotOption{
			snapshot.WithFrameCount(storyFrames),
			snapshot.WithFrameInterval(storyStep),
			snapshot.WithPreRender(func() {
				frame = 0
				users.SetScript(func() source.Reading { return source.Reading{Sessions: storySessions(frame)} })
			}),
			snapshot.WithBeforeFrame(func(n int) { frame = n }),
		}}},
	}
}

func TestSnapshotsPNG(t *testing.T) { snapshot.Run(t, snapshotMode()) }

func TestSnapshotsGIF(t *testing.T) { snapshot.RunGIFs(t, snapshotMode()) }
