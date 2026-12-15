package style

import (
	"log"
	"sort"
	"strings"
	"sync"

	"github.com/databeast/cyberhud/display/catalog"
	"github.com/databeast/cyberhud/display/decorations"
	"github.com/databeast/cyberhud/display/surface/textlayout"
)

// StyleRegistry is a type-safe ordered collection of Style[S,P] implementations
// for a single display mode. Each mode owns its own registry instance.
// S is the mode-specific snapshot type, providing compile-time type safety.
type StyleRegistry[S any, P catalog.ConfigPolicy] struct {
	styles []Style[S, P]
	byName map[string]Style[S, P]
}

// NewRegistry creates a StyleRegistry[S,P] from the given styles.
// Panics if styles is empty.
// Duplicate names (after normalization) are rejected; the first registration wins.
func NewRegistry[S any, P catalog.ConfigPolicy](styles ...Style[S, P]) *StyleRegistry[S, P] {
	if len(styles) == 0 {
		panic("style: NewRegistry requires at least one Style")
	}

	r := &StyleRegistry[S, P]{
		byName: make(map[string]Style[S, P], len(styles)),
	}

	for _, s := range styles {
		key := normalizeName(s.Name())
		if _, exists := r.byName[key]; exists {
			// Duplicate normalized name: first registration wins, silently reject.
			continue
		}
		r.styles = append(r.styles, s)
		r.byName[key] = s
	}

	return r
}

// Lookup returns the Style with the given name, or nil if not found.
// Matching is case-insensitive and whitespace-trimmed. Panel-product aliases
// are not consulted here; see the package-level [Lookup] and [ResolveStyle].
func (r *StyleRegistry[S, P]) Lookup(name string) Style[S, P] {
	key := normalizeName(name)
	if s, ok := r.byName[key]; ok {
		return s
	}
	return nil
}

// Cycle returns the Style at ((currentIndex + delta) % count + count) % count.
// If current name is not found, resolves via best-fit using the provided hints.
func (r *StyleRegistry[S, P]) Cycle(current string, delta int, hints textlayout.TextHints) Style[S, P] {
	count := len(r.styles)
	if count == 0 {
		return nil
	}

	key := normalizeName(current)
	idx := -1
	for i, s := range r.styles {
		if normalizeName(s.Name()) == key {
			idx = i
			break
		}
	}

	if idx < 0 {
		// Unknown style — resolve via best-fit, then find its index.
		resolved, _ := fitnessFallback[S, P](r, hints)
		for i, s := range r.styles {
			if s.Name() == resolved.Name() {
				idx = i
				break
			}
		}
		if idx < 0 {
			idx = 0
		}
	}

	newIdx := ((idx+delta)%count + count) % count
	return r.styles[newIdx]
}

// Enumerate returns all registered styles in registration order.
// The returned slice is a copy; callers may modify it without affecting the registry.
func (r *StyleRegistry[S, P]) Enumerate() []Style[S, P] {
	out := make([]Style[S, P], len(r.styles))
	copy(out, r.styles)
	return out
}

// RegisteredNames returns the names of all registered styles in registration
// order. It is the canonical source for command-option "allowed value" lists
// and validators.
func (r *StyleRegistry[S, P]) RegisteredNames() []string {
	names := make([]string, len(r.styles))
	for i, s := range r.styles {
		names[i] = s.Name()
	}
	return names
}

// Normalize returns the registered style's Name() for a name that matches it
// case-insensitively after trimming whitespace. It returns "" when no style
// matches, so callers can tell an invalid name from a valid one (the zmq mode's
// policy normalization relies on this).
func (r *StyleRegistry[S, P]) Normalize(name string) string {
	key := normalizeName(name)
	if s, ok := r.byName[key]; ok {
		return s.Name()
	}
	return ""
}

// normalizeName applies the canonical normalization: lowercase and trim whitespace.
func normalizeName(name string) string {
	return strings.ToLower(strings.TrimSpace(name))
}

// aliasKey is the composite lookup key for alias resolution.
type aliasKey struct {
	product string // normalized panel product name (or "product/screen" compound)
	mode    string // normalized display mode ID
}

// registry is the package-level singleton.
var (
	mu      sync.RWMutex
	aliases = map[aliasKey]string{}
)

// normalize applies lowercase and whitespace trimming to an input string.
func normalize(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}

