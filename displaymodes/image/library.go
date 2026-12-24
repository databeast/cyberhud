package image

import (
	"fmt"
	"image"
	"image/color"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/databeast/cyberhud/displaymodes/image/source"
)

const (
	// scanEvery is how often a directory in the policy is read again for
	// images added or removed.
	scanEvery = 10 * time.Second
	// maxPushed bounds the images pushed as data; the oldest are dropped.
	maxPushed = 32
	// maxFitted bounds the fitted pictures kept: the one on show, the one
	// leaving, the one coming, and room for panels of other sizes.
	maxFitted = 8
)

// entry is one picture of the slideshow: a file, or an image pushed as data.
type entry struct {
	// key identifies the entry across list changes.
	key  string
	path string // the file, when it is one
	data int    // the id of the pushed image, when it is one
}

// pushed is an image supplied as data. It lives in memory only, so it is not
// part of the saved policy.
type pushed struct {
	id   int
	clip source.Clip
}

// fitSpec is how a picture is prepared for a panel. Pictures fitted under
// different specs are different cache entries.
type fitSpec struct {
	w, h    int
	fit     Fit
	bg      color.RGBA
	animate bool
}

type fitKey struct {
	entry string
	spec  fitSpec
}

// fitted is a picture fitted to a panel: every frame at the panel's size. It
// is made in the background; done closes when it is ready.
type fitted struct {
	frames []*image.RGBA
	delays []time.Duration
	total  time.Duration
	err    error
	done   chan struct{}
}

// wait blocks until the picture is ready.
func (f *fitted) wait() { <-f.done }

// frameAt is the frame showing elapsed after the picture came up.
func (f *fitted) frameAt(elapsed time.Duration) *image.RGBA {
	return f.frames[source.FrameAt(f.delays, elapsed)]
}

// animated reports whether the picture has more than one frame.
func (f *fitted) animated() bool { return len(f.frames) > 1 }

// scanned is a directory's images, as of when it was read.
type scanned struct {
	at    time.Time
	files []string
}

// library is the images the slideshow can show, shared by every region
// showing the mode: those pushed as data, a cache of directory listings, and a
// cache of pictures fitted to panels.
var library = struct {
	sync.Mutex
	pushed []pushed
	nextID int
	scans  map[string]scanned
	fits   map[fitKey]*fitted
	lru    []fitKey // least recently used first
	// motion is set once an animated picture has been fitted, so the mode
	// ticks fast enough to play it.
	motion atomic.Bool
}{scans: map[string]scanned{}, fits: map[fitKey]*fitted{}}

// pushImages replaces the images pushed as data with clips.
func pushImages(clips ...source.Clip) {
	library.Lock()
	defer library.Unlock()
	library.pushed = nil
	for _, c := range clips {
		appendPushedLocked(c)
	}
}

// addImage adds clip to the images pushed as data.
func addImage(clip source.Clip) {
	library.Lock()
	defer library.Unlock()
	appendPushedLocked(clip)
}

func appendPushedLocked(clip source.Clip) {
	library.nextID++
	library.pushed = append(library.pushed, pushed{id: library.nextID, clip: clip})
	if over := len(library.pushed) - maxPushed; over > 0 {
		library.pushed = append([]pushed(nil), library.pushed[over:]...)
	}
}

// removePushed drops the n-th (1-based) image pushed as data.
func removePushed(n int) bool {
	library.Lock()
	defer library.Unlock()
	if n < 1 || n > len(library.pushed) {
		return false
	}
	library.pushed = append(library.pushed[:n-1:n-1], library.pushed[n:]...)
	return true
}

// pushedImages is the number of images pushed as data.
func pushedImages() int {
	library.Lock()
	defer library.Unlock()
	return len(library.pushed)
}

// describePushed is one line per pushed image: its size, and its frame count
// when it is animated.
func describePushed() []string {
	library.Lock()
	defer library.Unlock()
	out := make([]string, len(library.pushed))
	for i, pi := range library.pushed {
		b := pi.clip.Frames[0].Bounds()
		out[i] = fmt.Sprintf("pushed image %dx%d", b.Dx(), b.Dy())
		if n := len(pi.clip.Frames); n > 1 {
			out[i] += fmt.Sprintf(", %d frames", n)
		}
	}
	return out
}

