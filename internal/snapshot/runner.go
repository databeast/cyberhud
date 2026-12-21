package snapshot

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/databeast/cyberhud/display/style"
)

// UpdateEnv is the environment variable that makes snapshot tests write into
// the source tree. Without it they render into a temporary directory, so a
// plain go test leaves the tree untouched.
const UpdateEnv = "CYBERHUD_UPDATE_SNAPSHOTS"

// DefaultDir is a mode's snapshot directory, relative to its package.
const DefaultDir = "snapshots"

// StyleInfo is a style a snapshot renders: its name, its sub-style and the
// panel it renders on, at the style's own minimum size and capability.
type StyleInfo struct {
	Name          string
	Substyle      string
	Width, Height int
	Capability    style.Capability
}

// Category is the display category the style's snapshot simulates: the panel
// of its capability. A grid style's name carries the same capability, so
// this agrees with CategoryForName for it.
func (s StyleInfo) Category() DisplayCategory { return CategoryFor(s.Capability) }

// FromStyles is the styles in order the way snapshots render them, skipping
// styles without a size.
func FromStyles[M any](styles []style.Style[M]) []StyleInfo {
	var out []StyleInfo
	for _, s := range styles {
		reqs := s.Requirements()
		if reqs.MinWidth == 0 || reqs.MinHeight == 0 {
			continue
		}
		id := s.ID()
		out = append(out, StyleInfo{
			Name: id.Name(), Substyle: id.Substyle(),
			Width: reqs.MinWidth, Height: reqs.MinHeight, Capability: reqs.Capability,
		})
	}
	return out
}

// FromRegistry is FromStyles over a registry's styles in registration order.
func FromRegistry[M any](reg *style.Registry[M]) []StyleInfo {
	return FromStyles(reg.Enumerate())
}

// Mode is what a mode's snapshot tests render: its styles, how to set up each
// one, and the GIFs it records.
type Mode struct {
	// ID is the registered mode ID.
	ID string

	// Dir is the snapshot directory relative to the package, DefaultDir when
	// empty.
	Dir string

	// Styles are rendered one PNG each, named <basename>_0001.png.
	Styles []StyleInfo

	// Basename names a style's PNG, the style's name when nil.
	Basename func(StyleInfo) string

	// Category is the panel a style's PNG renders on, StyleInfo.Category
	// when nil.
	Category func(StyleInfo) DisplayCategory

	// GalleryFragment writes the _gallery.md fragment of the PNGs next to
	// them (WriteGalleryFragmentFromPaths).
	GalleryFragment bool

	// Reset clears the mode's state before each render, and once more after
	// the test.
	Reset func()

	// Prepare returns the setup run before a style's PNG renders, after
	// Reset (nil for none).
	Prepare func(StyleInfo) func()

	// Options are extra render options for a style's PNG, applied last.
	Options func(StyleInfo) []SnapshotOption

	// GIFs are the animations RunGIFs records.
	GIFs []GIFSpec
}

// GIFSpec is one animation: the style it records, named <Basename>.gif (the
// style's name when Basename is empty), and its render options, applied after
// the GIF defaults and the mode's Reset.
type GIFSpec struct {
	Style    string
	Basename string
	Options  []SnapshotOption
}

// StandardGIFs is a GIF spec for each of StandardGIFStyles the styles
// include, each with opts.
func StandardGIFs(styles []StyleInfo, opts ...SnapshotOption) []GIFSpec {
	have := make(map[string]bool, len(styles))
	for _, s := range styles {
		have[s.Name] = true
	}
	var out []GIFSpec
	for _, n := range StandardGIFStyles {
		if have[n] {
			out = append(out, GIFSpec{Style: n, Options: opts})
		}
	}
	return out
}

// FramesByRefresh is a Mode.Options hook that renders a style fast passes on
// a fast-refresh panel and slow passes on a slow one.
func FramesByRefresh(fast, slow int) func(StyleInfo) []SnapshotOption {
	return func(s StyleInfo) []SnapshotOption {
		if s.Capability.Fast() {
			return []SnapshotOption{WithFrameCount(fast)}
		}
		return []SnapshotOption{WithFrameCount(slow)}
	}
}

func (m Mode) dir() string {
	if m.Dir == "" {
		return DefaultDir
	}
	return m.Dir
}

func (m Mode) category(s StyleInfo) DisplayCategory {
	if m.Category == nil {
		return s.Category()
	}
	return m.Category(s)
}

func (m Mode) basename(s StyleInfo) string {
	if m.Basename == nil {
		return s.Name
	}
	return m.Basename(s)
}

