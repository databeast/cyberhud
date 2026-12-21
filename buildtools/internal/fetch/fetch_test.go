package fetch

import (
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func sh(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

// commit adds a commit writing content to README in work and pushes it,
// returning its hash.
func commit(t *testing.T, work, content string) string {
	t.Helper()
	if err := os.WriteFile(filepath.Join(work, "README"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	sh(t, work, "add", "README")
	sh(t, work, "commit", "-q", "-m", content)
	sh(t, work, "push", "-q", "origin", "HEAD:refs/heads/main")
	return sh(t, work, "rev-parse", "HEAD")
}

func upstream(t *testing.T) (bare, work string) {
	t.Helper()
	bare, work = t.TempDir(), t.TempDir()
	sh(t, bare, "init", "-q", "--bare")
	sh(t, work, "init", "-q")
	sh(t, work, "remote", "add", "origin", bare)
	return bare, work
}

func readme(t *testing.T, dir string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, "README"))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestCheckoutFetchesThePinAndMovesWithIt(t *testing.T) {
	bare, work := upstream(t)
	first := commit(t, work, "one")
	dir := filepath.Join(t.TempDir(), "cache", "repo")

	if err := Checkout(Repo{URL: bare, Commit: first}, dir); err != nil {
		t.Fatal(err)
	}
	if got := readme(t, dir); got != "one" {
		t.Fatalf("README = %q at the first pin", got)
	}

	// A new upstream commit changes nothing until the pin moves.
	second := commit(t, work, "two")
	if err := Checkout(Repo{URL: bare, Commit: first}, dir); err != nil {
		t.Fatal(err)
	}
	if got := readme(t, dir); got != "one" {
		t.Fatalf("README = %q, want the pinned content", got)
	}
	if err := Checkout(Repo{URL: bare, Commit: second}, dir); err != nil {
		t.Fatal(err)
	}
	if got := readme(t, dir); got != "two" {
		t.Fatalf("README = %q after moving the pin", got)
	}
}

func TestCheckoutFailsOnAnUnknownCommit(t *testing.T) {
	bare, work := upstream(t)
	commit(t, work, "one")
	dir := filepath.Join(t.TempDir(), "repo")
	if err := Checkout(Repo{URL: bare, Commit: strings.Repeat("0", 40)}, dir); err == nil {
		t.Fatal("checked out a commit that does not exist")
	}
}

func TestGetVerifiesTheChecksum(t *testing.T) {
	body := "font data"
	sum := sha256.Sum256([]byte(body))
	good := hex.EncodeToString(sum[:])
	hits := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		hits++
		w.Write([]byte(body))
	}))
	defer srv.Close()
	path := filepath.Join(t.TempDir(), "sub", "file")

	if err := Get(File{URL: srv.URL, SHA256: good}, path); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(path); string(b) != body {
		t.Fatalf("file = %q", b)
	}

	// A cached file with the right checksum is not downloaded again.
	if err := Get(File{URL: srv.URL, SHA256: good}, path); err != nil || hits != 1 {
		t.Fatalf("second Get: err %v, %d downloads", err, hits)
	}

	// A download with the wrong checksum fails and leaves no file behind.
	other := filepath.Join(t.TempDir(), "file")
	if err := Get(File{URL: srv.URL, SHA256: strings.Repeat("0", 64)}, other); err == nil {
		t.Fatal("accepted a download with the wrong checksum")
	}
	if _, err := os.Stat(other); !os.IsNotExist(err) {
		t.Fatalf("a rejected download left a file: %v", err)
	}
}