// RegisterAlias registers a single alias mapping from (product, mode) to styleName.
// Empty or whitespace-only product, mode, or styleName silently discards the entry.
// Duplicate keys retain the first registration (first-registration-wins).
func RegisterAlias(product, mode, styleName string) {
	p := normalize(product)
	m := normalize(mode)
	s := normalize(styleName)

	if p == "" || m == "" || s == "" {
		return
	}

	key := aliasKey{product: p, mode: m}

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

// Lookup returns the alias style name for the given product and mode.
// Returns ("", false) if no alias is registered or inputs are invalid.
func Lookup(product, mode string) (string, bool) {
	p := normalize(product)
	m := normalize(mode)

	if p == "" || m == "" {
		return "", false
	}

	key := aliasKey{product: p, mode: m}

	mu.RLock()
	defer mu.RUnlock()

	s, ok := aliases[key]
	return s, ok
}

// LookupCompound resolves aliases for multi-screen panels.
// Tries "product/screen" compound key first, then falls back to product-only.
// Returns ("", false) if neither key has a registered alias.
func LookupCompound(product, screen, mode string) (string, bool) {
	p := normalize(product)
	m := normalize(mode)

	if p == "" || m == "" {
		return "", false
	}

	sc := normalize(screen)

	// If screen is non-empty, try compound key first.
	if sc != "" {
		compound := p + "/" + sc
		key := aliasKey{product: compound, mode: m}

		mu.RLock()
		s, ok := aliases[key]
		mu.RUnlock()

		if ok {
			return s, true
		}
	}

	// Fall back to product-only lookup.
	return Lookup(p, m)
}

// AliasEntry is a single (mode, style) pair for enumeration.
type AliasEntry struct {
	Mode  string
	Style string
}

// AliasesForProduct returns all aliases registered for the given product.
// Results are sorted lexicographically by Mode ID (byte-value comparison).
// Returns nil if product is empty/whitespace or has no registrations.
func AliasesForProduct(product string) []AliasEntry {
	p := normalize(product)
	if p == "" {
		return nil
	}

	mu.RLock()
	defer mu.RUnlock()

	var entries []AliasEntry
	for key, styleName := range aliases {
		if key.product == p {
			entries = append(entries, AliasEntry{Mode: key.mode, Style: styleName})
		}
	}

	if len(entries) == 0 {
		return nil
	}

	sort.Slice(entries, func(i, j int) bool {
		return entries[i].Mode < entries[j].Mode
	})

	return entries
}

// ResolveStyle selects the style that draws one region, from the region's
// hints and the mode's chosen sub-style ("" for automatic; see [SubstyleOf]):
//
//  1. a chosen sub-style: its best-fitting style, when one fits the region;
//  2. the panel's alias for the mode, when its style fits the region;
//  3. the best-fitting style of the whole registry.
//
// The reason returned is "substyle", "alias" or "fitness".
//
// The returned style is wrapped so its Build sees the mode's resolved
// decorations (StyleContext.Border, StyleContext.Wallpaper), and the resulting
// ViewData records the style's decoration defaults for the renderer. Name,
// Requirements, and Supports are the selected style's own.
func ResolveStyle[S any, P catalog.ConfigPolicy](
	registry *StyleRegistry[S, P],
	hints textlayout.TextHints,
	modeID string,
	substyle string,
) (Style[S, P], string) {
	s, reason := resolveStyle(registry, hints, modeID, substyle)
	return decorationAware[S, P]{Style: s, modeID: modeID}, reason
}

// decorationAware dispatches Build with the decorations resolved for the mode
// and the selected style.
type decorationAware[S any, P catalog.ConfigPolicy] struct {
	Style[S, P]
	modeID string
}

// Unwrap returns the selected style without the decoration wrapper.
func (b decorationAware[S, P]) Unwrap() Style[S, P] { return b.Style }

// Unwrap returns the style a mode declared, removing the wrapper ResolveStyle
// adds. The wrapper only carries the Style methods, so a mode that checks a
// resolved style for its own optional methods (a sub-style's animation, whether
// it shows live rates) must assert on Unwrap(s), not s.
func Unwrap[S any, P catalog.ConfigPolicy](s Style[S, P]) Style[S, P] {
	for {
		u, ok := s.(interface{ Unwrap() Style[S, P] })
		if !ok {
			return s
		}
		s = u.Unwrap()
	}
}

// DecorationDefaulter is implemented by a style whose design includes
// decorations (a border frame, a wallpaper). Its defaults sit between the
// mode's defaults and the user's explicit settings. Style declarations carry
// them as a Params.Decor field.
type DecorationDefaulter interface {
	DecorationDefaults() decorations.Defaults
}

func (b decorationAware[S, P]) Build(snapshot S, pol P, ctx StyleContext) ViewData {
	var d decorations.Defaults
	if dd, ok := b.Style.(DecorationDefaulter); ok {
		d = dd.DecorationDefaults()
	}
	vd := b.Style.Build(snapshot, pol, ctx.withDecorations(b.modeID, d))
	vd.Decor = d
	return vd
}

// resolveStyle selects a style for one region: the chosen sub-style, then
// alias, then fitness.
func resolveStyle[S any, P catalog.ConfigPolicy](
	registry *StyleRegistry[S, P],
	hints textlayout.TextHints,
	modeID string,
	substyle string,
) (Style[S, P], string) {
	// 1. A chosen sub-style: the style of that sub-style that fits this region
	// best. A region none of them fits gets the automatic choice below.
	if sub := normalizeName(substyle); sub != "" {
		if s, fit := registry.bestOfSubstyle(sub, hints); s != nil && fit >= Full {
			return s, "substyle"
		}
	}

	// 2. Alias resolution via compound key (product/screen fallback to product-only).
	//
	// An alias names the style chosen for a mode on a whole screen of that
	// product, but every region of the screen carries the same product. A
	// region sliced out of the screen is smaller, so the alias is used only
	// when its style meets every minimum requirement of this region; a region
	// it does not fit falls through to fitness.
	if hints.PanelProduct != "" {
		aliasName, found := LookupCompound(hints.PanelProduct, hints.ScreenName, modeID)
		if found {
			s := registry.Lookup(aliasName)
			switch {
			case s == nil:
				// Alias target not in registry — log warning, fall through to fitness.
				log.Printf("style-alias: unresolved alias %q for mode %q on product %q — falling back to fitness", aliasName, modeID, hints.PanelProduct)
			case s.Supports(hints) >= Full:
				return s, "alias"
			}
		}
	}

	// 3. Fitness-scored fallback.
	return fitnessFallback[S, P](registry, hints)
}

// ReportFor builds a StyleReport for a resolved style, capturing the
// capability-utilization gap between the panel and the chosen style (lever 2).
// Modes that resolve through ResolveStyle should build their StyleReport with
// this helper instead of the bare {Name, Reason} literal, so under-utilization
// (e.g. a color panel driven by a mono style) becomes visible at runtime rather
// than silently folded into the fitness score and discarded.
func ReportFor[S any, P catalog.ConfigPolicy](s Style[S, P], reason string, hints textlayout.TextHints) StyleReport {
	return StyleReport{
		Name:       s.Name(),
		Reason:     reason,
		HasCapInfo: true,
		PanelCap:   Capability(hints.Capability),
		StyleCap:   s.Requirements().Capability,
	}
}

// fitnessFallback iterates all styles in registration order, selecting the one with
// the highest Supports(hints) score. Ties are broken by registration order (first wins).
func fitnessFallback[S any, P catalog.ConfigPolicy](registry *StyleRegistry[S, P], hints textlayout.TextHints) (Style[S, P], string) {
	styles := registry.Enumerate()

	bestStyle := styles[0]
	bestFitness := bestStyle.Supports(hints)

	for _, s := range styles[1:] {
		f := s.Supports(hints)
		if f > bestFitness {
			bestFitness = f
			bestStyle = s
		}
	}

	return bestStyle, "fitness"
}

// BestFitName is the name of the style that fits the panel in hints best for the
// mode with the given ID.
func (r *StyleRegistry[S, P]) BestFitName(hints textlayout.TextHints, modeID string) string {
	s, _ := ResolveStyle(r, hints, modeID, "")
	return s.Name()
}

// BestFitCapability is the capability of the style that fits the panel in hints
// best for the mode with the given ID: the capability the mode draws for. With
// no style at all it is the panel's own.
func (r *StyleRegistry[S, P]) BestFitCapability(hints textlayout.TextHints, modeID string) Capability {
	s, _ := ResolveStyle(r, hints, modeID, "")
	if s == nil {
		return Capability(hints.Capability)
	}
	return s.Requirements().Capability
}

// BestFitIsSlow reports whether the style that fits the panel in hints best for
// the mode with the given ID is for a slow-refresh panel.
func (r *StyleRegistry[S, P]) BestFitIsSlow(hints textlayout.TextHints, modeID string) bool {
	return !r.BestFitCapability(hints, modeID).Fast()
}
