// Package fetch gets the pinned upstream sources that fontgen and gen-icons
// generate from. Every source is pinned: a git repository to a commit, a file
// to its sha256. A cached copy is used only when it already matches its pin,
// so a build either reproduces the same sources or fails.
package fetch

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// CacheDir is the cache directory under the module root. It is gitignored,
// and the Makefile's clean-fonts and clean-icons targets remove its parts.
const CacheDir = ".cache"

// Cache returns the path of a cache subdirectory, e.g. Cache("fontgen").
func Cache(sub ...string) (string, error) {
	root, err := ModuleRoot()
	if err != nil {
		return "", err
	}
	return filepath.Join(append([]string{root, CacheDir}, sub...)...), nil
}

// ModuleRoot walks up from the working directory to the directory holding
// go.mod.
func ModuleRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("go.mod not found in any parent directory")
		}
		dir = parent
	}
}

// Repo is a git repository pinned to a commit.
type Repo struct {
	URL    string
	Commit string // full commit hash
}

// Checkout makes dir a checkout of r.Commit. A dir whose HEAD is already the
// commit is used as it is; otherwise the commit is fetched and checked out,
// and HEAD is verified.
func Checkout(r Repo, dir string) error {
	if head(dir) == r.Commit {
		return nil
	}
	if _, err := os.Stat(filepath.Join(dir, ".git")); err != nil {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
		if err := git(dir, "init", "-q"); err != nil {
			return err
		}
		if err := git(dir, "remote", "add", "origin", r.URL); err != nil {
			return err
		}
	} else if err := git(dir, "remote", "set-url", "origin", r.URL); err != nil {
		return err
	}
	if err := git(dir, "fetch", "-q", "--depth=1", "origin", r.Commit); err != nil {
		return fmt.Errorf("fetch %s at %s: %w", r.URL, r.Commit, err)
	}
	if err := git(dir, "checkout", "-q", "--force", "FETCH_HEAD"); err != nil {
		return err
	}
	if got := head(dir); got != r.Commit {
		return fmt.Errorf("%s: HEAD is %q after checkout, want %s", dir, got, r.Commit)
	}
	return nil
}

// head returns dir's HEAD commit, or "" when dir is not a git checkout. The
// cache sits inside this repository's work tree, so a dir without its own
// .git must not report the enclosing repository's HEAD.
func head(dir string) string {
	if _, err := os.Stat(filepath.Join(dir, ".git")); err != nil {
		return ""
	}
	out, err := exec.Command("git", "-C", dir, "rev-parse", "HEAD").Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

func git(dir string, args ...string) error {
	out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("git %s: %v: %s", strings.Join(args, " "), err, strings.TrimSpace(string(out)))
	}
	return nil
}

// File is a download pinned to its sha256.
type File struct {
	URL    string
	SHA256 string // lowercase hex
}

// Get makes path a copy of f. A file at path that already has the checksum is
// used as it is; otherwise f is downloaded, and it replaces path only when its
// checksum matches.
func Get(f File, path string) error {
	if sum, err := fileSHA256(path); err == nil && sum == f.SHA256 {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	resp, err := http.Get(f.URL)
	if err != nil {
		return fmt.Errorf("download %s: %w", f.URL, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download %s: HTTP %d", f.URL, resp.StatusCode)
	}

	tmp := path + ".tmp"
	out, err := os.Create(tmp)
	if err != nil {
		return err
	}
	h := sha256.New()
	_, err = io.Copy(io.MultiWriter(out, h), resp.Body)
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		os.Remove(tmp)
		return fmt.Errorf("download %s: %w", f.URL, err)
	}
	if sum := hex.EncodeToString(h.Sum(nil)); sum != f.SHA256 {
		os.Remove(tmp)
		return fmt.Errorf("download %s: sha256 is %s, want %s", f.URL, sum, f.SHA256)
	}
	return os.Rename(tmp, path)
}

func fileSHA256(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
