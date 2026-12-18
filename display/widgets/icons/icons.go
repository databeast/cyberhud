package icons

import (
	"image"
	"image/draw"
	"sort"
	"strings"
	"sync"
)

var (
	mu       sync.RWMutex
	registry = make(map[string]*image.RGBA)
)

// Register stores an icon by name, converted once to premultiplied RGBA, the
// form a sprite draws, so no frame converts it again. Empty name (after
// normalization) or nil image is a no-op.
func Register(name string, img image.Image) {
	name = normalize(name)
	if name == "" || img == nil {
		return
	}
	rgba := toRGBA(img)
	mu.Lock()
	registry[name] = rgba
	mu.Unlock()
}

// Get retrieves an icon by name. Returns the image and true if found,
// or nil and false if no icon is registered under the normalized name.
func Get(name string) (*image.RGBA, bool) {
	name = normalize(name)
	mu.RLock()
	img, ok := registry[name]
	mu.RUnlock()
	return img, ok
}

// Reset clears all entries from the icon registry, enabling test isolation.
// After Reset(), Get(name) returns (nil, false) for all previously registered names.
func Reset() {
	mu.Lock()
	registry = make(map[string]*image.RGBA)
	mu.Unlock()
}

// Names returns all registered icon names sorted in lexicographic ascending order.
// Returns a non-nil empty slice if no icons are registered.
func Names() []string {
	mu.RLock()
	names := make([]string, 0, len(registry))
	for name := range registry {
		names = append(names, name)
	}
	mu.RUnlock()
	sort.Strings(names)
	return names
}

func normalize(name string) string {
	return strings.ToLower(strings.TrimSpace(name))
}

// toRGBA is img as premultiplied RGBA: img itself when it already is, else a
// copy (draw converts any image's colours to premultiplied RGBA).
func toRGBA(img image.Image) *image.RGBA {
	if rgba, ok := img.(*image.RGBA); ok {
		return rgba
	}
	b := img.Bounds()
	out := image.NewRGBA(b)
	draw.Draw(out, b, img, b.Min, draw.Src)
	return out
}