func (m Mode) style(t *testing.T, name string) StyleInfo {
	t.Helper()
	for _, s := range m.Styles {
		if s.Name == name {
			return s
		}
	}
	t.Fatalf("snapshot: mode %q has no style %q to animate", m.ID, name)
	return StyleInfo{}
}

func (m Mode) cleanup(t *testing.T) {
	if m.Reset != nil {
		t.Cleanup(m.Reset)
	}
}

// Run renders one PNG per style of m through the production pipeline,
// each as its own subtest, and verifies each. In the source tree it then
// removes the PNGs of styles m no longer has.
func Run(t *testing.T, m Mode) {
	t.Helper()
	if len(m.Styles) == 0 {
		t.Fatalf("snapshot: mode %q has no styles to render", m.ID)
	}
	dir := OutputDir(t, m.dir())
	m.cleanup(t)
	keep := make(map[string]bool, len(m.Styles))
	var paths []string
	for _, s := range m.Styles {
		s := s
		base := m.basename(s)
		keep[base+"_0001.png"] = true
		paths = append(paths, filepath.Join(dir, base+"_0001.png"))
		t.Run(s.Name, func(t *testing.T) {
			opts := []SnapshotOption{
				WithMode(m.ID),
				WithDimensions(s.Width, s.Height),
				WithDisplayCategory(m.category(s)),
				WithOutputDir(dir),
				WithBasename(base),
			}
			if m.Reset != nil {
				opts = append(opts, WithReset(m.Reset))
			}
			if m.Prepare != nil {
				if pre := m.Prepare(s); pre != nil {
					opts = append(opts, WithPreRender(pre))
				}
			}
			if m.Options != nil {
				opts = append(opts, m.Options(s)...)
			}
			VerifyAll(t, RenderSnapshot(t, opts...), s.Width, s.Height)
		})
	}
	if m.GalleryFragment && !t.Failed() {
		if err := WriteGalleryFragmentFromPaths(dir, m.ID, paths); err != nil {
			t.Fatalf("snapshot: gallery fragment for %q: %v", m.ID, err)
		}
	}
	Prune(t, dir, "_0001.png", keep)
}

// RunGIFs records m's GIFs through the production pipeline, each as its own
// subtest, and verifies each. In the source tree it then removes the GIFs m
// no longer records.
func RunGIFs(t *testing.T, m Mode) {
	t.Helper()
	if len(m.GIFs) == 0 {
		t.Fatalf("snapshot: mode %q has no GIFs to record", m.ID)
	}
	dir := OutputDir(t, m.dir())
	m.cleanup(t)
	keep := make(map[string]bool, len(m.GIFs))
	for _, g := range m.GIFs {
		s := m.style(t, g.Style)
		var opts []SnapshotOption
		if m.Reset != nil {
			opts = append(opts, WithReset(m.Reset))
		}
		opts = append(opts, g.Options...)
		base := s.Name
		if g.Basename != "" {
			base = g.Basename
			opts = append(opts, WithBasename(base))
		}
		keep[base+".gif"] = true
		RenderGIFSet(t, m.ID, dir, []GIFStyle{{Name: s.Name, Width: s.Width, Height: s.Height}}, opts...)
	}
	Prune(t, dir, ".gif", keep)
}

// OutputDir is where a snapshot test writes: dir (created if missing) when
// UpdateEnv is "1", and a temporary directory otherwise.
func OutputDir(t *testing.T, dir string) string {
	t.Helper()
	if !Updating() {
		return t.TempDir()
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("snapshot: cannot create output directory %q: %v", dir, err)
	}
	return dir
}

// Updating reports whether snapshot tests write into the source tree.
func Updating() bool { return os.Getenv(UpdateEnv) == "1" }

// Prune removes the files in dir ending in suffix that keep does not name,
// when the run wrote into the source tree and every subtest passed. The
// directory itself is never removed, so PNG and GIF runs do not depend on
// their order. Run and RunGIFs prune for themselves; a test that renders
// with RenderSnapshot or RenderAnimation directly calls it.
func Prune(t *testing.T, dir, suffix string, keep map[string]bool) {
	t.Helper()
	if !Updating() || t.Failed() {
		return
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("snapshot: cannot read output directory %q: %v", dir, err)
	}
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, suffix) || keep[name] {
			continue
		}
		if err := os.Remove(filepath.Join(dir, name)); err != nil {
			t.Fatalf("snapshot: cannot prune %q: %v", name, err)
		}
	}
}