// dropCached forgets the directory listings and fitted pictures, so a file
// that changed on disk is read again.
func dropCached() {
	library.Lock()
	defer library.Unlock()
	library.scans = map[string]scanned{}
	library.fits = map[fitKey]*fitted{}
	library.lru = nil
}

// clearLibrary drops every pushed image and every cached picture.
func clearLibrary() {
	library.Lock()
	defer library.Unlock()
	library.pushed = nil
	library.scans = map[string]scanned{}
	library.fits = map[fitKey]*fitted{}
	library.lru = nil
	library.motion.Store(false)
}

// entries is the slideshow's pictures under p at now: the images pushed as
// data, then each path, in order. A directory contributes its images by name.
func entries(p Policy, now time.Time) []entry {
	library.Lock()
	defer library.Unlock()
	var out []entry
	for _, pi := range library.pushed {
		out = append(out, entry{key: fmt.Sprintf("data:%d", pi.id), data: pi.id})
	}
	for _, path := range p.Paths {
		st, err := os.Stat(path)
		switch {
		case err != nil:
			continue
		case !st.IsDir():
			out = append(out, entry{key: path, path: path})
		default:
			for _, f := range scanLocked(path, now) {
				out = append(out, entry{key: f, path: f})
			}
		}
	}
	return out
}

// scanLocked lists the images in dir, reading it again when the last reading
// is older than scanEvery.
func scanLocked(dir string, now time.Time) []string {
	if s, ok := library.scans[dir]; ok && now.Sub(s.at) >= 0 && now.Sub(s.at) < scanEvery {
		return s.files
	}
	files := imageFiles(dir)
	library.scans[dir] = scanned{at: now, files: files}
	return files
}

// imageFiles lists the images directly inside dir, by name.
func imageFiles(dir string) []string {
	des, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var files []string
	for _, de := range des {
		if !de.IsDir() && isImageName(de.Name()) {
			files = append(files, filepath.Join(dir, de.Name()))
		}
	}
	sort.Slice(files, func(i, j int) bool {
		return strings.ToLower(files[i]) < strings.ToLower(files[j])
	})
	return files
}

// isImageName reports whether name has the extension of a supported format.
func isImageName(name string) bool {
	ext := strings.ToLower(filepath.Ext(name))
	for _, e := range source.Extensions {
		if ext == e {
			return true
		}
	}
	return false
}

// fit is e prepared for a panel as spec says. The first call starts making it
// in the background; the result may not be ready, see fitted.wait.
func fit(e entry, spec fitSpec) *fitted {
	key := fitKey{entry: e.key, spec: spec}
	library.Lock()
	defer library.Unlock()
	if f, ok := library.fits[key]; ok {
		touchLocked(key)
		return f
	}
	f := &fitted{done: make(chan struct{})}
	library.fits[key] = f
	library.lru = append(library.lru, key)
	for len(library.lru) > maxFitted {
		delete(library.fits, library.lru[0])
		library.lru = library.lru[1:]
	}
	var clip source.Clip
	hasClip := false
	for _, pi := range library.pushed {
		if pi.id == e.data && e.data != 0 {
			clip, hasClip = pi.clip, true
		}
	}
	go f.make(e, clip, hasClip, spec)
	return f
}

// touchLocked marks key the most recently used.
func touchLocked(key fitKey) {
	for i, k := range library.lru {
		if k == key {
			library.lru = append(append(library.lru[:i:i], library.lru[i+1:]...), key)
			return
		}
	}
}

// make decodes the picture (from clip when it was pushed, else from its file)
// and fits each frame to the panel.
func (f *fitted) make(e entry, clip source.Clip, hasClip bool, spec fitSpec) {
	defer close(f.done)
	if !hasClip {
		if e.path == "" {
			f.err = fmt.Errorf("image is no longer loaded")
			return
		}
		file, err := os.Open(e.path)
		if err != nil {
			f.err = err
			return
		}
		defer file.Close()
		clip, f.err = source.Decode(file)
		if f.err != nil {
			return
		}
	}
	frames := clip.Frames
	if !spec.animate && len(frames) > 1 {
		frames = frames[:1]
	}
	for _, fr := range frames {
		f.frames = append(f.frames, source.Place(fr, spec.w, spec.h, spec.fit, spec.bg))
	}
	if len(f.frames) > 1 {
		f.delays = clip.Delays[:len(f.frames)]
		for _, d := range f.delays {
			f.total += d
		}
		library.motion.Store(true)
	}
}
