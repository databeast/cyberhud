package style

import (
	"fmt"
	"sort"
	"strings"
	"sync"

	"github.com/databeast/cyberhud/display/decorations"
)

// normalizeName applies the canonical normalization: lowercase and trim whitespace.
func normalizeName(name string) string {
	return strings.ToLower(strings.TrimSpace(name))
}

// aliasKey is the lookup key for alias resolution. Screen is empty for an
// alias that covers every screen of the product.
type aliasKey struct {
	product string // normalized panel product name
	screen  string // normalized screen name within the product, or ""
	mode    string // normalized display mode ID
}

// registry is the package-level singleton.
var (
	mu      sync.RWMutex
	aliases = map[aliasKey]string{}
)

// keyFor builds the alias key for a product, which may name one of its
// screens as "product/screen".
func keyFor(product, mode string) aliasKey {
	p, sc, _ := strings.Cut(normalizeName(product), "/")
	return aliasKey{product: strings.TrimSpace(p), screen: strings.TrimSpace(sc), mode: normalizeName(mode)}
}

// RegisterAlias registers a single alias mapping from (product, mode) to
// styleName. product may name one screen of a multi-screen product as
// "product/screen". An empty product, mode or styleName is a registration
// mistake and panics. Duplicate keys retain the first registration.
func RegisterAlias(product, mode, styleName string) {
	key := keyFor(product, mode)
	s := normalizeName(styleName)
	if key.product == "" || key.mode == "" || s == "" {
		panic(fmt.Sprintf("style: alias with an empty argument: product %q, mode %q, style %q", product, mode, styleName))
	}

	mu.Lock()
	defer mu.Unlock()

	if _, exists := aliases[key]; !exists {
		aliases[key] = s
	}
}

// RegisterAliases bulk-registers aliases for a single product.
// Each map entry maps a display mode ID to a style name.
// The same validation and normalization rules as RegisterAlias apply to each entry.
func RegisterAliases(product string, modes map[string]string) {
	// Keys that differ only in case or whitespace normalize to the same alias,
	// and the first registration wins. Visit them in sorted order so which one
	// wins does not depend on Go's randomized map iteration.
	keys := make([]string, 0, len(modes))
	for mode := range modes {
		keys = append(keys, mode)
	}
	sort.Strings(keys)
	for _, mode := range keys {
		RegisterAlias(product, mode, modes[mode])
	}
}

// LookupCompound resolves aliases for multi-screen panels.
// Tries "product/screen" compound key first, then falls back to product-only.
// Returns ("", false) if neither key has a registered alias.
func LookupCompound(product, screen, mode string) (string, bool) {
	key := aliasKey{product: normalizeName(product), screen: normalizeName(screen), mode: normalizeName(mode)}
	if key.product == "" || key.mode == "" {
		return "", false
	}

	// A screen-specific alias wins over the product's.
	if key.screen != "" {
		mu.RLock()
		s, ok := aliases[key]
		mu.RUnlock()
		if ok {
			return s, true
		}
	}

	key.screen = ""
	mu.RLock()
	defer mu.RUnlock()
	s, ok := aliases[key]
	return s, ok
}

// DecorationDefaulter is implemented by a style whose design includes
// decorations (a border frame, a wallpaper). Its defaults sit between the
// mode's defaults and the user's explicit settings. Style declarations carry
// them as a Params.Decor field.
type DecorationDefaulter interface {
	DecorationDefaults() decorations.Defaults
}
