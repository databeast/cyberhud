package attract_slogans

import (
	"sync"

	"github.com/databeast/cyberhud/display/decorations"
	"github.com/databeast/cyberhud/display/modes/attract_slogans/source"
	"github.com/databeast/cyberhud/display/modes/attract_slogans/styles"
	"github.com/databeast/cyberhud/display/wallpaper"
)

// fileState is the slogan list loaded from the policy's file. A file that
// fails to load leaves the built-in list showing.
var fileState sloganFileState

type sloganFileState struct {
	sync.RWMutex
	path    source.SloganFile
	list    []string
	loadErr error
}

// load reads f, replacing the held list. An empty f clears it.
func (s *sloganFileState) load(f source.SloganFile) {
	var list []string
	var err error
	if f != "" {
		list, err = f.Load()
	}
	s.Lock()
	defer s.Unlock()
	s.path, s.list, s.loadErr = f, list, err
}

func (s *sloganFileState) err() error {
	s.RLock()
	defer s.RUnlock()
	return s.loadErr
}

// slogans is the list the show runs through: the policy's file if it loaded,
// otherwise the built-in list.
func slogans(p source.Policy) []string {
	fileState.RLock()
	defer fileState.RUnlock()
	if p.File != "" && fileState.path == p.File && len(fileState.list) > 0 {
		return fileState.list
	}
	return source.Slogans()
}

// wallpaperDefault is the synthwave horizon in the palette's accent, rolling
// beneath the slogans. Panels too small to spare the pixels get none.
func wallpaperDefault(p decorations.Panel) decorations.Values {
	t := "horizon"
	if min(p.Width, p.Height) < styles.TinyPanel {
		t = string(wallpaper.None)
	}
	return decorations.Values{wallpaper.KeyType: t, wallpaper.KeyColor: string(decorations.Accent)}
}

func init() {
	wallpaper.Decoration.RegisterModeDefault(modeID, wallpaperDefault)
}

// GetPolicy returns the current policy.
func GetPolicy() source.Policy { return policy.Get() }

// SetPolicy replaces the policy, normalizing it first, and reloads the
// slogan file.
func SetPolicy(p source.Policy) { policy.Set(p) }

// DefaultPolicy returns the default policy.
func DefaultPolicy() source.Policy { return source.DefaultPolicy() }
